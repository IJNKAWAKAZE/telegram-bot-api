package tgbotapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	defaultBotMu sync.RWMutex
	defaultBot   *BotAPI
)

func setDefaultBot(api *BotAPI) {
	defaultBotMu.Lock()
	defaultBot = api
	defaultBotMu.Unlock()
}

func getDefaultBot() *BotAPI {
	defaultBotMu.RLock()
	defer defaultBotMu.RUnlock()
	return defaultBot
}

func chooseBot(apis ...*BotAPI) *BotAPI {
	for _, api := range apis {
		if api != nil {
			return api
		}
	}

	return getDefaultBot()
}

const (
	NoMessagesPermission = "noMessagesPermission" // 无消息权限
	AllPermissions       = "allPermissions"       // 全部权限
)

// CallbackData 表示按逗号分隔的回调查询数据。
type CallbackData []string

// NewCallbackData 将任意参数格式化为回调数据。
func NewCallbackData(parts ...any) CallbackData {
	data := make(CallbackData, len(parts))
	for i, part := range parts {
		data[i] = fmt.Sprint(part)
	}
	return data
}

// ParseCallbackData 解析按逗号分隔的回调查询数据。
func ParseCallbackData(data string) CallbackData {
	if data == "" {
		return CallbackData{}
	}
	return strings.Split(data, ",")
}

// Encode 返回用逗号拼接后的回调数据。
func (c CallbackData) Encode() string {
	return strings.Join(c, ",")
}

// String 返回用逗号拼接后的回调数据。
func (c CallbackData) String() string {
	return c.Encode()
}

// StringAt 返回指定位置的字符串，越界时返回空字符串。
func (c CallbackData) StringAt(index int) string {
	if index < 0 || index >= len(c) {
		return ""
	}
	return c[index]
}

// IntAt 返回指定位置的整数。
func (c CallbackData) IntAt(index int) (int, error) {
	return strconv.Atoi(c.StringAt(index))
}

// Int64At 返回指定位置的 64 位整数。
func (c CallbackData) Int64At(index int) (int64, error) {
	return strconv.ParseInt(c.StringAt(index), 10, 64)
}

// ExpiringSet 是带过期时间的字符串集合，适合保存待验证成员等临时状态。
type ExpiringSet struct {
	mu     sync.Mutex
	values map[string]time.Time
}

// NewExpiringSet 创建带过期时间的字符串集合。
func NewExpiringSet() *ExpiringSet {
	return &ExpiringSet{values: make(map[string]time.Time)}
}

// Add 添加一个会在 ttl 后过期的 key。
func (s *ExpiringSet) Add(key string, ttl time.Duration) {
	s.mu.Lock()
	s.values[key] = time.Now().Add(ttl)
	s.mu.Unlock()
}

// Contains 检查 key 是否存在且未过期。
func (s *ExpiringSet) Contains(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	expiresAt, ok := s.values[key]
	if !ok {
		return false
	}
	if !expiresAt.IsZero() && time.Now().After(expiresAt) {
		delete(s.values, key)
		return false
	}
	return true
}

// Pop 原子取出并删除 key。
func (s *ExpiringSet) Pop(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	expiresAt, ok := s.values[key]
	if !ok {
		return false
	}
	delete(s.values, key)
	return expiresAt.IsZero() || time.Now().Before(expiresAt)
}

// Delete 删除指定 key。
func (s *ExpiringSet) Delete(key string) {
	s.mu.Lock()
	delete(s.values, key)
	s.mu.Unlock()
}

type waitState struct {
	Key  string // 等待消息处理器的注册名称。
	Data any    // 可选。传递给等待上下文处理器的数据。
}

type waitContextCallback = func(update Update, data any) error

type ephemeralCallback struct {
	handler   callbackFunction // 临时回调查询对应的处理器。
	userID    int64            // 可选。允许触发该回调的用户 ID，0 表示不限制。
	expiresAt time.Time        // 可选。回调过期时间，零值表示不会过期。
}

