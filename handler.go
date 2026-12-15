package tgbotapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
)

// HandlerFunc 是处理一次更新的函数，通过 *Context 访问更新内容和回复方法。
type HandlerFunc func(c *Context) error

// Middleware 包装处理器，用于权限检查、日志、限流等横切逻辑。
type Middleware func(next HandlerFunc) HandlerFunc

// Denial 表示处理器被拒绝执行的原因，传给 Bot.OnDenied。
type Denial int

const (
	DeniedNotAdmin       Denial = iota + 1 // 不是管理员或缺少所需管理权限
	DeniedNotOwner                         // 不是机器人所有者
	DeniedNotButtonOwner                   // 点击了绑定给其他用户的按钮
	DeniedWrongChatType                    // 在不允许的聊天类型中使用
)

// DefaultDeniedText 返回各拒绝原因的默认提示文本。
func DefaultDeniedText(reason Denial) string {
	switch reason {
	case DeniedNotButtonOwner:
		return "这不是你的按钮！"
	case DeniedWrongChatType:
		return "这里不能使用该功能。"
	default:
		return "无使用权限！"
	}
}

// callbackFunction 是旧版处理器签名，保留以兼容 NewXxxProcessor 系列方法。
type callbackFunction = func(update Update) error

type waitContextCallback = func(update Update, data any) error

type matchRoute struct {
	match   func(*Context) bool
	handler HandlerFunc
}

type prefixRoute struct {
	prefix  string
	handler HandlerFunc
}

type ephemeralCallback struct {
	handler   HandlerFunc
	userID    int64
	expiresAt time.Time
}

// Bot 在 BotAPI 之上提供更新路由、处理器注册和常用中间件。
type Bot struct {
	*BotAPI // 嵌入底层 Telegram API 客户端，Bot 可直接调用所有 API 方法。

	OwnerID        int64 // 机器人所有者用户 ID。
	MaxConcurrency int   // 同时执行的处理器上限，<=0 时使用 DefaultMaxConcurrency；设为 1 则所有更新串行处理。
	LogCommands    bool  // 为 true 时为每条执行的命令打印一行日志（含用户名）。

	// OnError 接收处理器返回的错误和 panic；为 nil 时打印到日志。
	OnError func(c *Context, err error)
	// OnDenied 在中间件拒绝执行时调用；为 nil 时回调查询弹窗提示，消息则回复 DefaultDeniedText。
	OnDenied func(c *Context, reason Denial)

	// WaitStore 保存"等待用户下一条消息"的状态；为 nil 时使用内存存储（重启后丢失）。
	WaitStore WaitStore
	// DeleteStore 保存延迟删除任务；为 nil 时使用内存存储（重启后丢失）。
	DeleteStore DeleteStore

	middlewares []Middleware

	callbackMu         sync.Mutex
	ephemeralCallbacks map[string]ephemeralCallback

	observers       []matchRoute
	matchers        []matchRoute
	commands        map[string]HandlerFunc
	privateCommands map[string]HandlerFunc
	photoCommands   map[string]HandlerFunc
	replyCommands   map[string]HandlerFunc
	callbacks       map[string]HandlerFunc
	waits           map[string]HandlerFunc
	inlines         []prefixRoute

	initOnce     sync.Once
	usernameOnce sync.Once
	username     string
}

// NewBot 基于已创建的 BotAPI 创建处理器层。
func NewBot(api *BotAPI) *Bot {
	bot := &Bot{BotAPI: api}
	bot.InitMap()
	return bot
}

// AddHandle 基于当前 BotAPI 创建一个新的处理器层。每次调用都会返回独立的 Bot。
func (api *BotAPI) AddHandle() *Bot {
	return NewBot(api)
}

// InitMap 初始化内部路由表。NewBot 已自动调用，直接构造 Bot 时需要手动调用。
func (b *Bot) InitMap() {
	b.initOnce.Do(func() {
		b.commands = make(map[string]HandlerFunc)
		b.privateCommands = make(map[string]HandlerFunc)
		b.photoCommands = make(map[string]HandlerFunc)
		b.replyCommands = make(map[string]HandlerFunc)
		b.callbacks = make(map[string]HandlerFunc)
		b.waits = make(map[string]HandlerFunc)
		b.ephemeralCallbacks = make(map[string]ephemeralCallback)
		if b.WaitStore == nil {
			b.WaitStore = NewMemoryWaitStore()
		}
		if b.DeleteStore == nil {
			b.DeleteStore = NewMemoryDeleteStore()
		}
	})
}

