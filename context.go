package tgbotapi

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Context 封装一次更新及其所属的 Bot，提供读取更新内容和回复的快捷方法。
// Update 的字段和方法（Message、CallbackQuery、ChatID()、UserID() 等）可以直接通过 Context 访问。
type Context struct {
	Update
	Bot *Bot

	waitData any
	answered atomic.Bool

	mu     sync.Mutex
	values map[string]any
}

func (b *Bot) newContext(u Update) *Context {
	return &Context{Update: u, Bot: b}
}

// API 返回底层 BotAPI，用于调用 Context 没有封装的方法。
func (c *Context) API() *BotAPI { return c.Bot.BotAPI }

// Set 在本次更新的处理过程中保存一个值，常用于中间件向处理器传递数据。
func (c *Context) Set(key string, value any) {
	c.mu.Lock()
	if c.values == nil {
		c.values = make(map[string]any)
	}
	c.values[key] = value
	c.mu.Unlock()
}

// Get 取出 Set 保存的值。
func (c *Context) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.values[key]
	return v, ok
}

// Msg 返回与本次更新相关的消息：普通消息、编辑后的消息、访客消息，或回调按钮所在的消息。
func (c *Context) Msg() *Message {
	switch {
	case c.Message != nil:
		return c.Message
	case c.EditedMessage != nil:
		return c.EditedMessage
	case c.GuestMessage != nil:
		return c.GuestMessage
	case c.CallbackQuery != nil:
		return c.CallbackQuery.Message
	default:
		return nil
	}
}

// Text 返回消息文本；图片等媒体消息返回说明文字；内联查询返回查询文本。
func (c *Context) Text() string {
	if c.InlineQuery != nil {
		return c.InlineQuery.Query
	}
	msg := c.Msg()
	if msg == nil {
		return ""
	}
	if msg.Text != "" {
		return msg.Text
	}
	return msg.Caption
}

// Command 返回不带 "/" 和 @ 后缀的命令名；不是命令时返回空字符串。
func (c *Context) Command() string {
	command, _ := parseCommand(c.Text(), c.Bot.botUsername())
	return command
}

// Args 返回参数列表：
// 命令消息返回命令后按空白分隔的各段；回调查询返回回调数据第一段之后的各段；
// 内联查询返回查询文本第一个词之后的各段。
func (c *Context) Args() []string {
	if c.CallbackQuery != nil {
		data := c.Data()
		if len(data) <= 1 {
			return nil
		}
		return data[1:]
	}
	fields := strings.Fields(c.Text())
	if len(fields) <= 1 {
		return nil
	}
	return fields[1:]
}

// Arg 返回第 index 个参数，越界时返回空字符串。
func (c *Context) Arg(index int) string {
	args := c.Args()
	if index < 0 || index >= len(args) {
		return ""
	}
	return args[index]
}

// Data 返回解析后的回调数据（已去掉 Button.For 写入的所属用户段）。
func (c *Context) Data() CallbackData {
	if c.CallbackQuery == nil {
		return nil
	}
	return ParseCallbackData(c.CallbackQuery.Data).withoutOwner()
}

// WaitData 返回 Context.Wait 或 SetWaitMessage 保存的附带数据。
func (c *Context) WaitData() any { return c.waitData }

// Wait 让当前用户的下一条私聊消息交给 key 对应的 Wait 处理器，data 可在处理器中通过 WaitData 取回。
func (c *Context) Wait(key string, data ...any) error {
	userID := c.UserID()
	if userID == 0 {
		return errors.New("tgbotapi: update has no sender")
	}
	c.Bot.SetWaitMessage(userID, key, data...)
	return nil
}

// ---------------------------------------------------------------------------
// 发送选项

// SendOption 调整发送消息时的参数，用于 Context.Send/Reply 等方法和 Bot.SendTo。
type SendOption func(*sendOptions)

type sendOptions struct {
	replyTo     int64
	noReply     bool
	markup      any
	err         error
	parseMode   string
	silent      bool
	protect     bool
	caption     string
	deleteAfter time.Duration
}

// WithReplyTo 回复指定消息。
func WithReplyTo(messageID int64) SendOption {
	return func(o *sendOptions) { o.replyTo = messageID }
}

// WithoutReply 让 Reply 系列方法不引用原消息，只发送到同一聊天。
func WithoutReply() SendOption {
	return func(o *sendOptions) { o.noReply = true }
}

// WithKeyboard 附加键盘，可以是 *Keyboard、InlineKeyboardMarkup、ReplyKeyboardMarkup、
// ReplyKeyboardRemove 或 ForceReply。*Keyboard 构建失败时，发送方法返回该错误。
func WithKeyboard(markup any) SendOption {
	return func(o *sendOptions) {
		if kb, ok := markup.(*Keyboard); ok {
			built, err := kb.Build()
			if err != nil {
				o.err = err
				return
			}
			o.markup = built
			return
		}
		o.markup = markup
	}
}