type Bot struct {
	*BotAPI                                                // 嵌入底层 Telegram API 客户端，Bot 可直接调用所有 API 方法。
	OwnerID                 int64                          // 机器人所有者用户 ID。
	MaxConcurrency          int                            // 同时执行的处理器上限，<=0 时使用 DefaultMaxConcurrency；设为 1 则所有更新串行处理。
	usernameOnce            sync.Once                      // 保证机器人用户名只查询一次。
	username                string                         // 缓存后的机器人用户名。
	waitMessageMu           sync.RWMutex                   // 保护等待消息状态的读写锁。
	waitMessages            map[int64]waitState            // 按用户 ID 保存的等待消息状态。
	callbackMu              sync.RWMutex                   // 保护临时回调表的读写锁。
	ephemeralCallbacks      map[string]ephemeralCallback   // 按随机 ID 保存的临时回调。
	observerProcessorSlice  []*genericMatchProcessor       // 观察者处理器，只处理更新但不阻断正常路由。
	matchProcessorSlice     []*genericMatchProcessor       // 通用匹配处理器。
	commandProcessor        map[string]callbackFunction    // 普通命令处理器。
	privateCommandProcessor map[string]callbackFunction    // 私聊命令处理器。
	photoCommandProcess     map[string]callbackFunction    // 图片命令处理器。
	replyCommandProcess     map[string]callbackFunction    // 回复命令处理器。
	inlineQueryProcess      []*inlineMatcher               // 内联查询前缀匹配处理器。
	callbackQueryProcess    map[string]callbackFunction    // 回调查询处理器。
	waitMsgProcess          map[string]callbackFunction    // 等待消息处理器。
	waitContextProcess      map[string]waitContextCallback // 可接收上下文数据的等待消息处理器。
}

func NewBot(api *BotAPI) *Bot {
	bot := &Bot{BotAPI: api}
	bot.InitMap()
	return bot
}

func (api *BotAPI) AddHandle() *Bot {
	return NewBot(api)
}

func (bot *Bot) botUsername() string {
	bot.usernameOnce.Do(func() {
		if bot.BotAPI == nil {
			return
		}

		me, err := bot.GetMe()
		if err != nil {
			log.Printf("tgbotapi: get bot username failed: %v\n", err)
			return
		}

		bot.username = me.UserName
	})

	return bot.username
}

func (b *Bot) InitMap() {
	b.callbackQueryProcess = make(map[string]callbackFunction)
	b.commandProcessor = make(map[string]callbackFunction)
	b.privateCommandProcessor = make(map[string]callbackFunction)
	b.waitMsgProcess = make(map[string]callbackFunction)
	b.waitContextProcess = make(map[string]waitContextCallback)
	b.waitMessages = make(map[int64]waitState)
	b.ephemeralCallbacks = make(map[string]ephemeralCallback)
	b.photoCommandProcess = make(map[string]callbackFunction)
	b.replyCommandProcess = make(map[string]callbackFunction)
}

// SetWaitMessage 保存用户在私聊下一步消息中期望匹配的处理器名称。
// 等待状态不会过期，会一直保留到用户回复或调用 ClearWaitMessage。
func (b *Bot) SetWaitMessage(userID int64, waitKey string, data ...any) {
	var payload any
	if len(data) > 0 {
		payload = data[0]
	}

	b.waitMessageMu.Lock()
	if b.waitMessages == nil {
		b.waitMessages = make(map[int64]waitState)
	}
	b.waitMessages[userID] = waitState{Key: waitKey, Data: payload}
	b.waitMessageMu.Unlock()
}

// ClearWaitMessage 清除用户在私聊中的等待状态。
func (b *Bot) ClearWaitMessage(userID int64) {
	b.waitMessageMu.Lock()
	delete(b.waitMessages, userID)
	b.waitMessageMu.Unlock()
}

// HasWaitMessage 检查用户是否存在等待中的消息状态。
func (b *Bot) HasWaitMessage(userID int64) bool {
	b.waitMessageMu.RLock()
	defer b.waitMessageMu.RUnlock()

	_, ok := b.waitMessages[userID]
	return ok
}

func (b *Bot) takeWaitMessage(userID int64) (waitState, bool) {
	b.waitMessageMu.Lock()
	defer b.waitMessageMu.Unlock()

	state, ok := b.waitMessages[userID]
	if !ok {
		return waitState{}, false
	}

	delete(b.waitMessages, userID)
	return state, true
}

type callbackFunction = func(update Update) error
type inlineMatcher struct {
	prefix    string
	processor callbackFunction
}
type genericMatchProcessor struct {
	MatchFunc func(Update) bool
	Processor callbackFunction
}

func (b *Bot) NewProcessor(match func(Update) bool, processor func(update Update) error) {
	b.matchProcessorSlice = append(b.matchProcessorSlice,
		&genericMatchProcessor{
			MatchFunc: match,
			Processor: processor,
		},
	)
}

func (b *Bot) NewObserverProcessor(match func(Update) bool, processor func(update Update) error) {
	b.observerProcessorSlice = append(b.observerProcessorSlice,
		&genericMatchProcessor{
			MatchFunc: match,
			Processor: processor,
		},
	)
}