func (b *Bot) botUsername() string {
	b.usernameOnce.Do(func() {
		if b.BotAPI == nil {
			return
		}
		if b.Self.UserName != "" {
			b.username = b.Self.UserName
			return
		}
		me, err := b.GetMe()
		if err != nil {
			log.Printf("tgbotapi: get bot username failed: %v\n", err)
			return
		}
		b.username = me.UserName
	})
	return b.username
}

// ---------------------------------------------------------------------------
// 中间件与分组

// Use 添加全局中间件，作用于所有处理器（包括旧版 NewXxxProcessor 注册的处理器），按添加顺序由外到内执行。
// 需要在 Run/Serve 之前调用。
func (b *Bot) Use(mw ...Middleware) {
	b.middlewares = append(b.middlewares, mw...)
}

// Router 用于注册处理器；通过 Group 创建，组内中间件只作用于该组注册的处理器。
type Router struct {
	bot         *Bot
	middlewares []Middleware
}

// Group 创建带有指定中间件的处理器分组。
func (b *Bot) Group(mw ...Middleware) *Router {
	b.InitMap()
	return &Router{bot: b, middlewares: append([]Middleware(nil), mw...)}
}

// Group 在当前分组基础上创建子分组，子分组同时继承父分组的中间件。
func (r *Router) Group(mw ...Middleware) *Router {
	all := append(append([]Middleware(nil), r.middlewares...), mw...)
	return &Router{bot: r.bot, middlewares: all}
}