// WithParseMode 设置解析模式，例如 ModeMarkdownV2、ModeHTML。
func WithParseMode(mode string) SendOption {
	return func(o *sendOptions) { o.parseMode = mode }
}

// WithMarkdownV2 使用 MarkdownV2 解析文本或说明文字。
func WithMarkdownV2() SendOption { return WithParseMode(ModeMarkdownV2) }

// WithHTML 使用 HTML 解析文本或说明文字。
func WithHTML() SendOption { return WithParseMode(ModeHTML) }

// Silent 静默发送，接收者不会收到通知声音。
func Silent() SendOption {
	return func(o *sendOptions) { o.silent = true }
}

// Protected 保护内容，禁止转发和保存。
func Protected() SendOption {
	return func(o *sendOptions) { o.protect = true }
}

// WithCaption 设置图片、文件等媒体的说明文字。
func WithCaption(caption string) SendOption {
	return func(o *sendOptions) { o.caption = caption }
}

// DeleteAfter 发送成功后经过 d 自动删除这条消息（通过 Bot.DeleteLater，需要 Run/Serve 正在运行）。
func DeleteAfter(d time.Duration) SendOption {
	return func(o *sendOptions) { o.deleteAfter = d }
}

func collectOptions(opts []SendOption) sendOptions {
	var o sendOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return o
}

func (o sendOptions) applyChat(base *BaseChat) {
	if o.replyTo != 0 {
		base.ReplyToMessageID = o.replyTo
	}
	if o.markup != nil {
		base.ReplyMarkup = o.markup
	}
	base.DisableNotification = base.DisableNotification || o.silent
	base.ProtectContent = base.ProtectContent || o.protect
}

func (b *Bot) sendWith(chattable Chattable, chatID int64, o sendOptions) (Message, error) {
	if o.err != nil {
		return Message{}, o.err
	}
	msg, err := b.Send(chattable)
	if err == nil && o.deleteAfter > 0 {
		b.DeleteLater(chatID, msg.MessageID, o.deleteAfter)
	}
	return msg, err
}

// SendTo 向指定聊天发送文本消息。
func (b *Bot) SendTo(chatID int64, text string, opts ...SendOption) (Message, error) {
	o := collectOptions(opts)
	config := NewMessage(chatID, text)
	o.applyChat(&config.BaseChat)
	config.ParseMode = o.parseMode
	return b.sendWith(config, chatID, o)
}

// SendPhotoTo 向指定聊天发送图片，file 可以是 FileBytes、FileID、FileURL、FilePath 等。
func (b *Bot) SendPhotoTo(chatID int64, file RequestFileData, opts ...SendOption) (Message, error) {
	o := collectOptions(opts)
	config := NewPhoto(chatID, file)
	o.applyChat(&config.BaseChat)
	config.Caption = o.caption
	config.ParseMode = o.parseMode
	return b.sendWith(config, chatID, o)
}

// SendDocumentTo 向指定聊天发送文件。
func (b *Bot) SendDocumentTo(chatID int64, file RequestFileData, opts ...SendOption) (Message, error) {
	o := collectOptions(opts)
	config := NewDocument(chatID, file)
	o.applyChat(&config.BaseChat)
	config.Caption = o.caption
	config.ParseMode = o.parseMode
	return b.sendWith(config, chatID, o)
}

// ---------------------------------------------------------------------------
// Context 上的发送方法

func (c *Context) requireChat() (int64, error) {
	chatID := c.ChatID()
	if chatID == 0 {
		return 0, errors.New("tgbotapi: update has no chat")
	}
	return chatID, nil
}

// replyOptions 在用户选项前插入"回复当前消息"。
func (c *Context) replyOptions(opts []SendOption) []SendOption {
	msg := c.Msg()
	if msg == nil {
		return opts
	}
	reply := func(o *sendOptions) {
		if !o.noReply && o.replyTo == 0 {
			o.replyTo = msg.MessageID
		}
	}
	// reply 放在最后执行，这样能看到用户是否设置了 WithoutReply/WithReplyTo。
	return append(append([]SendOption(nil), opts...), reply)
}

// Send 向当前聊天发送文本消息（不引用原消息）。
func (c *Context) Send(text string, opts ...SendOption) (Message, error) {
	chatID, err := c.requireChat()
	if err != nil {
		return Message{}, err
	}
	return c.Bot.SendTo(chatID, text, opts...)
}

// Reply 回复当前消息；回调查询时回复按钮所在的消息。
func (c *Context) Reply(text string, opts ...SendOption) (Message, error) {
	chatID, err := c.requireChat()
	if err != nil {
		return Message{}, err
	}
	return c.Bot.SendTo(chatID, text, c.replyOptions(opts)...)
}

// SendPhoto 向当前聊天发送图片。
func (c *Context) SendPhoto(file RequestFileData, opts ...SendOption) (Message, error) {
	chatID, err := c.requireChat()
	if err != nil {
		return Message{}, err
	}
	return c.Bot.SendPhotoTo(chatID, file, opts...)
}