func (b *Bot) NewMemberProcessor(processor func(update Update) error) {
	b.NewProcessor(func(update Update) bool {
		return update.Message != nil && len(update.Message.NewChatMembers) > 0
	}, processor)
}

func (b *Bot) JoinRequestProcessor(processor func(update Update) error) {
	b.NewProcessor(func(update Update) bool {
		return update.ChatJoinRequest != nil
	}, processor)
}

func (b *Bot) LeftMemberProcessor(processor func(update Update) error) {
	b.NewProcessor(func(update Update) bool {
		return update.Message != nil && update.Message.LeftChatMember != nil
	}, processor)
}

func (b *Bot) NewCallBackProcessor(callBackType string, processor func(update Update) error) {

	b.addProcessor(callBackType, processor, b.callbackQueryProcess)
}

func (b *Bot) NewCommandProcessor(command string, processor func(update Update) error) {

	b.addProcessor(command, processor, b.commandProcessor)
}

func (b *Bot) NewPrivateCommandProcessor(command string, processor func(update Update) error) {

	b.addProcessor(command, processor, b.privateCommandProcessor)
}

func (b *Bot) NewWaitMessageProcessor(waitMessage string, processor func(update Update) error) {

	b.addProcessor(waitMessage, processor, b.waitMsgProcess)
}

// NewWaitContextProcessor 注册一个可以接收等待上下文数据的处理器。
func (b *Bot) NewWaitContextProcessor(waitMessage string, processor func(update Update, data any) error) {
	b.waitContextProcess[waitMessage] = processor
}

func (b *Bot) NewPhotoMessageProcessor(command string, processor func(update Update) error) {

	b.addProcessor(command, processor, b.photoCommandProcess)
}

func (b *Bot) NewReplyMessageProcessor(command string, processor func(update Update) error) {

	b.addProcessor(command, processor, b.replyCommandProcess)
}

func (b *Bot) NewInlineQueryProcessor(command string, processor callbackFunction) {
	b.inlineQueryProcess = append(b.inlineQueryProcess, &inlineMatcher{
		prefix:    command,
		processor: processor,
	})
}

// RequireAdmin 包装处理器，仅允许创建者或管理员调用。
func (b *Bot) RequireAdmin(permissions uint16, processor callbackFunction) callbackFunction {
	return func(update Update) error {
		if b.BotAPI == nil {
			return errors.New("tgbotapi: Bot.api is nil")
		}

		chatID := update.ChatID()
		userID := update.UserID()
		if chatID == 0 || userID == 0 || !b.IsAdminWithPermissions(chatID, userID, permissions) {
			if chatID != 0 {
				_, _ = b.SendText(chatID, "无使用权限！")
			}
			return nil
		}

		return processor(update)
	}
}

// SetOwnerID 设置机器人所有者用户 ID。
func (b *Bot) SetOwnerID(ownerID int64) {
	b.OwnerID = ownerID
}

// IsOwner 检查用户是否为机器人所有者。
func (b *Bot) IsOwner(userID int64) bool {
	return b != nil && b.OwnerID != 0 && userID != 0 && b.OwnerID == userID
}

// RequireOwner 包装处理器，仅允许机器人所有者调用。
func (b *Bot) RequireOwner(processor callbackFunction) callbackFunction {
	return func(update Update) error {
		if b == nil || b.BotAPI == nil {
			return errors.New("tgbotapi: Bot.api is nil")
		}

		chatID := update.ChatID()
		userID := update.UserID()
		if chatID == 0 || userID == 0 || !b.IsOwner(userID) {
			if chatID != 0 {
				_, _ = b.SendText(chatID, "无使用权限！")
			}
			return nil
		}

		return processor(update)
	}
}

// NewOwnerCommandProcessor 注册仅机器人所有者可用的命令处理器。
func (b *Bot) NewOwnerCommandProcessor(command string, processor callbackFunction) {
	b.NewCommandProcessor(command, b.RequireOwner(processor))
}

// NewOwnerPrivateCommandProcessor 注册仅机器人所有者可用的私聊命令处理器。
func (b *Bot) NewOwnerPrivateCommandProcessor(command string, processor callbackFunction) {
	b.NewPrivateCommandProcessor(command, b.RequireOwner(processor))
}

// NewAdminCommandProcessor 注册仅管理员可用的命令处理器。
func (b *Bot) NewAdminCommandProcessor(command string, processor callbackFunction) {
	b.NewCommandProcessor(command, b.RequireAdmin(0, processor))
}

// NewAdminCommandProcessorWithPermissions 注册需要指定管理权限的命令处理器。
func (b *Bot) NewAdminCommandProcessorWithPermissions(command string, permissions uint16, processor callbackFunction) {
	b.NewCommandProcessor(command, b.RequireAdmin(permissions, processor))
}