func chain(h HandlerFunc, mws []Middleware) HandlerFunc {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func (r *Router) wrap(h HandlerFunc) HandlerFunc {
	if h == nil {
		panic("tgbotapi: handler is nil")
	}
	return chain(h, r.middlewares)
}

func setRoute(table map[string]HandlerFunc, key string, h HandlerFunc) {
	if _, ok := table[key]; ok {
		log.Printf("tgbotapi: handler %q is already registered, overriding\n", key)
	}
	table[key] = h
}

// normalizeCommand 去掉命令开头的 "/"，"/start" 与 "start" 视为同一个命令。
func normalizeCommand(command string) string {
	return strings.TrimPrefix(strings.TrimSpace(command), "/")
}

// Command 注册命令处理器，私聊和群组都会响应。command 可以带或不带 "/"。
func (r *Router) Command(command string, h HandlerFunc) {
	setRoute(r.bot.commands, normalizeCommand(command), r.wrap(h))
}

// PrivateCommand 注册只在私聊中响应的命令处理器。
func (r *Router) PrivateCommand(command string, h HandlerFunc) {
	setRoute(r.bot.privateCommands, normalizeCommand(command), r.wrap(h))
}

// PhotoCommand 注册图片说明文字以该命令开头时触发的处理器。
func (r *Router) PhotoCommand(command string, h HandlerFunc) {
	setRoute(r.bot.photoCommands, normalizeCommand(command), r.wrap(h))
}

// ReplyCommand 注册在"回复某条消息"时使用该命令触发的处理器。
func (r *Router) ReplyCommand(command string, h HandlerFunc) {
	setRoute(r.bot.replyCommands, normalizeCommand(command), r.wrap(h))
}

// Callback 注册回调查询处理器，按回调数据的第一段（逗号前）匹配。
// 处理器返回后如果还没有调用 Answer/Alert，会自动发送一个空应答，消除按钮上的加载状态。
// 自动应答包在中间件内层：中间件把处理器放到其他 goroutine 异步执行时，应答也会等处理器真正执行完；
// 中间件拒绝执行（不调用 next）时不会自动应答，由中间件自己负责提示。
func (r *Router) Callback(prefix string, h HandlerFunc) {
	if h == nil {
		panic("tgbotapi: handler is nil")
	}
	inner := func(c *Context) error {
		err := h(c)
		if c.CallbackQuery != nil && !c.Answered() {
			_ = c.Answer("")
		}
		return err
	}
	setRoute(r.bot.callbacks, prefix, r.wrap(inner))
}

// Wait 注册"等待用户下一条私聊消息"的处理器，配合 Context.Wait 使用；可通过 Context.WaitData 取回附带数据。
func (r *Router) Wait(key string, h HandlerFunc) {
	setRoute(r.bot.waits, key, r.wrap(h))
}

// Inline 注册内联查询处理器，按查询文本前缀匹配，先注册的优先。
func (r *Router) Inline(prefix string, h HandlerFunc) {
	r.bot.inlines = append(r.bot.inlines, prefixRoute{prefix: prefix, handler: r.wrap(h)})
}

// Handle 注册通用处理器：match 返回 true 时处理，优先级高于所有命令和回调，先注册的优先。
func (r *Router) Handle(match func(*Context) bool, h HandlerFunc) {
	r.bot.matchers = append(r.bot.matchers, matchRoute{match: match, handler: r.wrap(h)})
}

// Observe 注册观察者：match 返回 true 时执行，但不影响后续正常路由。
func (r *Router) Observe(match func(*Context) bool, h HandlerFunc) {
	r.bot.observers = append(r.bot.observers, matchRoute{match: match, handler: r.wrap(h)})
}

// OnNewMember 注册新成员入群处理器。
func (r *Router) OnNewMember(h HandlerFunc) {
	r.Handle(func(c *Context) bool { return c.Message != nil && len(c.Message.NewChatMembers) > 0 }, h)
}

// OnLeftMember 注册成员离群处理器。
func (r *Router) OnLeftMember(h HandlerFunc) {
	r.Handle(func(c *Context) bool { return c.Message != nil && c.Message.LeftChatMember != nil }, h)
}

// OnJoinRequest 注册入群申请处理器。
func (r *Router) OnJoinRequest(h HandlerFunc) {
	r.Handle(func(c *Context) bool { return c.ChatJoinRequest != nil }, h)
}

// 以下方法等价于 b.Group().Xxx，方便不需要分组时直接注册。

func (b *Bot) Command(command string, h HandlerFunc)        { b.Group().Command(command, h) }
func (b *Bot) PrivateCommand(command string, h HandlerFunc) { b.Group().PrivateCommand(command, h) }
func (b *Bot) PhotoCommand(command string, h HandlerFunc)   { b.Group().PhotoCommand(command, h) }
func (b *Bot) ReplyCommand(command string, h HandlerFunc)   { b.Group().ReplyCommand(command, h) }
func (b *Bot) Callback(prefix string, h HandlerFunc)        { b.Group().Callback(prefix, h) }
func (b *Bot) Wait(key string, h HandlerFunc)               { b.Group().Wait(key, h) }
func (b *Bot) Inline(prefix string, h HandlerFunc)          { b.Group().Inline(prefix, h) }
func (b *Bot) Handle(match func(*Context) bool, h HandlerFunc) {
	b.Group().Handle(match, h)
}
func (b *Bot) Observe(match func(*Context) bool, h HandlerFunc) {
	b.Group().Observe(match, h)
}
func (b *Bot) OnNewMember(h HandlerFunc)   { b.Group().OnNewMember(h) }
func (b *Bot) OnLeftMember(h HandlerFunc)  { b.Group().OnLeftMember(h) }
func (b *Bot) OnJoinRequest(h HandlerFunc) { b.Group().OnJoinRequest(h) }

// ---------------------------------------------------------------------------
// 内置中间件

func (b *Bot) deny(c *Context, reason Denial) {
	if b.OnDenied != nil {
		b.OnDenied(c, reason)
		return
	}
	text := DefaultDeniedText(reason)
	if c.CallbackQuery != nil {
		_ = c.Alert(text)
		return
	}
	if c.ChatID() != 0 {
		_, _ = c.Reply(text)
	}
}

// AdminOnly 只允许群创建者或管理员执行；permissions 为 0 时不检查具体管理权限，
// 否则要求同时具备所有指定的 AdminCanXxx 权限。查询管理员信息失败时返回错误，而不是当作无权限。
func AdminOnly(permissions uint16) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			chatID, userID := c.ChatID(), c.UserID()
			if chatID == 0 || userID == 0 {
				return nil
			}
			ok, err := c.Bot.CheckAdmin(chatID, userID, permissions)
			if err != nil {
				return fmt.Errorf("tgbotapi: check admin: %w", err)
			}
			if !ok {
				c.Bot.deny(c, DeniedNotAdmin)
				return nil
			}
			return next(c)
		}
	}
}