// ReplyPhoto 以图片回复当前消息。
func (c *Context) ReplyPhoto(file RequestFileData, opts ...SendOption) (Message, error) {
	chatID, err := c.requireChat()
	if err != nil {
		return Message{}, err
	}
	return c.Bot.SendPhotoTo(chatID, file, c.replyOptions(opts)...)
}

// SendDocument 向当前聊天发送文件。
func (c *Context) SendDocument(file RequestFileData, opts ...SendOption) (Message, error) {
	chatID, err := c.requireChat()
	if err != nil {
		return Message{}, err
	}
	return c.Bot.SendDocumentTo(chatID, file, opts...)
}

// ReplyDocument 以文件回复当前消息。
func (c *Context) ReplyDocument(file RequestFileData, opts ...SendOption) (Message, error) {
	chatID, err := c.requireChat()
	if err != nil {
		return Message{}, err
	}
	return c.Bot.SendDocumentTo(chatID, file, c.replyOptions(opts)...)
}

// Answer 应答回调查询，text 为空时只消除按钮的加载状态。
func (c *Context) Answer(text string) error {
	return c.answer(text, false)
}

// Answered 返回本次回调查询是否已经通过 Answer 或 Alert 应答过。
func (c *Context) Answered() bool { return c.answered.Load() }

// Alert 以弹窗形式应答回调查询。
func (c *Context) Alert(text string) error {
	return c.answer(text, true)
}

func (c *Context) answer(text string, alert bool) error {
	if c.CallbackQuery == nil {
		return errors.New("tgbotapi: update is not a callback query")
	}
	c.answered.Store(true)
	config := NewCallback(c.CallbackQuery.ID, text)
	if alert {
		config = NewCallbackWithAlert(c.CallbackQuery.ID, text)
	}
	_, err := c.Bot.Request(config)
	return err
}

// editTarget 返回要编辑的消息：回调查询时为按钮所在消息（含内联消息），否则为当前消息。
func (c *Context) editTarget() (BaseEdit, error) {
	if cq := c.CallbackQuery; cq != nil && cq.InlineMessageID != "" {
		return BaseEdit{InlineMessageID: cq.InlineMessageID}, nil
	}
	msg := c.Msg()
	if msg == nil || msg.Chat == nil {
		return BaseEdit{}, errors.New("tgbotapi: no message to edit")
	}
	return BaseEdit{ChatID: msg.Chat.ID, MessageID: int(msg.MessageID)}, nil
}

func (o sendOptions) inlineMarkup() (*InlineKeyboardMarkup, error) {
	switch m := o.markup.(type) {
	case nil:
		return nil, nil
	case InlineKeyboardMarkup:
		return &m, nil
	case *InlineKeyboardMarkup:
		return m, nil
	default:
		return nil, fmt.Errorf("tgbotapi: editing only supports inline keyboards, got %T", o.markup)
	}
}

// Edit 修改按钮所在消息（或当前消息）的文本，可配合 WithKeyboard、WithMarkdownV2 等选项。
func (c *Context) Edit(text string, opts ...SendOption) error {
	o := collectOptions(opts)
	if o.err != nil {
		return o.err
	}
	base, err := c.editTarget()
	if err != nil {
		return err
	}
	if base.ReplyMarkup, err = o.inlineMarkup(); err != nil {
		return err
	}
	_, err = c.Bot.Request(EditMessageTextConfig{BaseEdit: base, Text: text, ParseMode: o.parseMode})
	return err
}

// EditKeyboard 只修改按钮所在消息（或当前消息）的内联键盘；keyboard 为 nil 时移除键盘。
func (c *Context) EditKeyboard(keyboard any) error {
	o := collectOptions([]SendOption{WithKeyboard(keyboard)})
	if keyboard == nil {
		o.markup = InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{}}
	}
	if o.err != nil {
		return o.err
	}
	base, err := c.editTarget()
	if err != nil {
		return err
	}
	if base.ReplyMarkup, err = o.inlineMarkup(); err != nil {
		return err
	}
	_, err = c.Bot.Request(EditMessageReplyMarkupConfig{BaseEdit: base})
	return err
}

// Delete 删除当前消息；回调查询时删除按钮所在的消息。
func (c *Context) Delete() error {
	msg := c.Msg()
	if msg == nil || msg.Chat == nil {
		return errors.New("tgbotapi: no message to delete")
	}
	_, err := c.Bot.Request(NewDeleteMessage(msg.Chat.ID, msg.MessageID))
	return err
}

// DeleteAfter 经过 d 后删除当前消息（回调查询时为按钮所在消息）。
func (c *Context) DeleteAfter(d time.Duration) error {
	msg := c.Msg()
	if msg == nil || msg.Chat == nil {
		return errors.New("tgbotapi: no message to delete")
	}
	c.Bot.DeleteLater(msg.Chat.ID, msg.MessageID, d)
	return nil
}