// NewAdminPrivateCommandProcessor 注册仅管理员可用的私聊命令处理器。
func (b *Bot) NewAdminPrivateCommandProcessor(command string, processor callbackFunction) {
	b.NewPrivateCommandProcessor(command, b.RequireAdmin(0, processor))
}

// NewAdminPrivateCommandProcessorWithPermissions 注册需要指定管理权限的私聊命令处理器。
func (b *Bot) NewAdminPrivateCommandProcessorWithPermissions(command string, permissions uint16, processor callbackFunction) {
	b.NewPrivateCommandProcessor(command, b.RequireAdmin(permissions, processor))
}

// DefaultEphemeralCallbackTTL 是临时回调的默认过期时间。
const DefaultEphemeralCallbackTTL = 5 * time.Minute

// RegisterEphemeralCallback 注册一个用随机 ID 标识的临时回调。
// 返回的 ID 可由调用方拼入 callback_data；ttl 小于等于 0 时不会过期。
func (b *Bot) RegisterEphemeralCallback(handler callbackFunction, ttl time.Duration, userID ...int64) (string, error) {
	if handler == nil {
		return "", errors.New("tgbotapi: ephemeral callback handler is nil")
	}

	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("tgbotapi: generate callback id: %w", err)
	}
	id := hex.EncodeToString(raw)

	var ownerID int64
	if len(userID) > 0 {
		ownerID = userID[0]
	}

	entry := ephemeralCallback{handler: handler, userID: ownerID}
	if ttl > 0 {
		entry.expiresAt = time.Now().Add(ttl)
	}

	b.callbackMu.Lock()
	if b.ephemeralCallbacks == nil {
		b.ephemeralCallbacks = make(map[string]ephemeralCallback)
	}
	b.ephemeralCallbacks[id] = entry
	b.callbackMu.Unlock()

	return id, nil
}

func (b *Bot) takeEphemeralCallback(data string, userID int64) (callbackFunction, bool) {
	b.callbackMu.Lock()
	defer b.callbackMu.Unlock()

	entry, ok := b.ephemeralCallbacks[data]
	if !ok {
		return nil, false
	}
	if entry.userID != 0 && entry.userID != userID {
		return nil, false
	}
	if !entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt) {
		delete(b.ephemeralCallbacks, data)
		return nil, false
	}

	delete(b.ephemeralCallbacks, data)
	return entry.handler, true
}

func (b *Bot) addProcessor(command string, processor callbackFunction, funcMap map[string]callbackFunction) {
	_, ok := funcMap[command]
	if ok {
		log.Printf("command %s is already added overriding \n", command)
	}
	funcMap[command] = processor
}
func recoverWrap(function callbackFunction) callbackFunction {
	return func(msg Update) error {
		defer func() {
			if r := recover(); r != nil {
				s := string(debug.Stack())
				log.Printf("Recovered err=%v, stack=%s\n", r, s)
			}
		}()
		return function(msg)
	}
}

func firstCommand(text string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return ""
	}

	return fields[0]
}

func (bot *Bot) selectFunction(msg Update) (callbackFunction, string) {
	// 通用优先
	for _, k := range bot.matchProcessorSlice {
		if k.MatchFunc(msg) {
			return k.Processor, ""
		}
	}
	if msg.Message != nil {
		//照片相关cmd
		if len(msg.Message.Photo) > 0 {
			suffix := "@" + bot.botUsername()
			caption, _ := strings.CutSuffix(msg.Message.Caption, suffix)
			command := firstCommand(caption)
			result, ok := bot.photoCommandProcess[command]
			if ok {
				return result, command
			}
		}
		if msg.Message.ReplyToMessage != nil {
			suffix := "@" + bot.botUsername()
			text, _ := strings.CutSuffix(msg.Message.Text, suffix)
			command := firstCommand(text)
			result, ok := bot.replyCommandProcess[command]
			if ok {
				return result, command
			}
		}
		//私人命令
		command := msg.Message.Command()
		if msg.Message.Chat.IsPrivate() {
			result, ok := bot.privateCommandProcessor[command]
			if ok {
				return result, command
			}
			if msg.Message.From != nil {
				state, ok := bot.takeWaitMessage(msg.Message.From.ID)
				if ok {
					if processor, exists := bot.waitContextProcess[state.Key]; exists {
						return func(update Update) error {
							return processor(update, state.Data)
						}, state.Key
					}
					processor, exists := bot.waitMsgProcess[state.Key]
					if !exists {
						log.Printf("tgbotapi: wait message processor %q not found\n", state.Key)
						return nil, ""
					}
					return processor, state.Key
				}
			}
		}
		//正常命令
		result, ok := bot.commandProcessor[command]
		if ok {
			return result, command
		}
	}
	// 回调
	if msg.CallbackQuery != nil {
		callbackData := msg.CallbackData()
		var callbackUserID int64
		if msg.CallbackQuery.From != nil {
			callbackUserID = msg.CallbackQuery.From.ID
		}
		if handler, ok := bot.takeEphemeralCallback(callbackData, callbackUserID); ok {
			return handler, ""
		}
		callback_q := strings.Split(callbackData, ",")[0]
		result, ok := bot.callbackQueryProcess[callback_q]
		if ok {
			return result, ""
		}
	}
	//内联
	if msg.InlineQuery != nil {
		for _, v := range bot.inlineQueryProcess {
			if strings.HasPrefix(msg.InlineQuery.Query, v.prefix) {
				return v.processor, ""
			}
		}
	}
	return nil, ""
}