// OwnerOnly 只允许 Bot.OwnerID 对应的用户执行。
func OwnerOnly() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			if !c.Bot.IsOwner(c.UserID()) {
				c.Bot.deny(c, DeniedNotOwner)
				return nil
			}
			return next(c)
		}
	}
}

// PrivateOnly 只允许在私聊中执行。
func PrivateOnly() Middleware {
	return chatTypeOnly(func(chat *Chat) bool { return chat.IsPrivate() })
}

// GroupOnly 只允许在群组或超级群组中执行。
func GroupOnly() Middleware {
	return chatTypeOnly(func(chat *Chat) bool { return chat.IsGroup() || chat.IsSuperGroup() })
}

func chatTypeOnly(allowed func(*Chat) bool) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			chat := c.FromChat()
			if chat == nil || !allowed(chat) {
				c.Bot.deny(c, DeniedWrongChatType)
				return nil
			}
			return next(c)
		}
	}
}

// ---------------------------------------------------------------------------
// 旧版注册方法（保持兼容）

func legacy(f callbackFunction) HandlerFunc {
	if f == nil {
		panic("tgbotapi: handler is nil")
	}
	return func(c *Context) error { return f(c.Update) }
}

func legacyMatch(match func(Update) bool) func(*Context) bool {
	return func(c *Context) bool { return match(c.Update) }
}

// NewProcessor 注册通用处理器。新代码推荐使用 Handle。
func (b *Bot) NewProcessor(match func(Update) bool, processor func(update Update) error) {
	b.Handle(legacyMatch(match), legacy(processor))
}

// NewObserverProcessor 注册观察者。新代码推荐使用 Observe。
func (b *Bot) NewObserverProcessor(match func(Update) bool, processor func(update Update) error) {
	b.Observe(legacyMatch(match), legacy(processor))
}

// NewMemberProcessor 注册新成员处理器。新代码推荐使用 OnNewMember。
func (b *Bot) NewMemberProcessor(processor func(update Update) error) {
	b.OnNewMember(legacy(processor))
}

// JoinRequestProcessor 注册入群申请处理器。新代码推荐使用 OnJoinRequest。
func (b *Bot) JoinRequestProcessor(processor func(update Update) error) {
	b.OnJoinRequest(legacy(processor))
}

// LeftMemberProcessor 注册离群处理器。新代码推荐使用 OnLeftMember。
func (b *Bot) LeftMemberProcessor(processor func(update Update) error) {
	b.OnLeftMember(legacy(processor))
}

// NewCallBackProcessor 注册回调查询处理器（不会自动应答）。新代码推荐使用 Callback。
func (b *Bot) NewCallBackProcessor(callBackType string, processor func(update Update) error) {
	b.InitMap()
	setRoute(b.callbacks, callBackType, legacy(processor))
}

// NewCommandProcessor 注册命令处理器。新代码推荐使用 Command。
func (b *Bot) NewCommandProcessor(command string, processor func(update Update) error) {
	b.Command(command, legacy(processor))
}

// NewPrivateCommandProcessor 注册私聊命令处理器。新代码推荐使用 PrivateCommand。
func (b *Bot) NewPrivateCommandProcessor(command string, processor func(update Update) error) {
	b.PrivateCommand(command, legacy(processor))
}

// NewWaitMessageProcessor 注册等待消息处理器。新代码推荐使用 Wait。
func (b *Bot) NewWaitMessageProcessor(waitMessage string, processor func(update Update) error) {
	b.Wait(waitMessage, legacy(processor))
}

// NewWaitContextProcessor 注册可以接收等待上下文数据的处理器。新代码推荐使用 Wait 和 Context.WaitData。
func (b *Bot) NewWaitContextProcessor(waitMessage string, processor func(update Update, data any) error) {
	if processor == nil {
		panic("tgbotapi: handler is nil")
	}
	b.Wait(waitMessage, func(c *Context) error { return processor(c.Update, c.waitData) })
}

// NewPhotoMessageProcessor 注册图片命令处理器。新代码推荐使用 PhotoCommand。
func (b *Bot) NewPhotoMessageProcessor(command string, processor func(update Update) error) {
	b.PhotoCommand(command, legacy(processor))
}

// NewReplyMessageProcessor 注册回复命令处理器。新代码推荐使用 ReplyCommand。
func (b *Bot) NewReplyMessageProcessor(command string, processor func(update Update) error) {
	b.ReplyCommand(command, legacy(processor))
}

// NewInlineQueryProcessor 注册内联查询处理器。新代码推荐使用 Inline。
func (b *Bot) NewInlineQueryProcessor(command string, processor callbackFunction) {
	b.Inline(command, legacy(processor))
}

// RequireAdmin 包装旧版处理器，仅允许创建者或管理员调用。新代码推荐使用 AdminOnly 中间件。
func (b *Bot) RequireAdmin(permissions uint16, processor callbackFunction) callbackFunction {
	h := AdminOnly(permissions)(legacy(processor))
	return func(update Update) error { return h(b.newContext(update)) }
}

// SetOwnerID 设置机器人所有者用户 ID。
func (b *Bot) SetOwnerID(ownerID int64) {
	b.OwnerID = ownerID
}

// IsOwner 检查用户是否为机器人所有者。
func (b *Bot) IsOwner(userID int64) bool {
	return b != nil && b.OwnerID != 0 && userID != 0 && b.OwnerID == userID
}

// RequireOwner 包装旧版处理器，仅允许机器人所有者调用。新代码推荐使用 OwnerOnly 中间件。
func (b *Bot) RequireOwner(processor callbackFunction) callbackFunction {
	h := OwnerOnly()(legacy(processor))
	return func(update Update) error { return h(b.newContext(update)) }
}

// NewOwnerCommandProcessor 注册仅机器人所有者可用的命令处理器。
func (b *Bot) NewOwnerCommandProcessor(command string, processor callbackFunction) {
	b.Group(OwnerOnly()).Command(command, legacy(processor))
}

// NewOwnerPrivateCommandProcessor 注册仅机器人所有者可用的私聊命令处理器。
func (b *Bot) NewOwnerPrivateCommandProcessor(command string, processor callbackFunction) {
	b.Group(OwnerOnly()).PrivateCommand(command, legacy(processor))
}

// NewAdminCommandProcessor 注册仅管理员可用的命令处理器。
func (b *Bot) NewAdminCommandProcessor(command string, processor callbackFunction) {
	b.Group(AdminOnly(0)).Command(command, legacy(processor))
}

// NewAdminCommandProcessorWithPermissions 注册需要指定管理权限的命令处理器。
func (b *Bot) NewAdminCommandProcessorWithPermissions(command string, permissions uint16, processor callbackFunction) {
	b.Group(AdminOnly(permissions)).Command(command, legacy(processor))
}

// NewAdminPrivateCommandProcessor 注册仅管理员可用的私聊命令处理器。
func (b *Bot) NewAdminPrivateCommandProcessor(command string, processor callbackFunction) {
	b.Group(AdminOnly(0)).PrivateCommand(command, legacy(processor))
}

// NewAdminPrivateCommandProcessorWithPermissions 注册需要指定管理权限的私聊命令处理器。
func (b *Bot) NewAdminPrivateCommandProcessorWithPermissions(command string, permissions uint16, processor callbackFunction) {
	b.Group(AdminOnly(permissions)).PrivateCommand(command, legacy(processor))
}

// ---------------------------------------------------------------------------
// 等待消息