func (bot *Bot) runObservers(msg Update) {
	for _, k := range bot.observerProcessorSlice {
		if k.MatchFunc(msg) {
			if err := recoverWrap(k.Processor)(msg); err != nil {
				log.Println("Observer Error", err.Error())
			}
		}
	}
}

// Run 以长轮询方式启动机器人，阻塞直到更新通道关闭（例如调用了 StopReceivingUpdates）。
func (bot *Bot) Run() {
	_ = bot.RunContext(context.Background())
}

// RunContext 以长轮询方式启动机器人，直到 ctx 被取消或更新通道关闭。
// 不同聊天的更新并发处理，同一聊天内按顺序处理；返回前会等待正在执行的处理器结束。
// ctx 取消时返回 ctx.Err()，更新通道关闭时返回 nil。
func (bot *Bot) RunContext(ctx context.Context) error {
	if bot.BotAPI == nil {
		panic("tgbotapi: Bot.api is nil")
	}

	u := NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)
	if updates == nil {
		panic("updates is nil")
	}

	// ctx 取消时先停止拉取，避免在等待处理器结束期间继续向 Telegram 确认新的更新。
	stop := context.AfterFunc(ctx, bot.StopReceivingUpdates)
	defer stop()

	return bot.Serve(ctx, updates)
}

// Serve 用已注册的处理器处理来自任意更新通道的更新，例如 ListenForWebhook 返回的通道。
// 调度方式与 RunContext 相同；ctx 取消时返回 ctx.Err()，通道关闭时返回 nil，
// 返回前会等待正在执行的处理器结束。Serve 不会停止更新来源本身。
func (bot *Bot) Serve(ctx context.Context, updates UpdatesChannel) error {
	d := newDispatcher(bot.MaxConcurrency)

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
			if msg.Message != nil && msg.Message.IsCommand() && msg.Message.From != nil && msg.Message.From.ID == channelBotUserID && bot.IgnoreChannelCMD {
				continue
			}
			d.dispatch(msg, bot.handleUpdate)
		}
	}
}

// channelBotUserID 是 Telegram 用来代表"以频道身份发言"的用户 ID（@Channel_Bot）。
const channelBotUserID = 136817688

// handleUpdate 依次执行观察者和匹配到的处理器；任何 panic 都会被记录而不会终止机器人。
func (bot *Bot) handleUpdate(msg Update) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Recovered err=%v, stack=%s\n", r, debug.Stack())
		}
	}()

	bot.runObservers(msg)
	process, command := bot.selectFunction(msg)
	if process == nil {
		return
	}
	if command != "" {
		log.Println("用户", msg.SentFrom().FullName(), "执行了", command, "操作")
	}
	if err := recoverWrap(process)(msg); err != nil {
		log.Println("Plugin Error", err.Error())
	}
}

// IsAdmin 是否是创建者或管理员
func (bot *BotAPI) IsAdmin(chatId, userId int64) bool {
	return bot.IsAdminWithPermissions(chatId, userId, 0)
}

// IsAdminWithPermissions 权限检查
func (bot *BotAPI) IsAdminWithPermissions(chatId, userId int64, requiredPermissions uint16) bool {
	getChatMemberConfig := GetChatMemberConfig{
		ChatConfigWithUser: ChatConfigWithUser{
			ChatID: chatId,
			UserID: userId,
		},
	}
	memberInfo, _ := bot.GetChatMember(getChatMemberConfig)
	if memberInfo.Status == "creator" {
		return true
	} else if memberInfo.Status == "administrator" {
		if requiredPermissions == 0 {
			return true
		}
		adminPermission := convertAdminRightToInt(memberInfo)
		if adminPermission&requiredPermissions == requiredPermissions {
			return true
		}
	}
	return false
}