// SetWaitMessage 让该用户的下一条私聊消息交给 waitKey 对应的处理器，data 可在处理器中通过 WaitData 取回。
// 等待状态不会过期，会一直保留到用户回复或调用 ClearWaitMessage。私聊中的命令优先于等待状态。
func (b *Bot) SetWaitMessage(userID int64, waitKey string, data ...any) {
	b.InitMap()
	state := WaitState{Key: waitKey}
	if len(data) > 0 {
		state.Data = data[0]
	}
	if err := b.WaitStore.Set(userID, state); err != nil {
		log.Printf("tgbotapi: save wait state failed: %v\n", err)
	}
}

// ClearWaitMessage 清除用户在私聊中的等待状态。
func (b *Bot) ClearWaitMessage(userID int64) {
	b.InitMap()
	if err := b.WaitStore.Delete(userID); err != nil {
		log.Printf("tgbotapi: delete wait state failed: %v\n", err)
	}
}

// HasWaitMessage 检查用户是否存在等待中的消息状态。
func (b *Bot) HasWaitMessage(userID int64) bool {
	b.InitMap()
	_, ok, err := b.WaitStore.Get(userID)
	if err != nil {
		log.Printf("tgbotapi: load wait state failed: %v\n", err)
	}
	return ok
}

// ---------------------------------------------------------------------------
// 临时回调

// DefaultEphemeralCallbackTTL 是临时回调的默认过期时间。
const DefaultEphemeralCallbackTTL = 5 * time.Minute

// RegisterEphemeralCallback 注册一个用随机 ID 标识的临时回调（旧版签名）。
// 返回的 ID 可作为 callback_data；ttl 小于等于 0 时不会过期；指定 userID 时只有该用户点击有效。
func (b *Bot) RegisterEphemeralCallback(handler callbackFunction, ttl time.Duration, userID ...int64) (string, error) {
	if handler == nil {
		return "", errors.New("tgbotapi: ephemeral callback handler is nil")
	}
	return b.RegisterEphemeral(legacy(handler), ttl, userID...)
}

// RegisterEphemeral 注册一个一次性回调处理器，返回可作为 callback_data 的随机 ID。
func (b *Bot) RegisterEphemeral(handler HandlerFunc, ttl time.Duration, userID ...int64) (string, error) {
	if handler == nil {
		return "", errors.New("tgbotapi: ephemeral callback handler is nil")
	}
	b.InitMap()

	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("tgbotapi: generate callback id: %w", err)
	}
	id := hex.EncodeToString(raw)

	entry := ephemeralCallback{handler: handler}
	if len(userID) > 0 {
		entry.userID = userID[0]
	}
	if ttl > 0 {
		entry.expiresAt = time.Now().Add(ttl)
	}

	b.callbackMu.Lock()
	now := time.Now()
	for key, e := range b.ephemeralCallbacks {
		if !e.expiresAt.IsZero() && now.After(e.expiresAt) {
			delete(b.ephemeralCallbacks, key)
		}
	}
	b.ephemeralCallbacks[id] = entry
	b.callbackMu.Unlock()

	return id, nil
}

// takeEphemeralCallback 取出临时回调。found 表示 data 是已注册的临时回调；
// owned 为 false 表示点击者不是指定用户，此时回调保留不删除。
func (b *Bot) takeEphemeralCallback(data string, userID int64) (handler HandlerFunc, found, owned bool) {
	b.callbackMu.Lock()
	defer b.callbackMu.Unlock()

	entry, ok := b.ephemeralCallbacks[data]
	if !ok {
		return nil, false, false
	}
	if !entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt) {
		delete(b.ephemeralCallbacks, data)
		return nil, false, false
	}
	if entry.userID != 0 && entry.userID != userID {
		return nil, true, false
	}
	delete(b.ephemeralCallbacks, data)
	return entry.handler, true, true
}

// ---------------------------------------------------------------------------
// 路由