const (
	AdminIsAnonymous = 1 << iota
	AdminCanManageChat
	AdminCanDeleteMessages
	AdminCanManageVideoChats
	AdminCanRestrictMembers
	AdminCanPromoteMembers
	AdminCanChangeInfo
	AdminCanInviteUsers
	AdminCanPostMessages
	AdminCanEditMessages
	AdminCanPinMessages
	AdminCanManageTags
)

func convertAdminRightToInt(chatMember ChatMember) uint16 {
	var result = uint16(0)
	if chatMember.IsAnonymous {
		result |= AdminIsAnonymous
	}
	if chatMember.CanManageChat {
		result |= AdminCanManageChat
	}
	if chatMember.CanDeleteMessages {
		result |= AdminCanDeleteMessages
	}
	if chatMember.CanManageVideoChats {
		result |= AdminCanManageVideoChats
	}
	if chatMember.CanRestrictMembers {
		result |= AdminCanRestrictMembers
	}
	if chatMember.CanPromoteMembers {
		result |= AdminCanPromoteMembers
	}
	if chatMember.CanChangeInfo {
		result |= AdminCanChangeInfo
	}
	if chatMember.CanInviteUsers {
		result |= AdminCanInviteUsers
	}
	if chatMember.CanPostMessages {
		result |= AdminCanPostMessages
	}
	if chatMember.CanEditMessages {
		result |= AdminCanEditMessages
	}
	if chatMember.CanPinMessages {
		result |= AdminCanPinMessages
	}
	if chatMember.CanManageTags {
		result |= AdminCanManageTags
	}
	return result
}

// RestrictChatMember 修改用户权限
func (bot *BotAPI) RestrictChatMember(chatId, userId int64, permissionType string) (bool, error) {
	var permissions *ChatPermissions

	switch permissionType {
	case NoMessagesPermission:
		permissions = &ChatPermissions{
			CanSendMessages: false,
		}
	case AllPermissions:
		permissions = &ChatPermissions{
			CanSendMessages:       true,
			CanSendMediaMessages:  true,
			CanSendPolls:          true,
			CanSendOtherMessages:  true,
			CanAddWebPagePreviews: true,
			CanInviteUsers:        true,
			CanChangeInfo:         true,
			CanPinMessages:        true,
			CanEditTag:            true,
		}
	default:
		return false, fmt.Errorf("tgbotapi: unknown permission type %q", permissionType)
	}

	restrictChatMemberConfig := RestrictChatMemberConfig{
		Permissions: permissions,
		ChatMemberConfig: ChatMemberConfig{
			ChatID: chatId,
			UserID: userId,
		},
	}
	return bot.requestBool(restrictChatMemberConfig)
}

// BanChatMember 封禁用户
func (bot *BotAPI) BanChatMember(chatId, userId int64) (bool, error) {
	banChatMemberConfig := BanChatMemberConfig{
		ChatMemberConfig: ChatMemberConfig{
			ChatID: chatId,
			UserID: userId,
		},
		RevokeMessages: true,
	}
	return bot.requestBool(banChatMemberConfig)
}

// UnbanChatMember 解封用户
func (bot *BotAPI) UnbanChatMember(chatId, userId int64) (bool, error) {
	unbanChatMemberConfig := UnbanChatMemberConfig{
		ChatMemberConfig: ChatMemberConfig{
			ChatID: chatId,
			UserID: userId,
		},
		OnlyIfBanned: true,
	}
	return bot.requestBool(unbanChatMemberConfig)
}

// ApproveChatJoinRequest 同意入群申请
func (bot *BotAPI) ApproveChatJoinRequest(chatId, userId int64) (bool, error) {
	approveChatJoinRequest := ApproveChatJoinRequestConfig{
		ChatConfig: ChatConfig{
			ChatID: chatId,
		}, UserID: userId,
	}
	return bot.requestBool(approveChatJoinRequest)
}

// DeclineChatJoinRequest 拒绝入群申请
func (bot *BotAPI) DeclineChatJoinRequest(chatId, userId int64) (bool, error) {
	declineChatJoinRequest := DeclineChatJoinRequest{
		ChatConfig: ChatConfig{
			ChatID: chatId,
		}, UserID: userId,
	}
	return bot.requestBool(declineChatJoinRequest)
}

const (
	CREATOR = iota
	ADMINISTRATOR
	RESTRICTED
	LEFT
	MEMBER
	KICKED
	UNKNOWN
)