// parseCommand 解析以 "/" 开头的第一个词。返回去掉 "/" 的命令名；
// 如果命令带有 @ 后缀且不是本机器人，返回 forOther = true。
func parseCommand(text, botUsername string) (command string, forOther bool) {
	first, _, _ := strings.Cut(strings.TrimSpace(text), " ")
	first, _, _ = strings.Cut(first, "\n")
	if !strings.HasPrefix(first, "/") || len(first) < 2 {
		return "", false
	}
	command = first[1:]
	if name, target, ok := strings.Cut(command, "@"); ok {
		if botUsername != "" && !strings.EqualFold(target, botUsername) {
			return "", true
		}
		command = name
	}
	return command, false
}

func (b *Bot) selectHandler(c *Context) (HandlerFunc, string) {
	for _, route := range b.matchers {
		if route.match(c) {
			return route.handler, ""
		}
	}

	if msg := c.Message; msg != nil {
		username := b.botUsername()

		if len(msg.Photo) > 0 {
			if command, _ := parseCommand(msg.Caption, username); command != "" {
				if h, ok := b.photoCommands[command]; ok {
					return h, command
				}
			}
		}

		command, forOther := parseCommand(msg.Text, username)
		if forOther {
			return nil, ""
		}

		if msg.ReplyToMessage != nil && command != "" {
			if h, ok := b.replyCommands[command]; ok {
				return h, command
			}
		}

		if msg.Chat != nil && msg.Chat.IsPrivate() {
			if h, ok := b.privateCommands[command]; ok && command != "" {
				return h, command
			}
			// 命令优先于等待状态，避免 /help 之类的命令被当成等待的回复吞掉。
			if h, ok := b.commands[command]; ok && command != "" {
				return h, command
			}
			if msg.From != nil {
				state, ok, err := b.WaitStore.Take(msg.From.ID)
				if err != nil {
					log.Printf("tgbotapi: load wait state failed: %v\n", err)
				}
				if ok {
					h, exists := b.waits[state.Key]
					if !exists {
						log.Printf("tgbotapi: wait message processor %q not found\n", state.Key)
						return nil, ""
					}
					c.waitData = state.Data
					return h, state.Key
				}
			}
		}

		if h, ok := b.commands[command]; ok && command != "" {
			return h, command
		}
	}

	if cq := c.CallbackQuery; cq != nil {
		var userID int64
		if cq.From != nil {
			userID = cq.From.ID
		}
		if h, found, owned := b.takeEphemeralCallback(cq.Data, userID); found {
			if !owned {
				return denyHandler(DeniedNotButtonOwner), ""
			}
			return h, ""
		}

		data := ParseCallbackData(cq.Data)
		if owner, ok := data.owner(); ok && owner != userID {
			return denyHandler(DeniedNotButtonOwner), ""
		}
		if h, ok := b.callbacks[data.StringAt(0)]; ok {
			return h, ""
		}
	}

	if iq := c.InlineQuery; iq != nil {
		for _, route := range b.inlines {
			if strings.HasPrefix(iq.Query, route.prefix) {
				return route.handler, ""
			}
		}
	}

	return nil, ""
}

func denyHandler(reason Denial) HandlerFunc {
	return func(c *Context) error {
		c.Bot.deny(c, reason)
		return nil
	}
}

func (b *Bot) reportError(c *Context, err error) {
	if b.OnError != nil {
		b.OnError(c, err)
		return
	}
	log.Println("tgbotapi: handler error:", err)
}

// safeCall 执行处理器，把 panic 转成错误。
func safeCall(h HandlerFunc, c *Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
		}
	}()
	return h(c)
}

func safeMatch(match func(*Context) bool, c *Context) (ok bool, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic in matcher: %v\n%s", r, debug.Stack())
		}
	}()
	return match(c), nil
}

// handleUpdate 依次执行观察者和匹配到的处理器；错误和 panic 交给 OnError，不会终止机器人。
func (b *Bot) handleUpdate(u Update) {
	c := b.newContext(u)

	for _, route := range b.observers {
		ok, err := safeMatch(route.match, c)
		if err == nil && ok {
			err = safeCall(route.handler, c) // 全局中间件不作用于观察者，避免权限类中间件对每条消息发出提示
		}
		if err != nil {
			b.reportError(c, err)
		}
	}

	var (
		h    HandlerFunc
		name string
	)
	err := safeCall(func(c *Context) error {
		h, name = b.selectHandler(c)
		return nil
	}, c)
	if err != nil {
		b.reportError(c, err)
		return
	}
	if h == nil {
		return
	}
	if b.LogCommands && name != "" {
		log.Println("用户", c.SentFrom().FullName(), "执行了", name, "操作")
	}
	if err := safeCall(chain(h, b.middlewares), c); err != nil {
		b.reportError(c, err)
	}
}