// GetChatMemberStatus 获取用户的群组状态
func (bot *BotAPI) GetChatMemberStatus(chatId, userId int64) int {
	status, err := bot.GetChatMemberStatusWithError(chatId, userId)
	if err != nil {
		log.Printf("tgbotapi: get chat member status failed: %v\n", err)
		return UNKNOWN
	}

	return status
}

// GetChatMemberStatusWithError 获取用户的群组状态，并返回 API 错误。
func (bot *BotAPI) GetChatMemberStatusWithError(chatId, userId int64) (int, error) {
	config := GetChatMemberConfig{
		ChatConfigWithUser{ChatID: chatId, UserID: userId},
	}
	member, err := bot.GetChatMember(config)
	if err != nil {
		return UNKNOWN, err
	}

	switch member.Status {
	case "creator":
		return CREATOR, nil
	case "administrator":
		return ADMINISTRATOR, nil
	case "restricted":
		return RESTRICTED, nil
	case "left":
		return LEFT, nil
	case "member":
		return MEMBER, nil
	case "kicked":
		return KICKED, nil
	default:
		return UNKNOWN, nil
	}
}

// GetChatInfo 获取群组或用户信息
func (bot *BotAPI) GetChatInfo(chatId int64) (Chat, error) {
	config := ChatInfoConfig{
		ChatConfig: ChatConfig{ChatID: chatId},
	}
	return bot.GetChat(config)
}

// SetMemberTag 设置成员头衔
func (bot *BotAPI) SetMemberTag(chatId int64, userId int64, tag string) (bool, error) {
	if len([]rune(tag)) > 16 {
		return false, errors.New("tag too long")
	}

	chatMemberTagConfig := ChatMemberTagConfig{
		chatID: chatId,
		userID: userId,
		tag:    tag,
	}

	return bot.requestBool(chatMemberTagConfig)
}

// FullName 获取用户全名
func (u *User) FullName() string {
	if u == nil {
		return ""
	}

	name := u.FirstName
	if u.LastName != "" {
		name += " " + u.LastName
	}

	return name
}

// Delete 删除消息
func (m *Message) Delete(apis ...*BotAPI) (*APIResponse, error) {
	if m == nil || m.Chat == nil {
		return nil, errors.New("tgbotapi: message or chat is nil")
	}

	api := chooseBot(apis...)
	if api == nil {
		return nil, errors.New("tgbotapi: no bot API available")
	}

	delMsg := NewDeleteMessage(m.Chat.ID, m.MessageID)
	return api.Request(delMsg)
}

// Delete 删除回调消息
func (c *CallbackQuery) Delete(apis ...*BotAPI) (*APIResponse, error) {
	if c == nil || c.Message == nil || c.Message.Chat == nil {
		return nil, errors.New("tgbotapi: callback query or message chat is nil")
	}

	api := chooseBot(apis...)
	if api == nil {
		return nil, errors.New("tgbotapi: no bot API available")
	}

	delMsg := NewDeleteMessage(c.Message.Chat.ID, c.Message.MessageID)
	return api.Request(delMsg)
}

// Answer 回调响应
func (c *CallbackQuery) Answer(showAlert bool, text string, apis ...*BotAPI) (*APIResponse, error) {
	if c == nil {
		return nil, errors.New("tgbotapi: callback query is nil")
	}

	api := chooseBot(apis...)
	if api == nil {
		return nil, errors.New("tgbotapi: no bot API available")
	}

	answer := NewCallback(c.ID, text)
	if showAlert {
		answer = NewCallbackWithAlert(c.ID, text)
	}
	return api.Request(answer)
}

// SendText 发送普通文本消息。
func (bot *BotAPI) SendText(chatID int64, text string) (Message, error) {
	return bot.Send(NewMessage(chatID, text))
}

// ReplyText 回复指定消息。
func (bot *BotAPI) ReplyText(chatID int64, replyToMessageID int64, text string) (Message, error) {
	message := NewMessage(chatID, text)
	message.ReplyToMessageID = replyToMessageID
	return bot.Send(message)
}

// SendMarkdownV2 发送 MarkdownV2 文本消息，可选择回复某条消息。
func (bot *BotAPI) SendMarkdownV2(chatID int64, text string, replyToMessageID ...int64) (Message, error) {
	message := NewMessage(chatID, text)
	message.ParseMode = ModeMarkdownV2
	if len(replyToMessageID) > 0 {
		message.ReplyToMessageID = replyToMessageID[0]
	}
	return bot.Send(message)
}

// SendPhotoBytes 发送字节图片。
func (bot *BotAPI) SendPhotoBytes(chatID int64, data []byte, filename string) (Message, error) {
	photo := NewPhoto(chatID, FileBytes{Bytes: data, Name: filename})
	return bot.Send(photo)
}

// SendDocumentBytes 发送字节文件。
func (bot *BotAPI) SendDocumentBytes(chatID int64, data []byte, filename string) (Message, error) {
	document := NewDocument(chatID, FileBytes{Bytes: data, Name: filename})
	return bot.Send(document)
}

// SendChatAction 发送聊天动作，例如 typing 或 upload_photo。成功则返回 True
func (bot *BotAPI) SendChatAction(chatID int64, action string) (bool, error) {
	return bot.requestBool(NewChatAction(chatID, action))
}

// Reply 回复消息，使用默认 Bot 或通过参数指定的 Bot。
func (m *Message) Reply(text string, apis ...*BotAPI) (Message, error) {
	if m == nil || m.Chat == nil {
		return Message{}, errors.New("tgbotapi: message or chat is nil")
	}

	api := chooseBot(apis...)
	if api == nil {
		return Message{}, errors.New("tgbotapi: no bot API available")
	}

	return api.ReplyText(m.Chat.ID, m.MessageID, text)
}

// ReplyMarkdownV2 以 MarkdownV2 格式回复消息。
func (m *Message) ReplyMarkdownV2(text string, apis ...*BotAPI) (Message, error) {
	if m == nil || m.Chat == nil {
		return Message{}, errors.New("tgbotapi: message or chat is nil")
	}

	api := chooseBot(apis...)
	if api == nil {
		return Message{}, errors.New("tgbotapi: no bot API available")
	}

	message := NewMessage(m.Chat.ID, text)
	message.ParseMode = ModeMarkdownV2
	message.ReplyToMessageID = m.MessageID
	return api.Send(message)
}

// DownloadFile 下载 Telegram 文件，返回内容流和文件扩展名。
func (bot *BotAPI) DownloadFile(fileID string) (io.ReadCloser, string, error) {
	url, err := bot.GetFileDirectURL(fileID)
	if err != nil {
		return nil, "", err
	}

	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, "", bot.redactError(err)
	}
	response, err := bot.Client.Do(request)
	if err != nil {
		return nil, "", bot.redactError(err)
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, "", fmt.Errorf("tgbotapi: download file status %d", response.StatusCode)
	}

	extension := strings.TrimPrefix(path.Ext(url), ".")
	return response.Body, extension, nil
}

// DownloadFileBytes 下载 Telegram 文件并返回全部内容。
func (bot *BotAPI) DownloadFileBytes(fileID string) ([]byte, string, error) {
	body, extension, err := bot.DownloadFile(fileID)
	if err != nil {
		return nil, extension, err
	}
	defer body.Close()

	data, err := io.ReadAll(body)
	return data, extension, err
}

// DeleteMessageAfter 延迟删除消息。
func (bot *BotAPI) DeleteMessageAfter(chatID int64, messageID int64, delay time.Duration) {
	if bot == nil || delay < 0 {
		return
	}

	time.AfterFunc(delay, func() {
		_, _ = bot.Request(NewDeleteMessage(chatID, messageID))
	})
}

// DeleteAfter 延迟删除当前消息。
func (m *Message) DeleteAfter(delay time.Duration, apis ...*BotAPI) error {
	if m == nil || m.Chat == nil {
		return errors.New("tgbotapi: message or chat is nil")
	}

	api := chooseBot(apis...)
	if api == nil {
		return errors.New("tgbotapi: no bot API available")
	}

	api.DeleteMessageAfter(m.Chat.ID, m.MessageID, delay)
	return nil
}

// MessageCleaner 在后台批量调度延迟删除消息。
type MessageCleaner struct {
	api  *BotAPI
	once sync.Once
	stop chan struct{}
	wg   sync.WaitGroup
}

// NewMessageCleaner 创建消息清理器。
func NewMessageCleaner(api *BotAPI) *MessageCleaner {
	return &MessageCleaner{api: api, stop: make(chan struct{})}
}

// DeleteAfter 在指定延迟后删除消息。
func (c *MessageCleaner) DeleteAfter(chatID int64, messageID int64, delay time.Duration) {
	if c == nil || c.api == nil || delay < 0 {
		return
	}

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		timer := time.NewTimer(delay)
		defer timer.Stop()

		select {
		case <-timer.C:
			_, _ = c.api.Request(NewDeleteMessage(chatID, messageID))
		case <-c.stop:
		}
	}()
}

// Close 停止等待中的删除任务。
func (c *MessageCleaner) Close() {
	if c == nil {
		return
	}

	c.once.Do(func() {
		if c.stop != nil {
			close(c.stop)
		}
	})
	c.wg.Wait()
}