// ---------------------------------------------------------------------------
// 运行

// Run 以长轮询方式启动机器人，阻塞直到更新通道关闭（例如调用了 StopReceivingUpdates）。
func (b *Bot) Run() {
	_ = b.RunContext(context.Background())
}

// RunContext 以长轮询方式启动机器人，直到 ctx 被取消或更新通道关闭。
// 不同聊天的更新并发处理，同一聊天内按顺序处理；返回前会等待正在执行的处理器结束。
// ctx 取消时返回 ctx.Err()，更新通道关闭时返回 nil。
func (b *Bot) RunContext(ctx context.Context) error {
	if b.BotAPI == nil {
		panic("tgbotapi: Bot.api is nil")
	}

	u := NewUpdate(0)
	u.Timeout = 60
	updates := b.GetUpdatesChan(u)

	// ctx 取消时先停止拉取，避免在等待处理器结束期间继续向 Telegram 确认新的更新。
	stop := context.AfterFunc(ctx, b.StopReceivingUpdates)
	defer stop()

	return b.Serve(ctx, updates)
}

// channelBotUserID 是 Telegram 用来代表"以频道身份发言"的用户 ID（@Channel_Bot）。
const channelBotUserID = 136817688

// Serve 用已注册的处理器处理来自任意更新通道的更新，例如 ListenForWebhook 返回的通道。
// 调度方式与 RunContext 相同，同时在后台执行 DeleteLater 安排的延迟删除；
// ctx 取消时返回 ctx.Err()，通道关闭时返回 nil，返回前会等待正在执行的处理器结束。
// Serve 不会停止更新来源本身。
func (b *Bot) Serve(ctx context.Context, updates UpdatesChannel) error {
	b.InitMap()
	d := newDispatcher(b.MaxConcurrency)

	deleterCtx, stopDeleter := context.WithCancel(ctx)
	deleterDone := make(chan struct{})
	go func() {
		defer close(deleterDone)
		b.runDeleter(deleterCtx)
	}()
	defer func() {
		stopDeleter()
		<-deleterDone
	}()

	// 以启动时刻为基准，丢弃启动前已经堆积的消息。消息时间只精确到秒，
	// 所以基准向下取整到秒，避免把启动同一秒内发来的消息误丢。
	startupTime := time.Now().Truncate(time.Second)

	for {
		select {
		case <-ctx.Done():
			d.wait()
			return ctx.Err()
		case msg, ok := <-updates:
			if !ok {
				d.wait()
				return nil
			}
			if msg.Message != nil && msg.Message.Time().Before(startupTime) {
				continue
			}
			if msg.GuestMessage != nil && msg.GuestMessage.Time().Before(startupTime) {
				continue
			}
			if msg.Message != nil && msg.Message.IsCommand() && msg.Message.From != nil && msg.Message.From.ID == channelBotUserID && b.IgnoreChannelCMD {
				continue
			}
			d.dispatch(msg, b.handleUpdate)
		}
	}
}

// callbackOwnerPrefix 标记回调数据最后一段为按钮所属用户，由 Button.For 写入。
const callbackOwnerPrefix = "@"

// owner 返回 Button.For 写入的按钮所属用户 ID。
func (c CallbackData) owner() (int64, bool) {
	if len(c) < 2 {
		return 0, false
	}
	last := c[len(c)-1]
	if !strings.HasPrefix(last, callbackOwnerPrefix) {
		return 0, false
	}
	id, err := strconv.ParseInt(last[len(callbackOwnerPrefix):], 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

// withoutOwner 去掉 Button.For 写入的所属用户段。
func (c CallbackData) withoutOwner() CallbackData {
	if _, ok := c.owner(); ok {
		return c[:len(c)-1]
	}
	return c
}
