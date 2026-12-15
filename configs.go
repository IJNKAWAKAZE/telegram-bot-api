package tgbotapi

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
)

// 电报常量
const (
	// APIEndpoint是所有API方法的端点，
	// 具有 Sprintf 的格式。
	APIEndpoint = "https://api.telegram.org/bot%s/%s"
	// FileEndpoint 是从 Telegram 下载文件的端点。
	FileEndpoint = "https://api.telegram.org/file/bot%s/%s"
)

// ChatActions 的常量值
const (
	ChatTyping          = "typing"
	ChatUploadPhoto     = "upload_photo"
	ChatRecordVideo     = "record_video"
	ChatUploadVideo     = "upload_video"
	ChatRecordVoice     = "record_voice"
	ChatUploadVoice     = "upload_voice"
	ChatUploadDocument  = "upload_document"
	ChatChooseSticker   = "choose_sticker"
	ChatFindLocation    = "find_location"
	ChatRecordVideoNote = "record_video_note"
	ChatUploadVideoNote = "upload_video_note"
)

// API错误
const (
	// 当令牌错误时会发生 ErrAPIForbidden
	ErrAPIForbidden = "forbidden"
)

// MessageConfig 中 ParseMode 的常量值
const (
	ModeMarkdown   = "Markdown"
	ModeMarkdownV2 = "MarkdownV2"
	ModeHTML       = "HTML"
)

// 更新类型的常量值
const (
	// UpdateTypeMessage 是任何类型的新传入消息 - 文本、照片、贴纸等。
	UpdateTypeMessage = "message"

	// UpdateTypeGuestMessage 是机器人通过访客模式代表用户发送的新消息。
	UpdateTypeGuestMessage = "guest_message"

	// UpdateTypeEditedMessage 是机器人已知且已编辑的消息的新版本
	UpdateTypeEditedMessage = "edited_message"

	// UpdateTypeChannelPost 是任何类型的新传入频道帖子 - 文本、照片、贴纸等。
	UpdateTypeChannelPost = "channel_post"

	// UpdateTypeEditedChannelPost 是机器人已知且已编辑的频道帖子的新版本
	UpdateTypeEditedChannelPost = "edited_channel_post"

	// UpdateTypeInlineQuery 是新传入的内联查询
	UpdateTypeInlineQuery = "inline_query"

	// UpdateTypeChosenInlineResult 是用户选择并发送给其聊天伙伴的内联查询的结果
	// 聊天伙伴。请参阅有关反馈收集的文档
	// 有关如何为您的机器人启用这些更新的详细信息。
	UpdateTypeChosenInlineResult = "chosen_inline_result"

	// UpdateTypeCallbackQuery 是新传入的回调查询
	UpdateTypeCallbackQuery = "callback_query"

	// UpdateTypeShippingQuery 是新的传入运输查询。仅适用于灵活价格的发票
	UpdateTypeShippingQuery = "shipping_query"

	// UpdateTypePreCheckoutQuery 是新传入的预结帐查询。包含有关结账的完整信息
	UpdateTypePreCheckoutQuery = "pre_checkout_query"

	// UpdateTypePoll 是新的投票状态。机器人仅接收有关已停止投票和机器人发送的投票的更新
	// 由机器人发送
	UpdateTypePoll = "poll"

	// UpdateTypePollAnswer 是指用户在非匿名投票中更改答案的情况。机器人收到新选票
	// 仅在机器人本身发送的民意调查中。
	UpdateTypePollAnswer = "poll_answer"

	// UpdateTypeMyChatMember 是指机器人的聊天成员状态在聊天中更新的时间。对于私人聊天，这
	// 仅当机器人被用户阻止或取消阻止时才会收到更新。
	UpdateTypeMyChatMember = "my_chat_member"

	// UpdateTypeChatMember 是指机器人必须是聊天中的管理员并且必须明确指定
	// 此更新在 allowed_updates 列表中以接收这些更新。
	UpdateTypeChatMember = "chat_member"

	// UpdateTypeWidgetQuery 是来自机器人发送或通过机器人发送的消息中小组件的新传入查询
	UpdateTypeWidgetQuery = "widget_query"

	// UpdateTypeSharedWidgetQuery 是来自带有共享小组件的转发消息的新传入查询
	UpdateTypeSharedWidgetQuery = "shared_widget_query"

	// UpdateTypeStoppedMessageGeneration 是用户要求机器人停止生成消息
	UpdateTypeStoppedMessageGeneration = "stopped_message_generation"
)

// 库错误
const (
	ErrBadURL = "bad or empty url"
)

// Chattable 是可以发送的任何配置类型。
type Chattable interface {
	params() (Params, error)
	method() string
}

// Fileable 是可以发送的包含文件的任何配置类型。
type Fileable interface {
	Chattable
	files() []RequestFile
}

// RequestFile 表示与字段名称关联的文件。
type RequestFile struct {
	// 文件字段名称。
	Name string
	// 要包含的文件数据。
	Data RequestFileData
}

// RequestFileData 表示要用于文件的数据。
type RequestFileData interface {
	// NeedsUpload 显示文件是否需要上传。
	NeedsUpload() bool

	// UploadData 获取要上传的文件的文件名和 `io.Reader` 。这个
	// 仅当需要上传文件时才必须调用。
	UploadData() (string, io.Reader, error)
	// SendData 获取文件不需要上传时发送的文件数据。这个
	// 仅当不需要上传文件时才必须调用。
	SendData() string
}

// FileBytes 包含有关要上传的一组字节的信息
// 作为文件。
type FileBytes struct {
	// Name 机器人的名字
	Name string
	// Bytes 字段说明待补充。
	Bytes []byte
}

func (fb FileBytes) NeedsUpload() bool {
	return true
}

func (fb FileBytes) UploadData() (string, io.Reader, error) {
	return fb.Name, bytes.NewReader(fb.Bytes), nil
}

func (fb FileBytes) SendData() string {
	panic("FileBytes must be uploaded")
}

// FileReader 包含有关要作为文件上传的阅读器的信息。
type FileReader struct {
	// Name 机器人的名字
	Name string
	// Reader 字段说明待补充。
	Reader io.Reader
}

func (fr FileReader) NeedsUpload() bool {
	return true
}

func (fr FileReader) UploadData() (string, io.Reader, error) {
	return fr.Name, fr.Reader, nil
}

func (fr FileReader) SendData() string {
	panic("FileReader must be uploaded")
}

// FilePath 是本地文件的路径。
type FilePath string

func (fp FilePath) NeedsUpload() bool {
	return true
}

func (fp FilePath) UploadData() (string, io.Reader, error) {
	fileHandle, err := os.Open(string(fp))
	if err != nil {
		return "", nil, err
	}

	name := fileHandle.Name()
	return name, fileHandle, err
}

func (fp FilePath) SendData() string {
	panic("FilePath must be uploaded")
}

// FileURL 是用作请求文件的 URL。
type FileURL string

func (fu FileURL) NeedsUpload() bool {
	return false
}

func (fu FileURL) UploadData() (string, io.Reader, error) {
	panic("FileURL cannot be uploaded")
}

func (fu FileURL) SendData() string {
	return string(fu)
}

// FileID 是已上传到 Telegram 的文件的 ID。
type FileID string

func (fi FileID) NeedsUpload() bool {
	return false
}

func (fi FileID) UploadData() (string, io.Reader, error) {
	panic("FileID cannot be uploaded")
}

func (fi FileID) SendData() string {
	return string(fi)
}

// fileAttach 是用于处理媒体组的内部文件类型。
type fileAttach string

func (fa fileAttach) NeedsUpload() bool {
	return false
}

func (fa fileAttach) UploadData() (string, io.Reader, error) {
	panic("fileAttach cannot be uploaded")
}

func (fa fileAttach) SendData() string {
	return string(fa)
}

// LogOutConfig 是注销云Bot API 服务器的请求。
//
// 请注意，您至少需要 10 分钟才能重新登录。
type LogOutConfig struct{}

func (LogOutConfig) method() string {
	return "logOut"
}

func (LogOutConfig) params() (Params, error) {
	return nil, nil
}

// CloseConfig 是关闭本地服务器上的机器人实例的请求。
//
// 请注意，您不得在启动后的前 10 分钟内关闭实例。
// 机器人已启动。
type CloseConfig struct{}

func (CloseConfig) method() string {
	return "close"
}

func (CloseConfig) params() (Params, error) {
	return nil, nil
}

// BaseChat 是所有聊天配置类型的基本类型。
type BaseChat struct {
	ChatID                   int64       // 目标聊天或频道的 ID；除作为回调查询的临时回复发送外必填。
	ChannelUsername          string      // 可选。目标频道用户名，与 ChatID 二选一。
	ProtectContent           bool        // 可选。为 true 时保护消息内容，防止被转发或保存。
	ReplyToMessageID         int64       // 可选。要回复的消息 ID。
	ReplyMarkup              interface{} // 可选。内联键盘、自定义回复键盘或回复按钮。
	DisableNotification      bool        // 可选。为 true 时静默发送消息。
	AllowSendingWithoutReply bool        // 可选。即使 ReplyToMessageID 对应的消息不存在也允许发送。

	// BusinessConnectionID 可选。将代表其发送消息的业务连接的唯一标识符
	BusinessConnectionID string
	// MessageThreadID 可选。论坛目标消息线程（主题）的唯一标识符；仅适用于论坛超级群和启用了论坛主题模式的机器人私人聊天
	MessageThreadID int64
	// DirectMessagesTopicID 可选。消息将发送到的私信主题的标识符；如果消息发送到频道私信聊天，则必填
	DirectMessagesTopicID int64
	// AllowPaidBroadcast 可选。传递 True 以允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用。相关星星将从机器人的余额中扣除
	AllowPaidBroadcast bool
	// MessageEffectID 可选。要添加到消息中的消息效果的唯一标识符；仅适用于私人聊天
	MessageEffectID string
	// SuggestedPostParameters 可选。包含要发送的建议帖子参数的 JSON 序列化对象；仅适用于私信聊天
	SuggestedPostParameters *SuggestedPostParameters
	// ReplyParameters 可选。要回复的消息的描述。设置后发送 reply_parameters，并忽略 ReplyToMessageID 与 AllowSendingWithoutReply
	ReplyParameters *ReplyParameters
}

// sendParam 表示 BaseChat 中只有部分方法支持的通用发送参数。
type sendParam uint8

const (
	sendParamBusinessConnectionID sendParam = 1 << iota
	sendParamMessageThreadID
	sendParamDirectMessagesTopicID
	sendParamAllowPaidBroadcast
	sendParamMessageEffectID
	sendParamSuggestedPostParameters
	sendParamReplyParameters

	sendParamsAll = sendParamBusinessConnectionID | sendParamMessageThreadID | sendParamDirectMessagesTopicID |
		sendParamAllowPaidBroadcast | sendParamMessageEffectID | sendParamSuggestedPostParameters | sendParamReplyParameters
)

// sendParamsByMethod 记录各方法按 Bot API 文档支持哪些通用发送参数；未列出的方法不发送这些参数。
var sendParamsByMethod = map[string]sendParam{
	"sendMessage":    sendParamsAll,
	"sendPhoto":      sendParamsAll,
	"sendAudio":      sendParamsAll,
	"sendDocument":   sendParamsAll,
	"sendSticker":    sendParamsAll,
	"sendVideo":      sendParamsAll,
	"sendAnimation":  sendParamsAll,
	"sendVideoNote":  sendParamsAll,
	"sendVoice":      sendParamsAll,
	"sendLocation":   sendParamsAll,
	"sendVenue":      sendParamsAll,
	"sendContact":    sendParamsAll,
	"sendDice":       sendParamsAll,
	"sendInvoice":    sendParamsAll &^ sendParamBusinessConnectionID,
	"forwardMessage": sendParamMessageThreadID | sendParamDirectMessagesTopicID | sendParamMessageEffectID | sendParamSuggestedPostParameters,
	"copyMessage":    sendParamsAll &^ sendParamBusinessConnectionID,
	"sendPoll": sendParamBusinessConnectionID | sendParamMessageThreadID | sendParamAllowPaidBroadcast |
		sendParamMessageEffectID | sendParamReplyParameters,
	"sendGame": sendParamBusinessConnectionID | sendParamMessageThreadID | sendParamAllowPaidBroadcast |
		sendParamMessageEffectID | sendParamReplyParameters,
	"sendChatAction": sendParamBusinessConnectionID | sendParamMessageThreadID,
}

// paramsFor 在 params 的基础上，按 method 支持的范围添加 BaseChat 中的通用发送参数。
// handled 列出外层配置自己声明并负责发送的参数，这些参数在此跳过。
func (chat *BaseChat) paramsFor(method string, handled sendParam) (Params, error) {
	params, err := chat.params()
	if err != nil {
		return params, err
	}

	supported := sendParamsByMethod[method] &^ handled
	if supported&sendParamBusinessConnectionID != 0 {
		params.AddNonEmpty("business_connection_id", chat.BusinessConnectionID)
	}
	if supported&sendParamMessageThreadID != 0 {
		params.AddNonZero64("message_thread_id", chat.MessageThreadID)
	}
	if supported&sendParamDirectMessagesTopicID != 0 {
		params.AddNonZero64("direct_messages_topic_id", chat.DirectMessagesTopicID)
	}
	if supported&sendParamAllowPaidBroadcast != 0 {
		params.AddBool("allow_paid_broadcast", chat.AllowPaidBroadcast)
	}
	if supported&sendParamMessageEffectID != 0 {
		params.AddNonEmpty("message_effect_id", chat.MessageEffectID)
	}
	if supported&sendParamSuggestedPostParameters != 0 {
		if err := params.AddInterface("suggested_post_parameters", chat.SuggestedPostParameters); err != nil {
			return params, err
		}
	}
	if supported&sendParamReplyParameters != 0 && chat.ReplyParameters != nil {
		if err := params.AddInterface("reply_parameters", chat.ReplyParameters); err != nil {
			return params, err
		}
	}
	params.dropLegacyReplyIfReplyParameters()

	return params, nil
}

func (chat *BaseChat) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", chat.ChatID, chat.ChannelUsername)
	params.AddNonZero64("reply_to_message_id", chat.ReplyToMessageID)
	params.AddBool("disable_notification", chat.DisableNotification)
	params.AddBool("allow_sending_without_reply", chat.AllowSendingWithoutReply)
	params.AddBool("protect_content", chat.ProtectContent)
	// 旧的回复参数统一转换为 reply_parameters；paramsFor 中显式设置的 ReplyParameters 会覆盖它。
	params.dropLegacyReplyIfReplyParameters()

	err := params.AddInterface("reply_markup", chat.ReplyMarkup)

	return params, err
}

// BaseFile 是所有文件配置类型的基本类型。
type BaseFile struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	// File 字段说明待补充。
	File RequestFileData
}

func (file BaseFile) params() (Params, error) {
	return file.BaseChat.params()
}

// BaseEdit 是所有聊天编辑的基本类型。
type BaseEdit struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
	// MessageID 可选。原始聊天中的唯一消息标识符。仅当原始聊天是超级群或频道时才可用
	MessageID int
	// InlineMessageID 可选。发起查询的通过机器人以内联模式发送的消息的标识符
	InlineMessageID string
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup
	// BusinessConnectionID 可选。将代表其编辑消息的业务连接的唯一标识符
	BusinessConnectionID string
}

func (edit BaseEdit) params() (Params, error) {
	params := make(Params)

	params.AddNonEmpty("business_connection_id", edit.BusinessConnectionID)

	if edit.InlineMessageID != "" {
		params["inline_message_id"] = edit.InlineMessageID
	} else {
		params.AddFirstValid("chat_id", edit.ChatID, edit.ChannelUsername)
		params.AddNonZero("message_id", edit.MessageID)
	}

	err := params.AddInterface("reply_markup", edit.ReplyMarkup)

	return params, err
}

// MessageConfig 包含有关 SendMessage 请求的信息。
type MessageConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	// Text 任务文本
	Text string
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string
	// Entities 可选。文本中出现的特殊实体
	Entities []MessageEntity
	// DisableWebPagePreview 可选。为 true 且未设置 LinkPreviewOptions 时，发送 link_preview_options {"is_disabled":true}
	DisableWebPagePreview bool
	// LinkPreviewOptions 可选。消息的链接预览生成选项；设置后优先于 DisableWebPagePreview
	LinkPreviewOptions *LinkPreviewOptions
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
}

func (config MessageConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)
	if err != nil {
		return params, err
	}

	params.AddNonEmpty("text", config.Text)
	params.AddNonEmpty("parse_mode", config.ParseMode)
	err = params.AddInterface("entities", config.Entities)
	if err == nil {
		err = params.AddInterface("link_preview_options", linkPreviewOptions(config.LinkPreviewOptions, config.DisableWebPagePreview))
	}
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	return params, err
}

func (config MessageConfig) method() string {
	return "sendMessage"
}

// ForwardConfig 包含有关 ForwardMessage 请求的信息。
type ForwardConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	FromChatID int64 // 必填
	// FromChannelUsername 字段说明待补充。
	FromChannelUsername string
	MessageID           int // 必填
	// MessageThreadID 论坛主题的唯一标识符
	MessageThreadID int64
	// DirectMessagesTopicID 消息将发送到的直接消息主题的标识符；如果消息发送到直接消息聊天，则需要
	DirectMessagesTopicID int64
	// VideoStartTimestamp 消息中复制的视频的新开始时间戳
	VideoStartTimestamp int64
	// MessageEffectID 要添加到消息中的消息效果的唯一标识符；仅在复制到私人聊天时可用
	MessageEffectID string
	// SuggestedPostParameters 一个 JSON 序列化对象，包含要发送的建议帖子的参数；仅适用于直接消息聊天。如果该消息是作为对另一个建议帖子的回复而发送的，则该建议帖子将被自动拒绝
	SuggestedPostParameters *SuggestedPostParameters
}

func (config ForwardConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), sendParamMessageThreadID|sendParamDirectMessagesTopicID|sendParamMessageEffectID|sendParamSuggestedPostParameters)
	if err != nil {
		return params, err
	}

	_ = params.AddFirstValid("from_chat_id", config.FromChatID, config.FromChannelUsername)
	params.AddNonZero64("message_thread_id", config.MessageThreadID)
	params.AddNonZero64("direct_messages_topic_id", config.DirectMessagesTopicID)
	params.AddNonZero64("video_start_timestamp", config.VideoStartTimestamp)
	params.AddNonEmpty("message_effect_id", config.MessageEffectID)
	params.AddNonZero("message_id", config.MessageID)
	err = params.AddInterface("suggested_post_parameters", config.SuggestedPostParameters)

	return params, err
}

func (config ForwardConfig) method() string {
	return "forwardMessage"
}

// CopyMessageConfig 包含有关 copyMessage 请求的信息。
type CopyMessageConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	// FromChatID 发送原始消息的聊天的唯一标识符（或目标机器人、超级群或频道的用户名，格式为 @username）
	FromChatID int64
	// FromChannelUsername 字段说明待补充。
	FromChannelUsername string
	// MessageID 可选。原始聊天中的唯一消息标识符。仅当原始聊天是超级群或频道时才可用
	MessageID int
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity
	// MessageThreadID 论坛主题的唯一标识符
	MessageThreadID int64
	// DirectMessagesTopicID 消息将发送到的直接消息主题的标识符；如果消息发送到直接消息聊天，则需要
	DirectMessagesTopicID int64
	// VideoStartTimestamp 消息中复制的视频的新开始时间戳
	VideoStartTimestamp int64
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool
	// AllowPaidBroadcast 通过 True 允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用。相关星星将从机器人的余额中扣除
	AllowPaidBroadcast bool
	// MessageEffectID 要添加到消息中的消息效果的唯一标识符；仅在复制到私人聊天时可用
	MessageEffectID string
	// SuggestedPostParameters 一个 JSON 序列化对象，包含要发送的建议帖子的参数；仅适用于直接消息聊天。如果该消息是作为对另一个建议帖子的回复而发送的，则该建议帖子将被自动拒绝
	SuggestedPostParameters *SuggestedPostParameters
	// ReplyParameters 要回复的消息的描述
	ReplyParameters *ReplyParameters
}

func (config CopyMessageConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), sendParamsAll)
	if err != nil {
		return params, err
	}

	params.AddFirstValid("from_chat_id", config.FromChatID, config.FromChannelUsername)
	params.AddNonZero64("message_thread_id", config.MessageThreadID)
	params.AddNonZero64("direct_messages_topic_id", config.DirectMessagesTopicID)
	params.AddNonZero("message_id", config.MessageID)
	params.AddNonZero64("video_start_timestamp", config.VideoStartTimestamp)
	params.AddNonEmpty("caption", config.Caption)
	params.AddNonEmpty("parse_mode", config.ParseMode)
	err = params.AddInterface("caption_entities", config.CaptionEntities)
	params.AddBool("show_caption_above_media", config.ShowCaptionAboveMedia)
	params.AddBool("allow_paid_broadcast", config.AllowPaidBroadcast)
	params.AddNonEmpty("message_effect_id", config.MessageEffectID)
	if err == nil {
		err = params.AddInterface("suggested_post_parameters", config.SuggestedPostParameters)
	}
	if err == nil {
		err = params.AddInterface("reply_parameters", config.ReplyParameters)
	}

	params.dropLegacyReplyIfReplyParameters()
	return params, err
}

func (config CopyMessageConfig) method() string {
	return "copyMessage"
}

// PhotoConfig 包含有关 SendPhoto 请求的信息。
type PhotoConfig struct {
	// BaseFile 嵌入基础配置。
	BaseFile
	// Thumb 字段说明待补充。
	Thumb RequestFileData
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool
	// HasSpoiler 可选。如果照片需要用剧透动画覆盖，则传递 True
	HasSpoiler bool
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
}

func (config PhotoConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)
	if err != nil {
		return params, err
	}

	params.AddNonEmpty("caption", config.Caption)
	params.AddNonEmpty("parse_mode", config.ParseMode)
	params.AddBool("show_caption_above_media", config.ShowCaptionAboveMedia)
	params.AddBool("has_spoiler", config.HasSpoiler)
	err = params.AddInterface("caption_entities", config.CaptionEntities)
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	return params, err
}

func (config PhotoConfig) method() string {
	return "sendPhoto"
}

func (config PhotoConfig) files() []RequestFile {
	files := []RequestFile{{
		Name: "photo",
		Data: config.File,
	}}

	if config.Thumb != nil {
		files = append(files, RequestFile{
			Name: "thumbnail",
			Data: config.Thumb,
		})
	}

	return files
}

// AudioConfig 包含有关 SendAudio 请求的信息。
type AudioConfig struct {
	// BaseFile 嵌入基础配置。
	BaseFile
	// Thumb 字段说明待补充。
	Thumb RequestFileData
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity
	// Duration 发送者定义的视频持续时间（以秒为单位）
	Duration int
	// Performer 可选。由发送者或音频标签定义的音频执行者
	Performer string
	// Title 可选。由发送者或音频标签定义的音频标题
	Title string
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
}

func (config AudioConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)
	if err != nil {
		return params, err
	}

	params.AddNonZero("duration", config.Duration)
	params.AddNonEmpty("performer", config.Performer)
	params.AddNonEmpty("title", config.Title)
	params.AddNonEmpty("caption", config.Caption)
	params.AddNonEmpty("parse_mode", config.ParseMode)
	err = params.AddInterface("caption_entities", config.CaptionEntities)
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	return params, err
}

func (config AudioConfig) method() string {
	return "sendAudio"
}

func (config AudioConfig) files() []RequestFile {
	files := []RequestFile{{
		Name: "audio",
		Data: config.File,
	}}

	if config.Thumb != nil {
		files = append(files, RequestFile{
			Name: "thumbnail",
			Data: config.Thumb,
		})
	}

	return files
}

// DocumentConfig 包含有关 SendDocument 请求的信息。
type DocumentConfig struct {
	// BaseFile 嵌入基础配置。
	BaseFile
	// Thumb 字段说明待补充。
	Thumb RequestFileData
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity
	// DisableContentTypeDetection 可选。对使用 multipart/form-data 上传的文件禁用自动服务器端内容类型检测。如果文档作为相册的一部分发送，则始终为 True
	DisableContentTypeDetection bool
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
}

func (config DocumentConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)

	params.AddNonEmpty("caption", config.Caption)
	params.AddNonEmpty("parse_mode", config.ParseMode)
	params.AddBool("disable_content_type_detection", config.DisableContentTypeDetection)
	if err == nil {
		err = params.AddInterface("caption_entities", config.CaptionEntities)
	}
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	return params, err
}

func (config DocumentConfig) method() string {
	return "sendDocument"
}

func (config DocumentConfig) files() []RequestFile {
	files := []RequestFile{{
		Name: "document",
		Data: config.File,
	}}

	if config.Thumb != nil {
		files = append(files, RequestFile{
			Name: "thumbnail",
			Data: config.Thumb,
		})
	}

	return files
}

// StickerConfig 包含有关 SendSticker 请求的信息。
type StickerConfig struct {
	// BaseFile 嵌入基础配置。
	BaseFile
	// Emoji 可选。与贴纸对应的表情符号；仅适用于刚上传的贴纸
	Emoji string
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
}

func (config StickerConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)
	params.AddNonEmpty("emoji", config.Emoji)
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	return params, err
}

func (config StickerConfig) method() string {
	return "sendSticker"
}

func (config StickerConfig) files() []RequestFile {
	return []RequestFile{{
		Name: "sticker",
		Data: config.File,
	}}
}

// VideoConfig 包含有关 SendVideo 请求的信息。
type VideoConfig struct {
	// BaseFile 嵌入基础配置。
	BaseFile
	// Thumb 字段说明待补充。
	Thumb RequestFileData
	// Cover 可选。消息中视频的封面。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），传递 Telegram 的 HTTP URL 以从互联网获取文件，或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息 »
	Cover RequestFileData
	// Duration 发送者定义的视频持续时间（以秒为单位）
	Duration int
	// Width 视频宽度由发送者定义
	Width int
	// Height 发送者定义的视频高度
	Height int
	// StartTimestamp 可选。消息中视频的开始时间戳
	StartTimestamp int
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// MessageThreadID 论坛主题的唯一标识符
	MessageThreadID int64
	// DirectMessagesTopicID 消息将发送到的直接消息主题的标识符；如果消息发送到直接消息聊天，则需要
	DirectMessagesTopicID int64
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
	// SupportsStreaming 可选。如果上传的视频适合流式传输，则传递 True
	SupportsStreaming bool
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool
	// HasSpoiler 可选。如果动画需要用剧透动画覆盖，则传递 True
	HasSpoiler bool
	// AllowPaidBroadcast 通过 True 允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用。相关星星将从机器人的余额中扣除
	AllowPaidBroadcast bool
	// MessageEffectID 要添加到消息中的消息效果的唯一标识符；仅在复制到私人聊天时可用
	MessageEffectID string
	// SuggestedPostParameters 一个 JSON 序列化对象，包含要发送的建议帖子的参数；仅适用于直接消息聊天。如果该消息是作为对另一个建议帖子的回复而发送的，则该建议帖子将被自动拒绝
	SuggestedPostParameters *SuggestedPostParameters
	// ReplyParameters 要回复的消息的描述
	ReplyParameters *ReplyParameters
}

func (config VideoConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), sendParamsAll)
	if err != nil {
		return params, err
	}

	params.AddNonEmpty("business_connection_id", config.BusinessConnectionID)
	params.AddNonZero64("message_thread_id", config.MessageThreadID)
	params.AddNonZero64("direct_messages_topic_id", config.DirectMessagesTopicID)
	params.AddNonZero("duration", config.Duration)
	params.AddNonZero("width", config.Width)
	params.AddNonZero("height", config.Height)
	params.AddNonZero("start_timestamp", config.StartTimestamp)
	params.AddNonEmpty("caption", config.Caption)
	params.AddNonEmpty("parse_mode", config.ParseMode)
	params.AddBool("supports_streaming", config.SupportsStreaming)
	err = params.AddInterface("caption_entities", config.CaptionEntities)
	params.AddBool("show_caption_above_media", config.ShowCaptionAboveMedia)
	params.AddBool("has_spoiler", config.HasSpoiler)
	params.AddBool("allow_paid_broadcast", config.AllowPaidBroadcast)
	params.AddNonEmpty("message_effect_id", config.MessageEffectID)
	if err == nil {
		err = params.AddInterface("suggested_post_parameters", config.SuggestedPostParameters)
	}
	if err == nil {
		err = params.AddInterface("reply_parameters", config.ReplyParameters)
	}
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	params.dropLegacyReplyIfReplyParameters()
	return params, err
}

func (config VideoConfig) method() string {
	return "sendVideo"
}

func (config VideoConfig) files() []RequestFile {
	files := []RequestFile{{
		Name: "video",
		Data: config.File,
	}}

	if config.Thumb != nil {
		files = append(files, RequestFile{
			Name: "thumbnail",
			Data: config.Thumb,
		})
	}

	if config.Cover != nil {
		files = append(files, RequestFile{
			Name: "cover",
			Data: config.Cover,
		})
	}

	return files
}

// AnimationConfig 包含有关 SendAnimation 请求的信息。
type AnimationConfig struct {
	// BaseFile 嵌入基础配置。
	BaseFile
	// Duration 发送者定义的视频持续时间（以秒为单位）
	Duration int
	// Width 视频宽度由发送者定义
	Width int
	// Height 发送者定义的视频高度
	Height int
	// Thumb 字段说明待补充。
	Thumb RequestFileData
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// MessageThreadID 论坛主题的唯一标识符
	MessageThreadID int64
	// DirectMessagesTopicID 消息将发送到的直接消息主题的标识符；如果消息发送到直接消息聊天，则需要
	DirectMessagesTopicID int64
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool
	// HasSpoiler 可选。如果动画需要用剧透动画覆盖，则传递 True
	HasSpoiler bool
	// AllowPaidBroadcast 通过 True 允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用。相关星星将从机器人的余额中扣除
	AllowPaidBroadcast bool
	// MessageEffectID 要添加到消息中的消息效果的唯一标识符；仅在复制到私人聊天时可用
	MessageEffectID string
	// SuggestedPostParameters 一个 JSON 序列化对象，包含要发送的建议帖子的参数；仅适用于直接消息聊天。如果该消息是作为对另一个建议帖子的回复而发送的，则该建议帖子将被自动拒绝
	SuggestedPostParameters *SuggestedPostParameters
	// ReplyParameters 要回复的消息的描述
	ReplyParameters *ReplyParameters
}

func (config AnimationConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), sendParamsAll)
	if err != nil {
		return params, err
	}

	params.AddNonEmpty("business_connection_id", config.BusinessConnectionID)
	params.AddNonZero64("message_thread_id", config.MessageThreadID)
	params.AddNonZero64("direct_messages_topic_id", config.DirectMessagesTopicID)
	params.AddNonZero("duration", config.Duration)
	params.AddNonZero("width", config.Width)
	params.AddNonZero("height", config.Height)
	params.AddNonEmpty("caption", config.Caption)
	params.AddNonEmpty("parse_mode", config.ParseMode)
	err = params.AddInterface("caption_entities", config.CaptionEntities)
	params.AddBool("show_caption_above_media", config.ShowCaptionAboveMedia)
	params.AddBool("has_spoiler", config.HasSpoiler)
	params.AddBool("allow_paid_broadcast", config.AllowPaidBroadcast)
	params.AddNonEmpty("message_effect_id", config.MessageEffectID)
	if err == nil {
		err = params.AddInterface("suggested_post_parameters", config.SuggestedPostParameters)
	}
	if err == nil {
		err = params.AddInterface("reply_parameters", config.ReplyParameters)
	}
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	params.dropLegacyReplyIfReplyParameters()
	return params, err
}

func (config AnimationConfig) method() string {
	return "sendAnimation"
}

func (config AnimationConfig) files() []RequestFile {
	files := []RequestFile{{
		Name: "animation",
		Data: config.File,
	}}

	if config.Thumb != nil {
		files = append(files, RequestFile{
			Name: "thumbnail",
			Data: config.Thumb,
		})
	}

	return files
}

// VideoNoteConfig 包含有关 SendVideoNote 请求的信息。
type VideoNoteConfig struct {
	// BaseFile 嵌入基础配置。
	BaseFile
	// Thumb 字段说明待补充。
	Thumb RequestFileData
	// Duration 发送者定义的视频持续时间（以秒为单位）
	Duration int
	// Length UTF-16 代码单元中实体的长度
	Length int
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
}

func (config VideoNoteConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)

	params.AddNonZero("duration", config.Duration)
	params.AddNonZero("length", config.Length)
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	return params, err
}

func (config VideoNoteConfig) method() string {
	return "sendVideoNote"
}

func (config VideoNoteConfig) files() []RequestFile {
	files := []RequestFile{{
		Name: "video_note",
		Data: config.File,
	}}

	if config.Thumb != nil {
		files = append(files, RequestFile{
			Name: "thumbnail",
			Data: config.Thumb,
		})
	}

	return files
}

// VoiceConfig 包含有关 SendVoice 请求的信息。
type VoiceConfig struct {
	// BaseFile 嵌入基础配置。
	BaseFile
	// Thumb 字段说明待补充。
	Thumb RequestFileData
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity
	// Duration 发送者定义的视频持续时间（以秒为单位）
	Duration int
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
}

func (config VoiceConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)
	if err != nil {
		return params, err
	}

	params.AddNonZero("duration", config.Duration)
	params.AddNonEmpty("caption", config.Caption)
	params.AddNonEmpty("parse_mode", config.ParseMode)
	err = params.AddInterface("caption_entities", config.CaptionEntities)
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	return params, err
}

func (config VoiceConfig) method() string {
	return "sendVoice"
}

func (config VoiceConfig) files() []RequestFile {
	files := []RequestFile{{
		Name: "voice",
		Data: config.File,
	}}

	if config.Thumb != nil {
		files = append(files, RequestFile{
			Name: "thumbnail",
			Data: config.Thumb,
		})
	}

	return files
}

// LocationConfig 包含有关 SendLocation 请求的信息。
type LocationConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	Latitude             float64 // 必填
	Longitude            float64 // 必填
	HorizontalAccuracy   float64 // 可选
	LivePeriod           int     // 可选
	Heading              int     // 可选
	ProximityAlertRadius int     // 可选
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
}

func (config LocationConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)

	params.AddNonZeroFloat("latitude", config.Latitude)
	params.AddNonZeroFloat("longitude", config.Longitude)
	params.AddNonZeroFloat("horizontal_accuracy", config.HorizontalAccuracy)
	params.AddNonZero("live_period", config.LivePeriod)
	params.AddNonZero("heading", config.Heading)
	params.AddNonZero("proximity_alert_radius", config.ProximityAlertRadius)
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	return params, err
}

func (config LocationConfig) method() string {
	return "sendLocation"
}

// EditMessageLiveLocationConfig 允许您更新实时位置。
type EditMessageLiveLocationConfig struct {
	// BaseEdit 嵌入基础配置。
	BaseEdit
	Latitude             float64 // 必填
	Longitude            float64 // 必填
	HorizontalAccuracy   float64 // 可选
	Heading              int     // 可选
	ProximityAlertRadius int     // 可选
	// LivePeriod 可选。位置可以更新的新时长（秒），从消息发送日期起算。如果指定 0x7FFFFFFF，则可以永久更新。否则新值不得超过当前 live_period 加一天，且不得小于当前 live_period
	LivePeriod int
}

func (config EditMessageLiveLocationConfig) params() (Params, error) {
	params, err := config.BaseEdit.params()

	params.AddNonZeroFloat("latitude", config.Latitude)
	params.AddNonZeroFloat("longitude", config.Longitude)
	params.AddNonZeroFloat("horizontal_accuracy", config.HorizontalAccuracy)
	params.AddNonZero("heading", config.Heading)
	params.AddNonZero("proximity_alert_radius", config.ProximityAlertRadius)
	params.AddNonZero("live_period", config.LivePeriod)

	return params, err
}

func (config EditMessageLiveLocationConfig) method() string {
	return "editMessageLiveLocation"
}

// StopMessageLiveLocationConfig 停止更新实时位置。
type StopMessageLiveLocationConfig struct {
	// BaseEdit 嵌入基础配置。
	BaseEdit
}

func (config StopMessageLiveLocationConfig) params() (Params, error) {
	return config.BaseEdit.params()
}

func (config StopMessageLiveLocationConfig) method() string {
	return "stopMessageLiveLocation"
}

// VenueConfig 包含有关 SendVenue 请求的信息。
type VenueConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	Latitude  float64 // 必填
	Longitude float64 // 必填
	Title     string  // 必填
	Address   string  // 必填
	// FoursquareID 可选。场地的 Foursquare 标识符（如果已知）
	FoursquareID string
	// FoursquareType 可选。场地的 Foursquare 类型（如果已知）。 （例如，“arts_entertainment/default”、“arts_entertainment/aquarium”或“food/icecream”。）
	FoursquareType string
	// GooglePlaceID 可选。地点的 Google 地方信息标识符
	GooglePlaceID string
	// GooglePlaceType 可选。 Google 地方信息的场地类型。 （请参阅支持的类型。）
	GooglePlaceType string
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
}

func (config VenueConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)

	params.AddNonZeroFloat("latitude", config.Latitude)
	params.AddNonZeroFloat("longitude", config.Longitude)
	params["title"] = config.Title
	params["address"] = config.Address
	params.AddNonEmpty("foursquare_id", config.FoursquareID)
	params.AddNonEmpty("foursquare_type", config.FoursquareType)
	params.AddNonEmpty("google_place_id", config.GooglePlaceID)
	params.AddNonEmpty("google_place_type", config.GooglePlaceType)
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	return params, err
}

func (config VenueConfig) method() string {
	return "sendVenue"
}

// ContactConfig 允许您发送联系人。
type ContactConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	// PhoneNumber 联系人电话号码
	PhoneNumber string
	// FirstName 可选。私人聊天中对方的名字
	FirstName string
	// LastName 可选。私人聊天中对方的姓氏
	LastName string
	// VCard 字段说明待补充。
	VCard string
	// EphemeralMessageParameters 可选。包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
}

func (config ContactConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)

	params["phone_number"] = config.PhoneNumber
	params["first_name"] = config.FirstName

	params.AddNonEmpty("last_name", config.LastName)
	params.AddNonEmpty("vcard", config.VCard)
	if err == nil {
		err = params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters)
	}

	return params, err
}

func (config ContactConfig) method() string {
	return "sendContact"
}

// SendPollConfig 允许您发送民意调查。
type SendPollConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID *string
	// MessageThreadID 论坛主题的唯一标识符
	MessageThreadID *int64
	// Question 投票问题，1-300 个字符
	Question string
	// QuestionParseMode 解析问题中实体的模式。有关更多详细信息，请参阅格式选项。目前，仅允许自定义表情符号实体
	QuestionParseMode *string
	// QuestionEntities 可选。问题中出现的特殊实体。目前，民意调查问题中仅允许自定义表情符号实体
	QuestionEntities *[]MessageEntity
	// Options 投票选项列表
	Options []string
	// InputPollOptions 字段说明待补充。
	InputPollOptions []InputPollOption
	// IsAnonymous 当用户在聊天中的存在被隐藏
	IsAnonymous bool
	// Type 背景填充的类型，始终为“freeform_gradient”
	Type string
	// AllowsMultipleAnswers 是的，如果民意调查允许多个答案
	AllowsMultipleAnswers bool
	// AllowsRevoting 是的，如果民意调查允许更改所选的答案选项
	AllowsRevoting *bool
	// ShuffleOptions 如果投票选项必须以随机顺序显示，则传递 True
	ShuffleOptions *bool
	// AllowAddingOptions 如果答案选项可以在创建后添加到投票中，则通过 True；不支持匿名投票和测验
	AllowAddingOptions *bool
	// HideResultsUntilCloses 如果投票结果必须仅在投票结束后显示，则通过 True
	HideResultsUntilCloses *bool
	// MembersOnly 如果投票仅限于最初发送投票的聊天室成员超过 24 小时的用户，则为 true
	MembersOnly *bool
	// CountryCodes 可选。两个字母的 ISO 3166-1 alpha-2 国家/地区代码列表，指示符合赠品资格的用户必须来自的国家/地区。如果为空，则所有用户都可以参与赠品。拥有在 Fragment 上购买的电话号码的用户可以随时参与赠品活动
	CountryCodes *[]string
	// CorrectOptionID 字段说明待补充。
	CorrectOptionID int64
	// CorrectOptionIDs 字段说明待补充。
	CorrectOptionIDs *[]int64
	// Explanation 可选。当用户选择错误答案或在测验式民意调查中点击灯图标时显示的文本，0-200 个字符
	Explanation string
	// ExplanationParseMode 解释中解析实体的模式。有关更多详细信息，请参阅格式选项
	ExplanationParseMode string
	// ExplanationEntities 可选。解释中出现的特殊实体，例如用户名、URL、机器人命令等
	ExplanationEntities []MessageEntity
	// ExplanationMedia 可选。测验解释中添加了媒体
	ExplanationMedia *InputPollMedia
	// OpenPeriod 可选。创建后投票将处于活动状态的时间（以秒为单位）
	OpenPeriod int
	// CloseDate 可选。轮询将自动关闭的时间点（Unix时间戳）
	CloseDate int
	// IsClosed 是的，如果投票已结束
	IsClosed bool
	// Description 命令的描述； 1-256 个字符
	Description *string
	// DescriptionParseMode 解析轮询描述中的实体的模式。有关更多详细信息，请参阅格式选项
	DescriptionParseMode *string
	// DescriptionEntities 可选。描述中出现的特殊实体，例如用户名、URL、机器人命令等
	DescriptionEntities *[]MessageEntity
	// Media 要发送的文件。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），传递 Telegram 的 HTTP URL 以从互联网获取文件，或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息 »
	Media *InputPollMedia
	// AllowPaidBroadcast 通过 True 允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用。相关星星将从机器人的余额中扣除
	AllowPaidBroadcast *bool
	// MessageEffectID 要添加到消息中的消息效果的唯一标识符；仅在复制到私人聊天时可用
	MessageEffectID *string
	// ReplyParameters 要回复的消息的描述
	ReplyParameters *ReplyParameters
}

func (config SendPollConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), sendParamBusinessConnectionID|sendParamMessageThreadID|sendParamAllowPaidBroadcast|sendParamMessageEffectID|sendParamReplyParameters)
	if err != nil {
		return params, err
	}

	if config.BusinessConnectionID != nil {
		params["business_connection_id"] = *config.BusinessConnectionID
	}
	if config.MessageThreadID != nil {
		params["message_thread_id"] = strconv.FormatInt(*config.MessageThreadID, 10)
	}
	params["question"] = config.Question
	if config.QuestionParseMode != nil {
		params["question_parse_mode"] = *config.QuestionParseMode
	}
	if config.QuestionEntities != nil {
		if err = params.AddInterface("question_entities", *config.QuestionEntities); err != nil {
			return params, err
		}
	}
	if config.InputPollOptions != nil {
		if err = params.AddInterface("options", config.InputPollOptions); err != nil {
			return params, err
		}
	} else {
		options := make([]InputPollOption, len(config.Options))
		for index, option := range config.Options {
			options[index] = InputPollOption{Text: option}
		}
		if err = params.AddInterface("options", options); err != nil {
			return params, err
		}
	}
	params["is_anonymous"] = strconv.FormatBool(config.IsAnonymous)
	params.AddNonEmpty("type", config.Type)
	params["allows_multiple_answers"] = strconv.FormatBool(config.AllowsMultipleAnswers)
	if config.AllowsRevoting != nil {
		params["allows_revoting"] = strconv.FormatBool(*config.AllowsRevoting)
	}
	if config.ShuffleOptions != nil {
		params["shuffle_options"] = strconv.FormatBool(*config.ShuffleOptions)
	}
	if config.AllowAddingOptions != nil {
		params["allow_adding_options"] = strconv.FormatBool(*config.AllowAddingOptions)
	}
	if config.HideResultsUntilCloses != nil {
		params["hide_results_until_closes"] = strconv.FormatBool(*config.HideResultsUntilCloses)
	}
	if config.MembersOnly != nil {
		params["members_only"] = strconv.FormatBool(*config.MembersOnly)
	}
	if config.CountryCodes != nil {
		if err = params.AddInterface("country_codes", *config.CountryCodes); err != nil {
			return params, err
		}
	}
	if config.CorrectOptionIDs != nil && len(*config.CorrectOptionIDs) > 0 {
		if err = params.AddInterface("correct_option_ids", *config.CorrectOptionIDs); err != nil {
			return params, err
		}
	} else if config.CorrectOptionID != 0 {
		params["correct_option_id"] = strconv.FormatInt(config.CorrectOptionID, 10)
	}
	params.AddBool("is_closed", config.IsClosed)
	params.AddNonEmpty("explanation", config.Explanation)
	params.AddNonEmpty("explanation_parse_mode", config.ExplanationParseMode)
	if err = params.AddInterface("explanation_entities", config.ExplanationEntities); err != nil {
		return params, err
	}
	if err = params.AddInterface("explanation_media", config.ExplanationMedia); err != nil {
		return params, err
	}
	params.AddNonZero("open_period", config.OpenPeriod)
	params.AddNonZero("close_date", config.CloseDate)
	if config.Description != nil {
		params["description"] = *config.Description
	}
	if config.DescriptionParseMode != nil {
		params["description_parse_mode"] = *config.DescriptionParseMode
	}
	if config.DescriptionEntities != nil {
		if err = params.AddInterface("description_entities", *config.DescriptionEntities); err != nil {
			return params, err
		}
	}
	if config.Media != nil {
		if prepared := prepareInputMediaParam(config.Media.Value, 0); prepared != nil {
			if err = params.AddInterface("media", prepared); err != nil {
				return params, err
			}
		}
	}
	if config.AllowPaidBroadcast != nil {
		params["allow_paid_broadcast"] = strconv.FormatBool(*config.AllowPaidBroadcast)
	}
	if config.MessageEffectID != nil {
		params["message_effect_id"] = *config.MessageEffectID
	}
	if err = params.AddInterface("reply_parameters", config.ReplyParameters); err != nil {
		return params, err
	}

	params.dropLegacyReplyIfReplyParameters()
	return params, err
}

func (SendPollConfig) method() string {
	return "sendPoll"
}

func (config SendPollConfig) files() []RequestFile {
	if config.Media == nil {
		return nil
	}
	return prepareInputMediaFile(config.Media.Value, 0)
}

// GameConfig 允许您发送游戏。
type GameConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	// GameShortName 可选。返回的游戏简称，作为游戏的唯一标识符
	GameShortName string
}

func (config GameConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)

	params["game_short_name"] = config.GameShortName

	return params, err
}

func (config GameConfig) method() string {
	return "sendGame"
}

// SetGameScoreConfig 允许您在聊天中更新游戏得分。
type SetGameScoreConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
	// Score 分数
	Score int
	// Force 如果允许高分减少，则通过 True。这在修复错误或禁止作弊者时非常有用
	Force bool
	// DisableEditMessage 如果不应自动编辑游戏消息以包含当前记分板，则传递 True
	DisableEditMessage bool
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
	// MessageID 可选。原始聊天中的唯一消息标识符。仅当原始聊天是超级群或频道时才可用
	MessageID int
	// InlineMessageID 可选。发起查询的通过机器人以内联模式发送的消息的标识符
	InlineMessageID string
}

func (config SetGameScoreConfig) params() (Params, error) {
	params := make(Params)

	params.AddNonZero64("user_id", config.UserID)
	params.AddNonZero("score", config.Score)
	params.AddBool("force", config.Force)
	params.AddBool("disable_edit_message", config.DisableEditMessage)

	if config.InlineMessageID != "" {
		params["inline_message_id"] = config.InlineMessageID
	} else {
		params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)
		params.AddNonZero("message_id", config.MessageID)
	}

	return params, nil
}

func (config SetGameScoreConfig) method() string {
	return "setGameScore"
}

// GetGameHighScoresConfig 允许您获取游戏的高分。
type GetGameHighScoresConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
	// MessageID 可选。原始聊天中的唯一消息标识符。仅当原始聊天是超级群或频道时才可用
	MessageID int
	// InlineMessageID 可选。发起查询的通过机器人以内联模式发送的消息的标识符
	InlineMessageID string
}

func (config GetGameHighScoresConfig) params() (Params, error) {
	params := make(Params)

	params.AddNonZero64("user_id", config.UserID)

	if config.InlineMessageID != "" {
		params["inline_message_id"] = config.InlineMessageID
	} else {
		params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)
		params.AddNonZero("message_id", config.MessageID)
	}

	return params, nil
}

func (config GetGameHighScoresConfig) method() string {
	return "getGameHighScores"
}

// ChatActionConfig 包含有关 SendChatAction 请求的信息。
type ChatActionConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	Action string // 必填
}

func (config ChatActionConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)

	params["action"] = config.Action

	return params, err
}

func (config ChatActionConfig) method() string {
	return "sendChatAction"
}

// EditMessageTextConfig 允许您修改消息中的文本。
type EditMessageTextConfig struct {
	// BaseEdit 嵌入基础配置。
	BaseEdit
	// Text 任务文本
	Text string
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string
	// Entities 可选。文本中出现的特殊实体
	Entities []MessageEntity
	// DisableWebPagePreview 可选。为 true 且未设置 LinkPreviewOptions 时，发送 link_preview_options {"is_disabled":true}
	DisableWebPagePreview bool
	// LinkPreviewOptions 可选。消息的链接预览生成选项；设置后优先于 DisableWebPagePreview
	LinkPreviewOptions *LinkPreviewOptions
	// RichMessage 可选。消息的新富内容；设置后 Text 可以为空
	RichMessage *InputRichMessage
}

func (config EditMessageTextConfig) params() (Params, error) {
	params, err := config.BaseEdit.params()
	if err != nil {
		return params, err
	}

	if config.Text != "" || config.RichMessage == nil {
		params["text"] = config.Text
	}
	params.AddNonEmpty("parse_mode", config.ParseMode)
	err = params.AddInterface("entities", config.Entities)
	if err == nil {
		err = params.AddInterface("link_preview_options", linkPreviewOptions(config.LinkPreviewOptions, config.DisableWebPagePreview))
	}
	if err == nil {
		err = params.AddInterface("rich_message", config.RichMessage)
	}

	return params, err
}

// linkPreviewOptions 返回要发送的 link_preview_options：优先使用 options，
// 否则在 disable 为 true 时兼容旧的 disable_web_page_preview 语义。
func linkPreviewOptions(options *LinkPreviewOptions, disable bool) *LinkPreviewOptions {
	if options != nil || !disable {
		return options
	}
	disabled := true
	return &LinkPreviewOptions{IsDisabled: &disabled}
}

func (config EditMessageTextConfig) method() string {
	return "editMessageText"
}

// EditMessageCaptionConfig 允许您修改消息的标题。
type EditMessageCaptionConfig struct {
	// BaseEdit 嵌入基础配置。
	BaseEdit
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True。仅支持动画、照片和视频消息
	ShowCaptionAboveMedia bool
}

func (config EditMessageCaptionConfig) params() (Params, error) {
	params, err := config.BaseEdit.params()
	if err != nil {
		return params, err
	}

	params["caption"] = config.Caption
	params.AddNonEmpty("parse_mode", config.ParseMode)
	params.AddBool("show_caption_above_media", config.ShowCaptionAboveMedia)
	err = params.AddInterface("caption_entities", config.CaptionEntities)

	return params, err
}

func (config EditMessageCaptionConfig) method() string {
	return "editMessageCaption"
}

// EditMessageMediaConfig 允许您发出 editMessageMedia 请求。
type EditMessageMediaConfig struct {
	// BaseEdit 嵌入基础配置。
	BaseEdit

	// Media 要发送的文件。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），传递 Telegram 的 HTTP URL 以从互联网获取文件，或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息 »
	Media interface{}
}

func (EditMessageMediaConfig) method() string {
	return "editMessageMedia"
}

func (config EditMessageMediaConfig) params() (Params, error) {
	params, err := config.BaseEdit.params()
	if err != nil {
		return params, err
	}

	err = params.AddInterface("media", prepareInputMediaParam(config.Media, 0))

	return params, err
}

func (config EditMessageMediaConfig) files() []RequestFile {
	return prepareInputMediaFile(config.Media, 0)
}

// EditMessageReplyMarkupConfig 允许您修改回复标记
// 的一条消息。
type EditMessageReplyMarkupConfig struct {
	// BaseEdit 嵌入基础配置。
	BaseEdit
}

func (config EditMessageReplyMarkupConfig) params() (Params, error) {
	return config.BaseEdit.params()
}

func (config EditMessageReplyMarkupConfig) method() string {
	return "editMessageReplyMarkup"
}

// StopPollConfig 允许您停止机器人发送的投票。
type StopPollConfig struct {
	// BaseEdit 嵌入基础配置。
	BaseEdit
}

func (config StopPollConfig) params() (Params, error) {
	return config.BaseEdit.params()
}

func (StopPollConfig) method() string {
	return "stopPoll"
}

// UserProfilePhotosConfig 包含有关
// GetUserProfilePhotos 请求。
type UserProfilePhotosConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
	// Offset 返回结果的偏移量，可以由机器人控制
	Offset int
	// Limit 退回礼品的最大数量； 1-100。默认为 100
	Limit int
}

func (UserProfilePhotosConfig) method() string {
	return "getUserProfilePhotos"
}

func (config UserProfilePhotosConfig) params() (Params, error) {
	params := make(Params)

	params.AddNonZero64("user_id", config.UserID)
	params.AddNonZero("offset", config.Offset)
	params.AddNonZero("limit", config.Limit)

	return params, nil
}

// FileConfig 包含有关 Telegram 上托管的文件的信息。
type FileConfig struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string
}

func (FileConfig) method() string {
	return "getFile"
}

func (config FileConfig) params() (Params, error) {
	params := make(Params)

	params["file_id"] = config.FileID

	return params, nil
}

// UpdateConfig 包含有关 GetUpdates 请求的信息。
type UpdateConfig struct {
	// Offset 返回结果的偏移量，可以由机器人控制
	Offset int64
	// Limit 退回礼品的最大数量； 1-100。默认为 100
	Limit int
	// Timeout 长轮询超时（以秒为单位）。默认为 0，即通常的短轮询。应为正值，短轮询应仅用于测试目的
	Timeout int
	// AllowedUpdates 可选。机器人订阅的更新类型列表。默认为除 chat_member、message_reaction 和 message_reaction_count 之外的所有更新类型
	AllowedUpdates []string
}

func (UpdateConfig) method() string {
	return "getUpdates"
}

func (config UpdateConfig) params() (Params, error) {
	params := make(Params)

	params.AddNonZero64("offset", config.Offset)
	params.AddNonZero("limit", config.Limit)
	params.AddNonZero("timeout", config.Timeout)
	params.AddInterface("allowed_updates", config.AllowedUpdates)

	return params, nil
}

// WebhookConfig 包含有关 SetWebhook 请求的信息。
type WebhookConfig struct {
	// URL 可选。按下按钮时要打开的 HTTP 或 tg:// URL。如果隐私设置允许，链接 tg://user?id=<user_id> 可用于通过标识符提及用户，而无需使用用户名
	URL *url.URL
	// Certificate 上传您的公钥证书，以便检查正在使用的根证书。有关详细信息，请参阅我们的自签名指南
	Certificate RequestFileData
	// IPAddress 可选。当前使用的 webhook IP 地址
	IPAddress string
	// MaxConnections 可选。用于更新传送的 Webhook 允许的最大并发 HTTPS 连接数
	MaxConnections int
	// AllowedUpdates 可选。机器人订阅的更新类型列表。默认为除 chat_member、message_reaction 和 message_reaction_count 之外的所有更新类型
	AllowedUpdates []string
	// DropPendingUpdates 传递 True 以删除所有挂起的更新
	DropPendingUpdates bool
	// SecretToken 在每个 Webhook 请求中的标头“X-Telegram-Bot-Api-Secret-Token”中发送的秘密令牌，1-256 个字符。仅允许使用字符 A-Z、a-z、0-9、_ 和 -。该标头可用于确保请求来自您设置的 Webhook
	SecretToken string
}

func (config WebhookConfig) method() string {
	return "setWebhook"
}

func (config WebhookConfig) params() (Params, error) {
	params := make(Params)

	if config.URL != nil {
		params["url"] = config.URL.String()
	}

	params.AddNonEmpty("ip_address", config.IPAddress)
	params.AddNonZero("max_connections", config.MaxConnections)
	err := params.AddInterface("allowed_updates", config.AllowedUpdates)
	params.AddBool("drop_pending_updates", config.DropPendingUpdates)
	params.AddNonEmpty("secret_token", config.SecretToken)

	return params, err
}

func (config WebhookConfig) files() []RequestFile {
	if config.Certificate != nil {
		return []RequestFile{{
			Name: "certificate",
			Data: config.Certificate,
		}}
	}

	return nil
}

// DeleteWebhookConfig 是删除 Webhook 的帮助程序。
type DeleteWebhookConfig struct {
	// DropPendingUpdates 传递 True 以删除所有挂起的更新
	DropPendingUpdates bool
}

func (config DeleteWebhookConfig) method() string {
	return "deleteWebhook"
}

func (config DeleteWebhookConfig) params() (Params, error) {
	params := make(Params)

	params.AddBool("drop_pending_updates", config.DropPendingUpdates)

	return params, nil
}

// InlineConfig 包含有关进行 InlineQuery 响应的信息。
type InlineConfig struct {
	// InlineQueryID 已回答查询的唯一标识符
	InlineQueryID string `json:"inline_query_id"`
	// Results 内联查询的 JSON 序列化结果数组
	Results []interface{} `json:"results"`
	// CacheTime 回调查询结果可以在客户端缓存的最长时间（以秒为单位）。 Telegram 应用程序将从 3.14 版本开始支持缓存。默认为 0
	CacheTime int `json:"cache_time"`
	// IsPersonal 如果结果可以仅针对发送查询的用户缓存在服务器端，则传递 True。默认情况下，结果可能会返回给发送相同查询的任何用户
	IsPersonal bool `json:"is_personal"`
	// NextOffset 可选。下一个请求的偏移量。如果为空，则没有更多结果
	NextOffset string `json:"next_offset"`
	// SwitchPMText 旧参数。未设置 Button 时，会与 SwitchPMParameter 一起转换为 button {text, start_parameter} 发送
	SwitchPMText string `json:"switch_pm_text"`
	// SwitchPMParameter 旧参数。见 SwitchPMText
	SwitchPMParameter string `json:"switch_pm_parameter"`
	// Button 可选。显示在内联查询结果上方的按钮的 JSON 序列化对象
	Button *InlineQueryResultsButton `json:"button,omitempty"`
}

func (config InlineConfig) method() string {
	return "answerInlineQuery"
}

func (config InlineConfig) params() (Params, error) {
	params := make(Params)

	params["inline_query_id"] = config.InlineQueryID
	params.AddNonZero("cache_time", config.CacheTime)
	params.AddBool("is_personal", config.IsPersonal)
	params.AddNonEmpty("next_offset", config.NextOffset)
	button := config.Button
	if button == nil && config.SwitchPMText != "" {
		button = &InlineQueryResultsButton{Text: config.SwitchPMText}
		if config.SwitchPMParameter != "" {
			button.StartParameter = &config.SwitchPMParameter
		}
	}
	if err := params.AddInterface("button", button); err != nil {
		return params, err
	}
	err := params.AddInterface("results", config.Results)

	return params, err
}

// AnswerWebAppQueryConfig 用于设置与 Web App 交互的结果，
// 并代表用户向发起查询的聊天发送相应消息。
type AnswerWebAppQueryConfig struct {
	// WebAppQueryID 要回答的查询的唯一标识符
	WebAppQueryID string `json:"web_app_query_id"`
	// Result 描述要发送的消息的 InlineQueryResult 对象。
	Result interface{} `json:"result"`
}

func (config AnswerWebAppQueryConfig) method() string {
	return "answerWebAppQuery"
}

func (config AnswerWebAppQueryConfig) params() (Params, error) {
	params := make(Params)

	params["web_app_query_id"] = config.WebAppQueryID
	err := params.AddInterface("result", config.Result)

	return params, err
}

// AnswerGuestQueryConfig 用于代表机器人通过以下方式发送消息
// 访客模式。
type AnswerGuestQueryConfig struct {
	// GuestQueryID 要回答的查询的唯一标识符
	GuestQueryID string `json:"guest_query_id"`
	// Result 描述要发送的消息的 InlineQueryResult 对象。
	Result interface{} `json:"result"`
}

func (config AnswerGuestQueryConfig) method() string {
	return "answerGuestQuery"
}

func (config AnswerGuestQueryConfig) params() (Params, error) {
	params := make(Params)

	params["guest_query_id"] = config.GuestQueryID
	err := params.AddInterface("result", config.Result)

	return params, err
}

// CallbackConfig 包含有关进行 CallbackQuery 响应的信息。
type CallbackConfig struct {
	// CallbackQueryID 要回答的查询的唯一标识符
	CallbackQueryID string `json:"callback_query_id"`
	// Text 任务文本
	Text string `json:"text"`
	// ShowAlert 如果为 True，客户端将显示警报，而不是聊天屏幕顶部的通知。默认为 False
	ShowAlert bool `json:"show_alert"`
	// URL 可选。按下按钮时要打开的 HTTP 或 tg:// URL。如果隐私设置允许，链接 tg://user?id=<user_id> 可用于通过标识符提及用户，而无需使用用户名
	URL string `json:"url"`
	// CacheTime 回调查询结果可以在客户端缓存的最长时间（以秒为单位）。 Telegram 应用程序将从 3.14 版本开始支持缓存。默认为 0
	CacheTime int `json:"cache_time"`
}

func (config CallbackConfig) method() string {
	return "answerCallbackQuery"
}

func (config CallbackConfig) params() (Params, error) {
	params := make(Params)

	params["callback_query_id"] = config.CallbackQueryID
	params.AddNonEmpty("text", config.Text)
	params.AddBool("show_alert", config.ShowAlert)
	params.AddNonEmpty("url", config.URL)
	params.AddNonZero("cache_time", config.CacheTime)

	return params, nil
}

// ChatMemberConfig 包含有关聊天中用户的信息以供使用
// 具有管理功能，例如踢出或取消禁止用户。
type ChatMemberConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// SuperGroupUsername 字段说明待补充。
	SuperGroupUsername string
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
	// UserID 目标用户的唯一标识符
	UserID int64
}

// UnbanChatMemberConfig 允许您取消禁止用户。
type UnbanChatMemberConfig struct {
	// ChatMemberConfig 嵌入基础配置。
	ChatMemberConfig
	// OnlyIfBanned 如果用户未被禁止，则不执行任何操作
	OnlyIfBanned bool
}

func (config UnbanChatMemberConfig) method() string {
	return "unbanChatMember"
}

func (config UnbanChatMemberConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername, config.ChannelUsername)
	params.AddNonZero64("user_id", config.UserID)
	params.AddBool("only_if_banned", config.OnlyIfBanned)

	return params, nil
}

// BanChatMemberConfig 包含用于踢用户的额外字段。
type BanChatMemberConfig struct {
	// ChatMemberConfig 嵌入基础配置。
	ChatMemberConfig
	// UntilDate 对该用户解除限制的日期； Unix 时间。如果为 0，则该用户将被永久禁止
	UntilDate int64
	// RevokeMessages 传递 True 可从正在删除的用户的聊天中删除所有消息。如果为 False，用户将能够看到组中在用户被删除之前发送的消息。对于超级群和频道始终为 True
	RevokeMessages bool
}

func (config BanChatMemberConfig) method() string {
	return "banChatMember"
}

func (config BanChatMemberConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)
	params.AddNonZero64("user_id", config.UserID)
	params.AddNonZero64("until_date", config.UntilDate)
	params.AddBool("revoke_messages", config.RevokeMessages)

	return params, nil
}

// KickChatMemberConfig 包含禁止用户的额外字段。
//
// 在 Telegram Bot API 的更高版本中，它被重命名为 BanChatMember。
type KickChatMemberConfig = BanChatMemberConfig

// RestrictChatMemberConfig 包含限制聊天成员的字段
type RestrictChatMemberConfig struct {
	// ChatMemberConfig 嵌入基础配置。
	ChatMemberConfig
	// UntilDate 对该用户解除限制的日期； Unix 时间。如果为 0，则该用户将被永久禁止
	UntilDate int64
	// Permissions 可选。组和超级群的默认聊天成员权限
	Permissions *ChatPermissions
	// UseIndependentChatPermissions 如果单独设置聊天权限，则传递 True。否则，can_send_other_messages 和 can_add_web_page_previews 权限将隐含 can_send_messages、can_send_audios、can_send_documents、can_send_photos、can_send_videos、can_send_video_notes 和 can_send_voice_notes 权限； can_send_polls 权限将意味着 can_send_messages 权限
	UseIndependentChatPermissions bool
}

func (config RestrictChatMemberConfig) method() string {
	return "restrictChatMember"
}

func (config RestrictChatMemberConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername, config.ChannelUsername)
	params.AddNonZero64("user_id", config.UserID)

	err := params.AddInterface("permissions", config.Permissions)
	params.AddBool("use_independent_chat_permissions", config.UseIndependentChatPermissions)
	params.AddNonZero64("until_date", config.UntilDate)

	return params, err
}

// PromoteChatMemberConfig 包含用于提升聊天成员的字段
type PromoteChatMemberConfig struct {
	// ChatMemberConfig 嵌入基础配置。
	ChatMemberConfig
	// IsAnonymous 当用户在聊天中的存在被隐藏
	IsAnonymous bool
	// CanManageChat 确实如此，如果管理员可以访问聊天事件日志、获取增强列表、查看隐藏的超级群和频道成员、报告垃圾邮件、忽略慢速模式以及将消息发送到聊天而无需支付 Telegram Stars。由任何其他管理员权限暗示
	CanManageChat bool
	// CanChangeInfo 当允许用户更改聊天标题、照片和其他设置
	CanChangeInfo bool
	// CanPostMessages 可选。确实如此，如果管理员可以在频道中发布消息、批准建议的帖子或访问频道统计数据；仅适用于频道
	CanPostMessages bool
	// CanEditMessages 可选。确实如此，如果管理员可以编辑其他用户的消息并且可以固定消息；仅适用于频道
	CanEditMessages bool
	// CanDeleteMessages 当管理员可以删除其他用户的消息
	CanDeleteMessages bool
	// CanManageVideoChats 确实如此，如果管理员可以管理视频聊天
	CanManageVideoChats bool
	// CanInviteUsers 当允许用户邀请新用户加入聊天
	CanInviteUsers bool
	// CanRestrictMembers 当管理员可以限制、禁止或取消禁止聊天成员，或者访问超级群统计信息
	CanRestrictMembers bool
	// CanPinMessages 可选。如果允许用户固定消息，则为 true；仅适用于团体和超团体
	CanPinMessages bool
	// CanPromoteMembers 当管理员可以添加具有其自身权限子集的新管理员或直接或间接降级他们已提升的管理员（由用户指定的管理员提升）
	CanPromoteMembers bool
	// CanManageTags 可选。确实，如果管理员可以编辑普通会员的标签；仅适用于团体和超团体。如果省略，则默认为 can_pin_messages 的值
	CanManageTags bool
	// CanPostStories 确实如此，如果管理员可以在聊天中发布故事
	CanPostStories bool
	// CanEditStories 确实如此，如果管理员可以编辑其他用户发布的故事、将故事发布到聊天页面、固定聊天故事以及访问聊天的故事存档
	CanEditStories bool
	// CanDeleteStories 当管理员可以删除其他用户发布的故事
	CanDeleteStories bool
	// CanManageTopics 可选。当允许用户创建、重命名、关闭和重新打开论坛主题；仅适用于超级群
	CanManageTopics bool
	// CanManageDirectMessages 可选。确实如此，如果管理员可以管理频道的直接消息并拒绝建议的帖子；仅适用于频道
	CanManageDirectMessages bool
	// CanSendWelcomeMessages 如果管理员可以管理聊天欢迎消息，或者对于机器人而言可以直接发送欢迎消息，则传递 True
	CanSendWelcomeMessages bool
}

func (config PromoteChatMemberConfig) method() string {
	return "promoteChatMember"
}

func (config PromoteChatMemberConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername, config.ChannelUsername)
	params.AddNonZero64("user_id", config.UserID)

	params.AddBool("is_anonymous", config.IsAnonymous)
	params.AddBool("can_manage_chat", config.CanManageChat)
	params.AddBool("can_change_info", config.CanChangeInfo)
	params.AddBool("can_post_messages", config.CanPostMessages)
	params.AddBool("can_edit_messages", config.CanEditMessages)
	params.AddBool("can_delete_messages", config.CanDeleteMessages)
	params.AddBool("can_manage_video_chats", config.CanManageVideoChats)
	params.AddBool("can_invite_users", config.CanInviteUsers)
	params.AddBool("can_restrict_members", config.CanRestrictMembers)
	params.AddBool("can_pin_messages", config.CanPinMessages)
	params.AddBool("can_promote_members", config.CanPromoteMembers)
	params.AddBool("can_manage_tags", config.CanManageTags)
	params.AddBool("can_post_stories", config.CanPostStories)
	params.AddBool("can_edit_stories", config.CanEditStories)
	params.AddBool("can_delete_stories", config.CanDeleteStories)
	params.AddBool("can_manage_topics", config.CanManageTopics)
	params.AddBool("can_manage_direct_messages", config.CanManageDirectMessages)
	params.AddBool("can_send_welcome_messages", config.CanSendWelcomeMessages)

	return params, nil
}

// SetChatAdministratorCustomTitle 设置由机器人为聊天提升/任命的管理员用户的自定义头衔。
type SetChatAdministratorCustomTitle struct {
	// ChatMemberConfig 嵌入基础配置。
	ChatMemberConfig
	// CustomTitle 可选。该用户的自定义标题
	CustomTitle string
}

func (SetChatAdministratorCustomTitle) method() string {
	return "setChatAdministratorCustomTitle"
}

func (config SetChatAdministratorCustomTitle) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername, config.ChannelUsername)
	params.AddNonZero64("user_id", config.UserID)
	params.AddNonEmpty("custom_title", config.CustomTitle)

	return params, nil
}

// BanChatSenderChatConfig 禁止超级组或频道中的频道聊天。的
// 聊天的所有者将无法发送消息并加入直播
// 代表聊天，除非先解禁。该机器人必须是
// 超级组或频道中的管理员才能使其工作，并且必须具有
// 适当的管理员权限。
type BanChatSenderChatConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
	// SenderChatID 目标发送者聊天的唯一标识符
	SenderChatID int64
	// UntilDate 对该用户解除限制的日期； Unix 时间。如果为 0，则该用户将被永久禁止
	UntilDate int
}

func (config BanChatSenderChatConfig) method() string {
	return "banChatSenderChat"
}

func (config BanChatSenderChatConfig) params() (Params, error) {
	params := make(Params)

	_ = params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)
	params.AddNonZero64("sender_chat_id", config.SenderChatID)
	params.AddNonZero("until_date", config.UntilDate)

	return params, nil
}

// UnbanChatSenderChatConfig 取消禁止以前禁止的频道聊天
// 超级组或频道。机器人必须是管理员才能运行，并且
// 必须具有适当的管理员权限。
type UnbanChatSenderChatConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
	// SenderChatID 目标发送者聊天的唯一标识符
	SenderChatID int64
}

func (config UnbanChatSenderChatConfig) method() string {
	return "unbanChatSenderChat"
}

func (config UnbanChatSenderChatConfig) params() (Params, error) {
	params := make(Params)

	_ = params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)
	params.AddNonZero64("sender_chat_id", config.SenderChatID)

	return params, nil
}

// ChatConfig 包含有关获取聊天信息的信息。
type ChatConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// SuperGroupUsername 字段说明待补充。
	SuperGroupUsername string
}

func (config ChatConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)

	return params, nil
}

// ChatInfoConfig 包含有关获取聊天信息的信息。
type ChatInfoConfig struct {
	// ChatConfig 嵌入基础配置。
	ChatConfig
}

func (ChatInfoConfig) method() string {
	return "getChat"
}

// ChatMemberCountConfig 包含有关获取聊天中的用户数量的信息。
//
// Deprecated: Telegram 已移除 getChatMembersCount，该配置现在请求 getChatMemberCount；请改用 GetChatMemberCountConfig。
type ChatMemberCountConfig struct {
	// ChatConfig 嵌入基础配置。
	ChatConfig
}

func (ChatMemberCountConfig) method() string {
	return "getChatMemberCount"
}

// ChatAdministratorsConfig 包含有关获取聊天管理员的信息。
type ChatAdministratorsConfig struct {
	// ChatConfig 嵌入基础配置。
	ChatConfig
	// ReturnBots 传递 True 以另外接收作为聊天管理员的所有机器人。默认情况下，除了当前机器人之外的机器人将被忽略
	ReturnBots bool
}

func (ChatAdministratorsConfig) method() string {
	return "getChatAdministrators"
}

func (config ChatAdministratorsConfig) params() (Params, error) {
	params, err := config.ChatConfig.params()
	if err != nil {
		return params, err
	}
	params.AddBool("return_bots", config.ReturnBots)
	return params, nil
}

// SetChatPermissionsConfig 允许您设置默认权限
// 团体中的成员。机器人必须是管理员并且有权
// 限制成员。
type SetChatPermissionsConfig struct {
	// ChatConfig 嵌入基础配置。
	ChatConfig
	// Permissions 可选。组和超级群的默认聊天成员权限
	Permissions *ChatPermissions
	// UseIndependentChatPermissions 如果单独设置聊天权限，则传递 True。否则，can_send_other_messages 和 can_add_web_page_previews 权限将隐含 can_send_messages、can_send_audios、can_send_documents、can_send_photos、can_send_videos、can_send_video_notes 和 can_send_voice_notes 权限； can_send_polls 权限将意味着 can_send_messages 权限
	UseIndependentChatPermissions bool
}

func (SetChatPermissionsConfig) method() string {
	return "setChatPermissions"
}

func (config SetChatPermissionsConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)
	err := params.AddInterface("permissions", config.Permissions)
	params.AddBool("use_independent_chat_permissions", config.UseIndependentChatPermissions)

	return params, err
}

// ChatInviteLinkConfig 包含有关获取聊天链接的信息。
//
// 请注意，生成新链接将撤销所有先前的链接。
type ChatInviteLinkConfig struct {
	// ChatConfig 嵌入基础配置。
	ChatConfig
}

func (ChatInviteLinkConfig) method() string {
	return "exportChatInviteLink"
}

func (config ChatInviteLinkConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)

	return params, nil
}

// CreateChatInviteLinkConfig 允许您创建额外的邀请链接
// 聊天。机器人必须是聊天中的管理员才能正常工作，并且
// 必须具有适当的管理权限。可以使用以下命令撤销该链接
// 撤销ChatInviteLinkConfig。
type CreateChatInviteLinkConfig struct {
	// ChatConfig 嵌入基础配置。
	ChatConfig
	// Name 机器人的名字
	Name string
	// ExpireDate 可选。链接即将过期或已经过期的时间点（Unix 时间戳）
	ExpireDate int
	// MemberLimit 可选。通过此邀请链接加入聊天后可以同时成为聊天成员的最大用户数； 1-99999
	MemberLimit int
	// CreatesJoinRequest 确实如此，如果通过链接加入聊天的用户需要得到聊天管理员的批准
	CreatesJoinRequest bool
}

func (CreateChatInviteLinkConfig) method() string {
	return "createChatInviteLink"
}

func (config CreateChatInviteLinkConfig) params() (Params, error) {
	params := make(Params)

	params.AddNonEmpty("name", config.Name)
	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)
	params.AddNonZero("expire_date", config.ExpireDate)
	params.AddNonZero("member_limit", config.MemberLimit)
	params.AddBool("creates_join_request", config.CreatesJoinRequest)

	return params, nil
}

// EditChatInviteLinkConfig 允许您编辑创建的非主要邀请链接
// 由机器人。机器人必须是聊天中的管理员才能正常工作，并且
// 必须具有适当的管理权限。
type EditChatInviteLinkConfig struct {
	// ChatConfig 嵌入基础配置。
	ChatConfig
	// InviteLink 可选。主要邀请链接，用于群组、超级群组和频道聊天
	InviteLink string
	// Name 机器人的名字
	Name string
	// ExpireDate 可选。链接即将过期或已经过期的时间点（Unix 时间戳）
	ExpireDate int
	// MemberLimit 可选。通过此邀请链接加入聊天后可以同时成为聊天成员的最大用户数； 1-99999
	MemberLimit int
	// CreatesJoinRequest 确实如此，如果通过链接加入聊天的用户需要得到聊天管理员的批准
	CreatesJoinRequest bool
}

func (EditChatInviteLinkConfig) method() string {
	return "editChatInviteLink"
}

func (config EditChatInviteLinkConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)
	params.AddNonEmpty("name", config.Name)
	params["invite_link"] = config.InviteLink
	params.AddNonZero("expire_date", config.ExpireDate)
	params.AddNonZero("member_limit", config.MemberLimit)
	params.AddBool("creates_join_request", config.CreatesJoinRequest)

	return params, nil
}

// RevokeChatInviteLinkConfig 允许您撤销由
// 机器人。如果主链接被撤销，则会自动生成新链接。
// 机器人必须是聊天中的管理员才能使其工作，并且必须具有
// 适当的管理权限。
type RevokeChatInviteLinkConfig struct {
	// ChatConfig 嵌入基础配置。
	ChatConfig
	// InviteLink 可选。主要邀请链接，用于群组、超级群组和频道聊天
	InviteLink string
}

func (RevokeChatInviteLinkConfig) method() string {
	return "revokeChatInviteLink"
}

func (config RevokeChatInviteLinkConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)
	params["invite_link"] = config.InviteLink

	return params, nil
}

// ApproveChatJoinRequestConfig 允许您批准聊天加入请求。
type ApproveChatJoinRequestConfig struct {
	// ChatConfig 嵌入基础配置。
	ChatConfig
	// UserID 目标用户的唯一标识符
	UserID int64
}

func (ApproveChatJoinRequestConfig) method() string {
	return "approveChatJoinRequest"
}

func (config ApproveChatJoinRequestConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)
	params.AddNonZero("user_id", int(config.UserID))

	return params, nil
}

// DeclineChatJoinRequest 允许您拒绝聊天加入请求。
type DeclineChatJoinRequest struct {
	// ChatConfig 嵌入基础配置。
	ChatConfig
	// UserID 目标用户的唯一标识符
	UserID int64
}

func (DeclineChatJoinRequest) method() string {
	return "declineChatJoinRequest"
}

func (config DeclineChatJoinRequest) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)
	params.AddNonZero("user_id", int(config.UserID))

	return params, nil
}

// LeaveChatConfig 允许您离开聊天。
type LeaveChatConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
}

func (config LeaveChatConfig) method() string {
	return "leaveChat"
}

func (config LeaveChatConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)

	return params, nil
}

// ChatConfigWithUser 包含有关聊天和用户的信息。
type ChatConfigWithUser struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// SuperGroupUsername 字段说明待补充。
	SuperGroupUsername string
	// UserID 目标用户的唯一标识符
	UserID int64
}

func (config ChatConfigWithUser) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)
	params.AddNonZero64("user_id", config.UserID)

	return params, nil
}

// GetChatMemberConfig 是有关获取聊天中特定成员的信息。
type GetChatMemberConfig struct {
	// ChatConfigWithUser 嵌入基础配置。
	ChatConfigWithUser
}

func (GetChatMemberConfig) method() string {
	return "getChatMember"
}

// InvoiceConfig 包含 sendInvoice 请求的信息。
type InvoiceConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	Title         string         // 必填
	Description   string         // 必填
	Payload       string         // 必填
	ProviderToken string         // 必填
	Currency      string         // 必填
	Prices        []LabeledPrice // 必填
	// MaxTipAmount 可选。以货币最小单位（整数，非浮点/双精度）表示的小费的最大接受金额。例如，对于 1.45 美元的最大小费，请通过 max_tip_amount = 145。请参阅currency.json 中的 exp 参数，它显示每种货币小数点后的位数（大多数货币为 2）。默认为 0。不支持 Telegram Stars 中的付款
	MaxTipAmount int
	// SuggestedTipAmounts 可选。一个 JSON 序列化的数组，其中包含以货币最小单位表示的建议小费金额（整数，而不是浮点/双精度）。最多可以指定 4 个建议小费金额。建议的小费金额必须为正数，按严格递增的顺序传递，并且不得超过 max_tip_amount
	SuggestedTipAmounts []int
	// StartParameter 可选。当用户按下按钮时发送到机器人的 /start 消息的深层链接参数。 1-64 个字符，仅允许使用 A-Z、a-z、0-9、_ 和 -。示例：发送 YouTube 视频的内​​联机器人可以要求用户将机器人连接到其 YouTube 帐户，以相应地调整搜索结果。为此，它会在结果上方甚至在显示任何结果之前显示“连接您的 YouTube 帐户”按钮。用户按下按钮，切换到与机器人的私人聊天，并在此过程中传递一个启动参数，指示机器人返回 OAuth 链接。完成后，机器人可以提供 switch_inline 按钮，以便用户可以轻松返回到他们想要使用机器人内联功能的聊天
	StartParameter string
	// ProviderData 可选。发票数据的 JSON 序列化对象，将与支付提供商共享。支付提供商应提供必填字段的详细说明
	ProviderData string
	// PhotoURL 照片的有效 URL。照片必须为 JPEG 格式。照片大小不得超过 5MB
	PhotoURL string
	// PhotoSize 可选。照片大小（以字节为单位）
	PhotoSize int
	// PhotoWidth 可选。照片的宽度
	PhotoWidth int
	// PhotoHeight 可选。照片高度
	PhotoHeight int
	// NeedName 可选。如果您需要用户的全名才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedName bool
	// NeedPhoneNumber 可选。如果您需要用户的电话号码才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedPhoneNumber bool
	// NeedEmail 可选。如果您需要用户的电子邮件地址才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedEmail bool
	// NeedShippingAddress 可选。如果您需要用户的送货地址才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedShippingAddress bool
	// SendPhoneNumberToProvider 可选。如果应将用户的电话号码发送给提供商，则传递 True。 Telegram Stars 中的付款被忽略
	SendPhoneNumberToProvider bool
	// SendEmailToProvider 可选。如果应将用户的电子邮件地址发送给提供商，则传递 True。 Telegram Stars 中的付款被忽略
	SendEmailToProvider bool
	// IsFlexible 可选。如果最终价格取决于运输方式，则为 True。 Telegram Stars 中的付款被忽略
	IsFlexible bool
}

func (config InvoiceConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)
	if err != nil {
		return params, err
	}

	params["title"] = config.Title
	params["description"] = config.Description
	params["payload"] = config.Payload
	params["provider_token"] = config.ProviderToken
	params["currency"] = config.Currency
	if err = params.AddInterface("prices", config.Prices); err != nil {
		return params, err
	}

	params.AddNonZero("max_tip_amount", config.MaxTipAmount)
	err = params.AddInterface("suggested_tip_amounts", config.SuggestedTipAmounts)
	params.AddNonEmpty("start_parameter", config.StartParameter)
	params.AddNonEmpty("provider_data", config.ProviderData)
	params.AddNonEmpty("photo_url", config.PhotoURL)
	params.AddNonZero("photo_size", config.PhotoSize)
	params.AddNonZero("photo_width", config.PhotoWidth)
	params.AddNonZero("photo_height", config.PhotoHeight)
	params.AddBool("need_name", config.NeedName)
	params.AddBool("need_phone_number", config.NeedPhoneNumber)
	params.AddBool("need_email", config.NeedEmail)
	params.AddBool("need_shipping_address", config.NeedShippingAddress)
	params.AddBool("is_flexible", config.IsFlexible)
	params.AddBool("send_phone_number_to_provider", config.SendPhoneNumberToProvider)
	params.AddBool("send_email_to_provider", config.SendEmailToProvider)

	return params, err
}

func (config InvoiceConfig) method() string {
	return "sendInvoice"
}

// ShippingConfig 包含answerShippingQuery 请求的信息。
type ShippingConfig struct {
	ShippingQueryID string // 必填
	OK              bool   // 必填
	// ShippingOptions 如果 ok 为 True，则为必需。可用运输选项的 JSON 序列化数组
	ShippingOptions []ShippingOption
	// ErrorMessage 如果 ok 为 False，则为必需。采用人类可读形式的错误消息，解释了无法继续结账的原因（例如，“抱歉，在您忙着填写付款详细信息时，有人刚刚购买了我们最后一件令人惊叹的黑色 T 恤。请选择其他颜色或服装！”）。 Telegram 将向用户显示此消息
	ErrorMessage string
}

func (config ShippingConfig) method() string {
	return "answerShippingQuery"
}

func (config ShippingConfig) params() (Params, error) {
	params := make(Params)

	params["shipping_query_id"] = config.ShippingQueryID
	params.AddBool("ok", config.OK)
	err := params.AddInterface("shipping_options", config.ShippingOptions)
	params.AddNonEmpty("error_message", config.ErrorMessage)

	return params, err
}

// PreCheckoutConfig 包含answerPreCheckoutQuery 请求的信息。
type PreCheckoutConfig struct {
	PreCheckoutQueryID string // 必填
	OK                 bool   // 必填
	// ErrorMessage 如果 ok 为 False，则为必需。采用人类可读形式的错误消息，解释了无法继续结账的原因（例如，“抱歉，在您忙着填写付款详细信息时，有人刚刚购买了我们最后一件令人惊叹的黑色 T 恤。请选择其他颜色或服装！”）。 Telegram 将向用户显示此消息
	ErrorMessage string
}

func (config PreCheckoutConfig) method() string {
	return "answerPreCheckoutQuery"
}

func (config PreCheckoutConfig) params() (Params, error) {
	params := make(Params)

	params["pre_checkout_query_id"] = config.PreCheckoutQueryID
	params.AddBool("ok", config.OK)
	params.AddNonEmpty("error_message", config.ErrorMessage)

	return params, nil
}

// DeleteMessageConfig 包含要删除的聊天消息的信息。
type DeleteMessageConfig struct {
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// MessageID 可选。原始聊天中的唯一消息标识符。仅当原始聊天是超级群或频道时才可用
	MessageID int64
}

func (config DeleteMessageConfig) method() string {
	return "deleteMessage"
}

func (config DeleteMessageConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)
	params.AddNonZero64("message_id", config.MessageID)

	return params, nil
}

// PinChatMessageConfig 包含聊天中要固定的消息的信息。
type PinChatMessageConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
	// MessageID 可选。原始聊天中的唯一消息标识符。仅当原始聊天是超级群或频道时才可用
	MessageID int
	// DisableNotification 默默地发送消息。用户将收到无声音的通知
	DisableNotification bool
	// BusinessConnectionID 可选。将代表其置顶消息的业务连接的唯一标识符
	BusinessConnectionID string
}

func (config PinChatMessageConfig) method() string {
	return "pinChatMessage"
}

func (config PinChatMessageConfig) params() (Params, error) {
	params := make(Params)

	params.AddNonEmpty("business_connection_id", config.BusinessConnectionID)

	params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)
	params.AddNonZero("message_id", config.MessageID)
	params.AddBool("disable_notification", config.DisableNotification)

	return params, nil
}

// UnpinChatMessageConfig 包含要取消固定的聊天消息的信息。
//
// 如果未指定 MessageID，它将取消固定最近的 pin。
type UnpinChatMessageConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
	// MessageID 可选。原始聊天中的唯一消息标识符。仅当原始聊天是超级群或频道时才可用
	MessageID int
	// BusinessConnectionID 可选。将代表其取消置顶消息的业务连接的唯一标识符
	BusinessConnectionID string
}

func (config UnpinChatMessageConfig) method() string {
	return "unpinChatMessage"
}

func (config UnpinChatMessageConfig) params() (Params, error) {
	params := make(Params)

	params.AddNonEmpty("business_connection_id", config.BusinessConnectionID)

	params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)
	params.AddNonZero("message_id", config.MessageID)

	return params, nil
}

// UnpinAllChatMessagesConfig 包含要取消固定的所有消息的信息
// 聊天。
type UnpinAllChatMessagesConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
}

func (config UnpinAllChatMessagesConfig) method() string {
	return "unpinAllChatMessages"
}

func (config UnpinAllChatMessagesConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)

	return params, nil
}

// SetChatPhotoConfig 允许您设置群组、超级群组或频道的照片。
type SetChatPhotoConfig struct {
	// BaseFile 嵌入基础配置。
	BaseFile
}

func (config SetChatPhotoConfig) method() string {
	return "setChatPhoto"
}

func (config SetChatPhotoConfig) files() []RequestFile {
	return []RequestFile{{
		Name: "photo",
		Data: config.File,
	}}
}

// DeleteChatPhotoConfig 允许您删除群组、超级群组或频道的照片。
type DeleteChatPhotoConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
}

func (config DeleteChatPhotoConfig) method() string {
	return "deleteChatPhoto"
}

func (config DeleteChatPhotoConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)

	return params, nil
}

// SetChatTitleConfig 允许您设置私人聊天以外的内容的标题。
type SetChatTitleConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string

	// Title 可选。由发送者或音频标签定义的音频标题
	Title string
}

func (config SetChatTitleConfig) method() string {
	return "setChatTitle"
}

func (config SetChatTitleConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)
	params["title"] = config.Title

	return params, nil
}

// SetChatDescriptionConfig 允许您设置超级组或频道的描述。
type SetChatDescriptionConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string

	// Description 命令的描述； 1-256 个字符
	Description string
}

func (config SetChatDescriptionConfig) method() string {
	return "setChatDescription"
}

func (config SetChatDescriptionConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)
	params["description"] = config.Description

	return params, nil
}

// GetStickerSetConfig 允许您获取一组贴纸。
type GetStickerSetConfig struct {
	// Name 机器人的名字
	Name string
}

func (config GetStickerSetConfig) method() string {
	return "getStickerSet"
}

func (config GetStickerSetConfig) params() (Params, error) {
	params := make(Params)

	params["name"] = config.Name

	return params, nil
}

// UploadStickerConfig 允许您上传贴纸以供稍后在集合中使用。
type UploadStickerConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
	// Sticker 可选。业务介绍贴纸
	Sticker RequestFileData
	// StickerFormat 贴纸格式，必须是“静态”、“动画”、“视频”之一；对应 JSON 协议字面量依次为 `static`、`animated`、`video`
	StickerFormat string
}

func (config UploadStickerConfig) method() string {
	return "uploadStickerFile"
}

func (config UploadStickerConfig) params() (Params, error) {
	params := make(Params)

	params.AddNonZero64("user_id", config.UserID)
	params["sticker_format"] = config.StickerFormat

	if isNilValue(config.Sticker) {
		return params, nil
	}

	if config.Sticker.NeedsUpload() {
		params["sticker"] = "attach://sticker"
	} else {
		params["sticker"] = config.Sticker.SendData()
	}

	return params, nil
}

func (config UploadStickerConfig) files() []RequestFile {
	if isNilValue(config.Sticker) || !config.Sticker.NeedsUpload() {
		return nil
	}

	return []RequestFile{{
		Name: "sticker",
		Data: config.Sticker,
	}}
}

// NewStickerSetConfig 允许创建新的贴纸集。
type NewStickerSetConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
	// Name 机器人的名字
	Name string
	// Title 可选。由发送者或音频标签定义的音频标题
	Title string
	// Stickers 所有套装贴纸列表
	Stickers []InputSticker
	// StickerType 集合中贴纸的类型，目前为“常规”、“面具”、“自定义表情符号”之一；对应 JSON 协议字面量依次为 `regular`、`mask`、`custom_emoji`
	StickerType string
	// NeedsRepainting 可选。确实如此，如果必须将贴纸重新绘制为消息中的文本颜色、表情符号状态下的 Telegram Premium 徽章的颜色、聊天照片上的白色或其他地方的其他适当的颜色
	NeedsRepainting bool
}

func (config NewStickerSetConfig) method() string {
	return "createNewStickerSet"
}

func (config NewStickerSetConfig) params() (Params, error) {
	params := make(Params)

	params.AddNonZero64("user_id", config.UserID)
	params["name"] = config.Name
	params["title"] = config.Title
	params.AddNonEmpty("sticker_type", config.StickerType)
	params.AddBool("needs_repainting", config.NeedsRepainting)

	stickers := make([]InputSticker, 0, len(config.Stickers))
	for index := range config.Stickers {
		sticker, _ := prepareInputStickerForUpload(config.Stickers[index], fmt.Sprintf("sticker%d", index))
		stickers = append(stickers, sticker)
	}

	if err := params.AddInterface("stickers", stickers); err != nil {
		return params, err
	}

	return params, nil
}

func (config NewStickerSetConfig) files() []RequestFile {
	files := make([]RequestFile, 0, len(config.Stickers))
	for index := range config.Stickers {
		_, stickerFiles := prepareInputStickerForUpload(config.Stickers[index], fmt.Sprintf("sticker%d", index))
		files = append(files, stickerFiles...)
	}

	return files
}

// AddStickerConfig 允许您将贴纸添加到集合中。
type AddStickerConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
	// Name 机器人的名字
	Name string
	// Sticker 可选。业务介绍贴纸
	Sticker InputSticker
}

func (config AddStickerConfig) method() string {
	return "addStickerToSet"
}

func (config AddStickerConfig) params() (Params, error) {
	params := make(Params)

	params.AddNonZero64("user_id", config.UserID)
	params["name"] = config.Name

	sticker, _ := prepareInputStickerForUpload(config.Sticker, "sticker")
	if err := params.AddInterface("sticker", sticker); err != nil {
		return params, err
	}

	return params, nil
}

func (config AddStickerConfig) files() []RequestFile {
	_, files := prepareInputStickerForUpload(config.Sticker, "sticker")
	return files
}

func prepareInputStickerForUpload(sticker InputSticker, attachName string) (InputSticker, []RequestFile) {
	prepared := sticker
	if isNilValue(prepared.Sticker) || !prepared.Sticker.NeedsUpload() {
		return prepared, nil
	}

	prepared.Sticker = fileAttach("attach://" + attachName)
	return prepared, []RequestFile{{Name: attachName, Data: sticker.Sticker}}
}

// SetStickerPositionConfig 允许您更改集合中贴纸的位置。
type SetStickerPositionConfig struct {
	// Sticker 可选。业务介绍贴纸
	Sticker string
	// Position 在比赛高分表中的位置
	Position int
}

func (config SetStickerPositionConfig) method() string {
	return "setStickerPositionInSet"
}

func (config SetStickerPositionConfig) params() (Params, error) {
	params := make(Params)

	params["sticker"] = config.Sticker
	params.AddNonZero("position", config.Position)

	return params, nil
}

// DeleteStickerConfig 允许您从集合中删除贴纸。
type DeleteStickerConfig struct {
	// Sticker 可选。业务介绍贴纸
	Sticker string
}

func (config DeleteStickerConfig) method() string {
	return "deleteStickerFromSet"
}

func (config DeleteStickerConfig) params() (Params, error) {
	params := make(Params)

	params["sticker"] = config.Sticker

	return params, nil
}

// SetStickerSetThumbConfig 允许您设置贴纸集的缩略图。
//
// Deprecated: use SetStickerSetThumbnailConfig instead.
type SetStickerSetThumbConfig struct {
	// Name 机器人的名字
	Name string
	// UserID 目标用户的唯一标识符
	UserID int64
	// Thumb 字段说明待补充。
	Thumb RequestFileData
	// Format 添加的贴纸的格式必须是“静态”（对于 .WEBP 或 .PNG 图像）、“动画”（对于 .TGS 动画）、“视频”（对于 .WEBM 视频）之一；对应 JSON 协议字面量依次为 `static`、`animated`、`video`
	Format string
}

func (config SetStickerSetThumbConfig) method() string {
	return "setStickerSetThumbnail"
}

func (config SetStickerSetThumbConfig) params() (Params, error) {
	format := config.Format
	if format == "" {
		format = "static"
	}
	return (SetStickerSetThumbnailConfig{
		Name:      config.Name,
		UserID:    config.UserID,
		Thumbnail: config.Thumb,
		Format:    format,
	}).params()
}

func (config SetStickerSetThumbConfig) files() []RequestFile {
	return (SetStickerSetThumbnailConfig{
		Name:      config.Name,
		UserID:    config.UserID,
		Thumbnail: config.Thumb,
		Format:    config.Format,
	}).files()
}

// SetChatStickerSetConfig 允许您为超级组设置贴纸集。
type SetChatStickerSetConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// SuperGroupUsername 字段说明待补充。
	SuperGroupUsername string

	// StickerSetName 可选。对于超级群组，群组贴纸集的名称
	StickerSetName string
}

func (config SetChatStickerSetConfig) method() string {
	return "setChatStickerSet"
}

func (config SetChatStickerSetConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)
	params["sticker_set_name"] = config.StickerSetName

	return params, nil
}

// DeleteChatStickerSetConfig 允许您删除超级组的贴纸集。
type DeleteChatStickerSetConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// SuperGroupUsername 字段说明待补充。
	SuperGroupUsername string
}

func (config DeleteChatStickerSetConfig) method() string {
	return "deleteChatStickerSet"
}

func (config DeleteChatStickerSetConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.SuperGroupUsername)

	return params, nil
}

// MediaGroupConfig 允许您发送一组媒体。
//
// 媒体由 InputMedia 项（InputMediaPhoto、InputMediaVideo）组成。
type MediaGroupConfig struct {
	ChatID          int64  // 必填。目标聊天或频道的 ID。
	ChannelUsername string // 可选。目标频道用户名，与 ChatID 二选一。

	Media               []interface{} // 必填。要发送的媒体数组，元素为 InputMediaPhoto、InputMediaVideo 等。
	DisableNotification bool          // 可选。为 true 时静默发送消息。
	ReplyToMessageID    int64         // 可选。要回复的消息 ID；设置 ReplyParameters 后忽略。

	// BusinessConnectionID 可选。将代表其发送消息的业务连接的唯一标识符
	BusinessConnectionID string
	// MessageThreadID 可选。论坛目标消息线程（主题）的唯一标识符
	MessageThreadID int64
	// DirectMessagesTopicID 可选。消息将发送到的私信主题的标识符；如果消息发送到频道私信聊天，则必填
	DirectMessagesTopicID int64
	// ProtectContent 可选。保护已发送消息的内容不被转发和保存
	ProtectContent bool
	// AllowPaidBroadcast 可选。传递 True 以允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用
	AllowPaidBroadcast bool
	// MessageEffectID 可选。要添加到消息中的消息效果的唯一标识符；仅适用于私人聊天
	MessageEffectID string
	// ReplyParameters 可选。要回复的消息的描述。设置后发送 reply_parameters，而不是 reply_to_message_id
	ReplyParameters *ReplyParameters
}

func (config MediaGroupConfig) method() string {
	return "sendMediaGroup"
}

func (config MediaGroupConfig) params() (Params, error) {
	params := make(Params)

	params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)
	params.AddNonEmpty("business_connection_id", config.BusinessConnectionID)
	params.AddNonZero64("message_thread_id", config.MessageThreadID)
	params.AddNonZero64("direct_messages_topic_id", config.DirectMessagesTopicID)
	params.AddBool("disable_notification", config.DisableNotification)
	params.AddBool("protect_content", config.ProtectContent)
	params.AddBool("allow_paid_broadcast", config.AllowPaidBroadcast)
	params.AddNonEmpty("message_effect_id", config.MessageEffectID)
	if config.ReplyParameters != nil {
		if err := params.AddInterface("reply_parameters", config.ReplyParameters); err != nil {
			return params, err
		}
	} else {
		params.AddNonZero64("reply_to_message_id", config.ReplyToMessageID)
		params.dropLegacyReplyIfReplyParameters()
	}

	err := params.AddInterface("media", prepareInputMediaForParams(config.Media))

	return params, err
}

func (config MediaGroupConfig) files() []RequestFile {
	return prepareInputMediaForFiles(config.Media)
}

// DiceConfig 包含有关 sendDice 请求的信息。
type DiceConfig struct {
	// BaseChat 嵌入基础配置。
	BaseChat
	// Emoji 掷骰子动画所基于的表情符号。目前必须是 🎲、🎯、🏀、⚽、🎳 或 🎰 之一。🎲、🎯 和 🎳 可以取 1-6，🏀 和 ⚽ 可以取 1-5，🎰 可以取
	// 1-64。默认值为 “🎲”
	Emoji string
}

func (config DiceConfig) method() string {
	return "sendDice"
}

func (config DiceConfig) params() (Params, error) {
	params, err := config.BaseChat.paramsFor(config.method(), 0)
	if err != nil {
		return params, err
	}

	params.AddNonEmpty("emoji", config.Emoji)

	return params, err
}

// GetMyCommandsConfig 获取当前注册命令的列表。
type GetMyCommandsConfig struct {
	// Scope JSON 序列化对象，描述命令相关的用户范围。默认为 BotCommandScopeDefault
	Scope *BotCommandScope
	// LanguageCode 可选。用户语言的 IETF 语言标签
	LanguageCode string
}

func (config GetMyCommandsConfig) method() string {
	return "getMyCommands"
}

func (config GetMyCommandsConfig) params() (Params, error) {
	params := make(Params)

	err := params.AddInterface("scope", config.Scope)
	params.AddNonEmpty("language_code", config.LanguageCode)

	return params, err
}

// SetMyCommandsConfig 设置机器人可以理解的命令列表。
type SetMyCommandsConfig struct {
	// Commands 要设置为机器人命令列表的机器人命令的 JSON 序列化列表。最多可以指定 100 个命令
	Commands []BotCommand
	// Scope JSON 序列化对象，描述命令相关的用户范围。默认为 BotCommandScopeDefault
	Scope *BotCommandScope
	// LanguageCode 可选。用户语言的 IETF 语言标签
	LanguageCode string
}

func (config SetMyCommandsConfig) method() string {
	return "setMyCommands"
}

func (config SetMyCommandsConfig) params() (Params, error) {
	params := make(Params)

	if err := params.AddInterface("commands", config.Commands); err != nil {
		return params, err
	}
	err := params.AddInterface("scope", config.Scope)
	params.AddNonEmpty("language_code", config.LanguageCode)

	return params, err
}

type DeleteMyCommandsConfig struct {
	// Scope JSON 序列化对象，描述命令相关的用户范围。默认为 BotCommandScopeDefault
	Scope *BotCommandScope
	// LanguageCode 可选。用户语言的 IETF 语言标签
	LanguageCode string
}

func (config DeleteMyCommandsConfig) method() string {
	return "deleteMyCommands"
}

func (config DeleteMyCommandsConfig) params() (Params, error) {
	params := make(Params)

	err := params.AddInterface("scope", config.Scope)
	params.AddNonEmpty("language_code", config.LanguageCode)

	return params, err
}

// SetChatMenuButtonConfig 更改私人聊天中机器人的菜单按钮，
// 或默认菜单按钮。
type SetChatMenuButtonConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string

	// MenuButton 机器人新菜单按钮的 JSON 序列化对象。默认为菜单按钮默认
	MenuButton *MenuButton
}

func (config SetChatMenuButtonConfig) method() string {
	return "setChatMenuButton"
}

func (config SetChatMenuButtonConfig) params() (Params, error) {
	params := make(Params)

	if err := params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername); err != nil {
		return params, err
	}
	err := params.AddInterface("menu_button", config.MenuButton)

	return params, err
}

type GetChatMenuButtonConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64
	// ChannelUsername 字段说明待补充。
	ChannelUsername string
}

func (config GetChatMenuButtonConfig) method() string {
	return "getChatMenuButton"
}

func (config GetChatMenuButtonConfig) params() (Params, error) {
	params := make(Params)

	err := params.AddFirstValid("chat_id", config.ChatID, config.ChannelUsername)

	return params, err
}

type SetMyDefaultAdministratorRightsConfig struct {
	// Rights 可选。商业机器人的权利
	Rights ChatAdministratorRights
	// ForChannels 传递 True 以获得频道中机器人的默认管理员权限。否则，将返回机器人对组和超级群的默认管理员权限
	ForChannels bool
}

func (config SetMyDefaultAdministratorRightsConfig) method() string {
	return "setMyDefaultAdministratorRights"
}

func (config SetMyDefaultAdministratorRightsConfig) params() (Params, error) {
	params := make(Params)

	err := params.AddInterface("rights", config.Rights)
	params.AddBool("for_channels", config.ForChannels)

	return params, err
}

type GetMyDefaultAdministratorRightsConfig struct {
	// ForChannels 传递 True 以获得频道中机器人的默认管理员权限。否则，将返回机器人对组和超级群的默认管理员权限
	ForChannels bool
}

func (config GetMyDefaultAdministratorRightsConfig) method() string {
	return "getMyDefaultAdministratorRights"
}

func (config GetMyDefaultAdministratorRightsConfig) params() (Params, error) {
	params := make(Params)

	params.AddBool("for_channels", config.ForChannels)

	return params, nil
}

type ChatMemberTagConfig struct {
	chatID int64
	userID int64
	tag    string
}

func (config ChatMemberTagConfig) params() (Params, error) {
	params := make(Params)
	params.AddFirstValid("chat_id", config.chatID)
	params.AddNonZero64("user_id", config.userID)
	params.AddFirstValid("tag", config.tag)
	return params, nil
}

func (t ChatMemberTagConfig) method() string { return "setChatMemberTag" }

// 准备输入媒体参数评估单个输入媒体并确定它是否
// 需要修改才能成功上传。如果返回 nil，则
// value 不需要包含在参数中。否则会返回
// 与最初提供的类型相同。
//
// idx 用于计算文件字段名。如果你只有一个
// 文件，可以使用 0。对于主文件，其格式为“attach://file-%d”
// 媒体和缩略图“attach://file-%d-thumb”。
//
// 预计将与prepareInputMediaFile 结合使用。
func prepareInputMediaParam(inputMedia interface{}, idx int) interface{} {
	switch m := inputMedia.(type) {
	case InputMediaPhoto:
		if m.Media.NeedsUpload() {
			m.Media = fileAttach(fmt.Sprintf("attach://file-%d", idx))
		}

		return m
	case InputMediaVideo:
		if m.Media.NeedsUpload() {
			m.Media = fileAttach(fmt.Sprintf("attach://file-%d", idx))
		}

		if m.Thumb != nil && m.Thumb.NeedsUpload() {
			m.Thumb = fileAttach(fmt.Sprintf("attach://file-%d-thumb", idx))
		}

		return m
	case InputMediaAudio:
		if m.Media.NeedsUpload() {
			m.Media = fileAttach(fmt.Sprintf("attach://file-%d", idx))
		}

		if m.Thumb != nil && m.Thumb.NeedsUpload() {
			m.Thumb = fileAttach(fmt.Sprintf("attach://file-%d-thumb", idx))
		}

		return m
	case InputMediaDocument:
		if m.Media.NeedsUpload() {
			m.Media = fileAttach(fmt.Sprintf("attach://file-%d", idx))
		}

		if m.Thumb != nil && m.Thumb.NeedsUpload() {
			m.Thumb = fileAttach(fmt.Sprintf("attach://file-%d-thumb", idx))
		}

		return m
	}

	return nil
}

// prepareInputMediaFile 生成一个 RequestFile 数组来提供
// Fileable 的 files 方法。它返回一个数组，就像单个 InputMedia 可能具有的那样
// 多个文件，用于主要媒体和缩略图。
//
// idx 参数用于生成文件字段名称。它使用的名称
// “file-%d”表示主文件，“file-%d-thumb”表示缩略图。
//
// 预计与prepareInputMediaParam结合使用。
func prepareInputMediaFile(inputMedia interface{}, idx int) []RequestFile {
	files := []RequestFile{}

	switch m := inputMedia.(type) {
	case InputMediaPhoto:
		if m.Media.NeedsUpload() {
			files = append(files, RequestFile{
				Name: fmt.Sprintf("file-%d", idx),
				Data: m.Media,
			})
		}
	case InputMediaVideo:
		if m.Media.NeedsUpload() {
			files = append(files, RequestFile{
				Name: fmt.Sprintf("file-%d", idx),
				Data: m.Media,
			})
		}

		if m.Thumb != nil && m.Thumb.NeedsUpload() {
			files = append(files, RequestFile{
				Name: fmt.Sprintf("file-%d-thumb", idx),
				Data: m.Thumb,
			})
		}
	case InputMediaDocument:
		if m.Media.NeedsUpload() {
			files = append(files, RequestFile{
				Name: fmt.Sprintf("file-%d", idx),
				Data: m.Media,
			})
		}

		if m.Thumb != nil && m.Thumb.NeedsUpload() {
			files = append(files, RequestFile{
				Name: fmt.Sprintf("file-%d-thumb", idx),
				Data: m.Thumb,
			})
		}
	case InputMediaAudio:
		if m.Media.NeedsUpload() {
			files = append(files, RequestFile{
				Name: fmt.Sprintf("file-%d", idx),
				Data: m.Media,
			})
		}

		if m.Thumb != nil && m.Thumb.NeedsUpload() {
			files = append(files, RequestFile{
				Name: fmt.Sprintf("file-%d-thumb", idx),
				Data: m.Thumb,
			})
		}
	}

	return files
}

// inputMediaValue 返回 InputMedia 联合类型中的实际值，并将指针解引用为值类型，
// 以便复用 prepareInputMediaParam 和 prepareInputMediaFile。
func inputMediaValue(media InputMedia) interface{} {
	switch m := media.Value.(type) {
	case *InputMediaPhoto:
		if m != nil {
			return *m
		}
	case *InputMediaVideo:
		if m != nil {
			return *m
		}
	case *InputMediaAudio:
		if m != nil {
			return *m
		}
	case *InputMediaDocument:
		if m != nil {
			return *m
		}
	}
	return media.Value
}

// prepareInputMediaForParams 为每个项目调用prepareInputMediaParam
// 提供并返回一个具有正确请求参数的新数组。
//
// 预计文件将从关联函数获取数据，
// 准备输入媒体文件。
func prepareInputMediaForParams(inputMedia []interface{}) []interface{} {
	newMedia := make([]interface{}, len(inputMedia))
	copy(newMedia, inputMedia)

	for idx, media := range inputMedia {
		if param := prepareInputMediaParam(media, idx); param != nil {
			newMedia[idx] = param
		}
	}

	return newMedia
}

// prepareInputMediaForFiles 为每个项目调用prepareInputMediaFile
// 提供并返回一个新数组，其中包含请求的正确文件。
//
// 预计 params 将从关联函数获取数据，
// 准备输入媒体参数。
func prepareInputMediaForFiles(inputMedia []interface{}) []RequestFile {
	files := []RequestFile{}

	for idx, media := range inputMedia {
		if file := prepareInputMediaFile(media, idx); file != nil {
			files = append(files, file...)
		}
	}

	return files
}

// AnswerChatJoinRequestQueryConfig 是 answerChatJoinRequestQuery 的请求参数。使用此方法处理收到的聊天加入请求查询。成功则返回 True
type AnswerChatJoinRequestQueryConfig struct {
	// ChatJoinRequestQueryID 加入请求查询的唯一标识符
	ChatJoinRequestQueryID string
	// Result 查询的结果。必须是“批准”以允许用户加入聊天，“拒绝”以禁止用户加入聊天，或“排队”以将决定留给其他管理员；对应 JSON 协议字面量依次为 `approve`、`decline`、`queue`
	Result string
}

func (config AnswerChatJoinRequestQueryConfig) method() string { return "answerChatJoinRequestQuery" }

func (config AnswerChatJoinRequestQueryConfig) params() (Params, error) {
	params := make(Params)
	params["chat_join_request_query_id"] = config.ChatJoinRequestQueryID
	params["result"] = config.Result
	return params, nil
}

// AnswerWidgetQueryConfig 是 answerWidgetQuery 的请求参数。使用此方法回答来自小组件的查询。必须在 15 秒内回答查询。答复只会被发送查询的小组件收到，并且不会更改小组件的数据；请使用 editMessageWidgetData 或 editSharedWidgetData 更改数据。成功则返回 True
type AnswerWidgetQueryConfig struct {
	// WidgetQueryID 要回答的查询的唯一标识符
	WidgetQueryID string
	// Data 要返回给小组件的数据，0-1024 字节
	Data *string
}

func (config AnswerWidgetQueryConfig) method() string { return "answerWidgetQuery" }

func (config AnswerWidgetQueryConfig) params() (Params, error) {
	params := make(Params)
	params["widget_query_id"] = config.WidgetQueryID
	if config.Data != nil {
		params["data"] = *config.Data
	}
	return params, nil
}

// ApproveSuggestedPostConfig 是 approveSuggestedPost 的请求参数。使用此方法可以批准直接消息聊天中的建议帖子。机器人必须在相应频道聊天中拥有“can_post_messages”管理员权限。成功则返回 True
type ApproveSuggestedPostConfig struct {
	// ChatID 目标私信聊天的唯一标识符
	ChatID int64
	// MessageID 要批准的建议帖子消息的标识符
	MessageID int64
	// SendDate 预计发布帖子的时间点（Unix 时间戳）；如果创建建议帖子时已指定日期，则省略。如果指定，则该日期不得超过未来 2678400 秒（30 天）
	SendDate *int64
}

func (config ApproveSuggestedPostConfig) method() string { return "approveSuggestedPost" }

func (config ApproveSuggestedPostConfig) params() (Params, error) {
	params := make(Params)
	params["chat_id"] = strconv.FormatInt(config.ChatID, 10)
	params["message_id"] = strconv.FormatInt(config.MessageID, 10)
	if config.SendDate != nil {
		params["send_date"] = strconv.FormatInt(*config.SendDate, 10)
	}
	return params, nil
}

// CloseForumTopicConfig 是 closeForumTopic 的请求参数。使用此方法可以关闭论坛超级群聊中的开放主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限，除非它是主题的创建者。成功则返回 True
type CloseForumTopicConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// MessageThreadID 论坛主题的目标消息线程的唯一标识符
	MessageThreadID int64
}

func (config CloseForumTopicConfig) method() string { return "closeForumTopic" }

func (config CloseForumTopicConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["message_thread_id"] = strconv.FormatInt(config.MessageThreadID, 10)
	return params, nil
}

// CloseGeneralForumTopicConfig 是 closeGeneralForumTopic 的请求参数。使用此方法可以关闭论坛超级群聊中打开的“常规”主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。成功则返回 True
type CloseGeneralForumTopicConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
}

func (config CloseGeneralForumTopicConfig) method() string { return "closeGeneralForumTopic" }

func (config CloseGeneralForumTopicConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	return params, nil
}

// ConvertGiftToStarsConfig 是 convertGiftToStars 的请求参数。将给定的常规礼物转换为 Telegram Stars。需要 can_convert_gifts_to_stars 业务机器人权限。成功则返回 True
type ConvertGiftToStarsConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// OwnedGiftID 应转换为 Telegram Stars 的常规礼物的唯一标识符
	OwnedGiftID string
}

func (config ConvertGiftToStarsConfig) method() string { return "convertGiftToStars" }

func (config ConvertGiftToStarsConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["owned_gift_id"] = config.OwnedGiftID
	return params, nil
}

// CopyMessagesConfig 是 copyMessages 的请求参数。使用此方法复制任何类型的消息。如果无法找到或复制某些指定的消息，则会跳过它们。服务消息、付费媒体消息、赠品消息、赠品获奖者消息和发票消息无法复制。仅当机器人已知字段 Correct_option_ids 的值时，才可以复制测验投票。该方法类似于forwardMessages 方法，但复制的消息没有指向原始消息的链接。为复制的消息保留相册分组。成功后，将返回已发送消息的 MessageId 数组
type CopyMessagesConfig struct {
	// ChatID 目标聊天的唯一标识符或目标机器人、超级群或频道的用户名，格式为 @username
	ChatID ChatID
	// MessageThreadID 论坛目标消息线程（主题）的唯一标识符；仅适用于论坛超级群和机器人的私人聊天（仅启用论坛主题模式）
	MessageThreadID *int64
	// DirectMessagesTopicID 消息将发送到的直接消息主题的标识符；如果消息发送到直接消息聊天，则需要
	DirectMessagesTopicID *int64
	// FromChatID 发送原始消息的聊天的唯一标识符（或目标机器人、超级群或频道的用户名，格式为 @username）
	FromChatID ChatID
	// MessageIds 要复制的聊天 from_chat_id 中消息的 JSON 序列化列表，其中包含 1-100 个消息标识符。标识符必须按严格递增的顺序指定
	MessageIds []int64
	// DisableNotification 默默地发送消息。用户将收到无声音的通知
	DisableNotification *bool
	// ProtectContent 保护已发送消息的内容不被转发和保存
	ProtectContent *bool
	// RemoveCaption 传递 True 以复制不带标题的消息
	RemoveCaption *bool
}

func (config CopyMessagesConfig) method() string { return "copyMessages" }

func (config CopyMessagesConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if config.MessageThreadID != nil {
		params["message_thread_id"] = strconv.FormatInt(*config.MessageThreadID, 10)
	}
	if config.DirectMessagesTopicID != nil {
		params["direct_messages_topic_id"] = strconv.FormatInt(*config.DirectMessagesTopicID, 10)
	}
	if err := params.AddInterface("from_chat_id", config.FromChatID); err != nil {
		return params, err
	}
	if err := params.AddInterface("message_ids", config.MessageIds); err != nil {
		return params, err
	}
	if config.DisableNotification != nil {
		params["disable_notification"] = strconv.FormatBool(*config.DisableNotification)
	}
	if config.ProtectContent != nil {
		params["protect_content"] = strconv.FormatBool(*config.ProtectContent)
	}
	if config.RemoveCaption != nil {
		params["remove_caption"] = strconv.FormatBool(*config.RemoveCaption)
	}
	return params, nil
}

// CreateChatSubscriptionInviteLinkConfig 是 createChatSubscriptionInviteLink 的请求参数。使用此方法可为频道聊天创建订阅邀请链接。机器人必须具有 can_invite_users 管理员权限。可以使用 editChatSubscriptionInviteLink 方法编辑该链接，也可以使用 revokeChatInviteLink 方法撤销该链接。以 ChatInviteLink 对象的形式返回新的邀请链接
type CreateChatSubscriptionInviteLinkConfig struct {
	// ChatID 目标频道聊天的唯一标识符或目标频道的用户名，格式为 @username
	ChatID ChatID
	// Name 邀请链接名称； 0-32 个字符
	Name *string
	// SubscriptionPeriod 下次付款之前订阅将处于活动状态的秒数。目前，它必须始终为 2592000（30 天）
	SubscriptionPeriod int64
	// SubscriptionPrice 用户在初始和每个后续订阅期后必须支付的 Telegram Stars 金额才能成为聊天成员； 1-10000
	SubscriptionPrice int64
}

func (config CreateChatSubscriptionInviteLinkConfig) method() string {
	return "createChatSubscriptionInviteLink"
}

func (config CreateChatSubscriptionInviteLinkConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if config.Name != nil {
		params["name"] = *config.Name
	}
	params["subscription_period"] = strconv.FormatInt(config.SubscriptionPeriod, 10)
	params["subscription_price"] = strconv.FormatInt(config.SubscriptionPrice, 10)
	return params, nil
}

// CreateForumTopicConfig 是 createForumTopic 的请求参数。使用此方法可以在论坛超级群聊或与用户的私人聊天中创建主题。在超级群聊天的情况下，机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。以 ForumTopic 对象的形式返回有关已创建主题的信息
type CreateForumTopicConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// Name 主题名称，1-128个字符
	Name string
	// IconColor RGB 格式的主题图标颜色。目前，必须是 7322096 (0x6FB9F0)、16766590 (0xFFD67E)、13338331 (0xCB86DB)、9367192 (0x8EEE98)、16749490 (0xFF93B2) 或 16478047 之一（0xFB6F5F）
	IconColor *int64
	// IconCustomEmojiID 显示为主题图标的自定义表情符号的唯一标识符。使用 getForumTopicIconStickers 获取所有允许的自定义表情符号标识符
	IconCustomEmojiID *string
}

func (config CreateForumTopicConfig) method() string { return "createForumTopic" }

func (config CreateForumTopicConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["name"] = config.Name
	if config.IconColor != nil {
		params["icon_color"] = strconv.FormatInt(*config.IconColor, 10)
	}
	if config.IconCustomEmojiID != nil {
		params["icon_custom_emoji_id"] = *config.IconCustomEmojiID
	}
	return params, nil
}

// CreateInvoiceLinkConfig 是 createInvoiceLink 的请求参数。使用此方法可以创建发票链接。成功时以字符串形式返回创建的发票链接
type CreateInvoiceLinkConfig struct {
	// BusinessConnectionID 将代表其创建链接的业务连接的唯一标识符。仅适用于 Telegram Stars 付款
	BusinessConnectionID *string
	// Title 产品名称，1-32个字符
	Title string
	// Description 产品描述，1-255 个字符
	Description string
	// Payload 机器人定义的发票有效负载，1-128 字节。这不会向用户显示，请将其用于您的内部流程
	Payload string
	// ProviderToken 支付提供商令牌，通过@BotFather获得。在 Telegram Stars 中传递一个空字符串用于付款
	ProviderToken *string
	// Currency 三字母 ISO 4217 货币代码，请参阅有关货币的更多信息。通过“XTR”在 Telegram Stars 中付款
	Currency string
	// Prices 价格细分，JSON 序列化的组件列表（例如产品价格、税费、折扣、送货成本、送货税、奖金等）。必须仅包含一项用于 Telegram Stars 付款的项目
	Prices []LabeledPrice
	// SubscriptionPeriod 下次付款之前订阅将处于活动状态的秒数。如果使用该参数，货币必须设置为“XTR”（Telegram Stars）。目前，如果指定，它必须始终为 2592000（30 天）。对于给定机器人，任意数量的订阅可以同时处于活动状态，包括来自同一用户的多个并发订阅。订阅价格不得超过 10000 Telegram Stars
	SubscriptionPeriod *int64
	// MaxTipAmount 以货币最小单位（整数，非浮点/双精度）表示的小费的最大接受金额。例如，对于 1.45 美元的最大小费，请通过 max_tip_amount = 145。请参阅currency.json 中的 exp 参数，它显示每种货币小数点后的位数（大多数货币为 2）。默认为 0。不支持 Telegram Stars 中的付款
	MaxTipAmount *int64
	// SuggestedTipAmounts JSON 序列化的建议金额数组，以货币的最小单位（整数，不是浮点/双精度）表示。最多可以指定 4 个建议小费金额。建议的小费金额必须为正数，按严格递增的顺序传递，并且不得超过 max_tip_amount
	SuggestedTipAmounts *[]int64
	// ProviderData 有关发票的 JSON 序列化数据，将与支付提供商共享。支付提供商应提供必填字段的详细说明
	ProviderData *string
	// PhotoURL 发票的产品照片的 URL。可以是商品照片或服务的营销图像
	PhotoURL *string
	// PhotoSize 照片大小（以字节为单位）
	PhotoSize *int64
	// PhotoWidth 照片宽度
	PhotoWidth *int64
	// PhotoHeight 照片高度
	PhotoHeight *int64
	// NeedName 如果您需要用户的全名才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedName *bool
	// NeedPhoneNumber 如果您需要用户的电话号码才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedPhoneNumber *bool
	// NeedEmail 如果您需要用户的电子邮件地址才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedEmail *bool
	// NeedShippingAddress 如果您需要用户的送货地址才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedShippingAddress *bool
	// SendPhoneNumberToProvider 如果应将用户的电话号码发送给提供商，则传递 True。 Telegram Stars 中的付款被忽略
	SendPhoneNumberToProvider *bool
	// SendEmailToProvider 如果应将用户的电子邮件地址发送给提供商，则传递 True。 Telegram Stars 中的付款被忽略
	SendEmailToProvider *bool
	// IsFlexible 如果最终价格取决于运输方式，则为 True。 Telegram Stars 中的付款被忽略
	IsFlexible *bool
}

func (config CreateInvoiceLinkConfig) method() string { return "createInvoiceLink" }

func (config CreateInvoiceLinkConfig) params() (Params, error) {
	params := make(Params)
	if config.BusinessConnectionID != nil {
		params["business_connection_id"] = *config.BusinessConnectionID
	}
	params["title"] = config.Title
	params["description"] = config.Description
	params["payload"] = config.Payload
	if config.ProviderToken != nil {
		params["provider_token"] = *config.ProviderToken
	}
	params["currency"] = config.Currency
	if err := params.AddInterface("prices", config.Prices); err != nil {
		return params, err
	}
	if config.SubscriptionPeriod != nil {
		params["subscription_period"] = strconv.FormatInt(*config.SubscriptionPeriod, 10)
	}
	if config.MaxTipAmount != nil {
		params["max_tip_amount"] = strconv.FormatInt(*config.MaxTipAmount, 10)
	}
	if config.SuggestedTipAmounts != nil {
		if err := params.AddInterface("suggested_tip_amounts", config.SuggestedTipAmounts); err != nil {
			return params, err
		}
	}
	if config.ProviderData != nil {
		params["provider_data"] = *config.ProviderData
	}
	if config.PhotoURL != nil {
		params["photo_url"] = *config.PhotoURL
	}
	if config.PhotoSize != nil {
		params["photo_size"] = strconv.FormatInt(*config.PhotoSize, 10)
	}
	if config.PhotoWidth != nil {
		params["photo_width"] = strconv.FormatInt(*config.PhotoWidth, 10)
	}
	if config.PhotoHeight != nil {
		params["photo_height"] = strconv.FormatInt(*config.PhotoHeight, 10)
	}
	if config.NeedName != nil {
		params["need_name"] = strconv.FormatBool(*config.NeedName)
	}
	if config.NeedPhoneNumber != nil {
		params["need_phone_number"] = strconv.FormatBool(*config.NeedPhoneNumber)
	}
	if config.NeedEmail != nil {
		params["need_email"] = strconv.FormatBool(*config.NeedEmail)
	}
	if config.NeedShippingAddress != nil {
		params["need_shipping_address"] = strconv.FormatBool(*config.NeedShippingAddress)
	}
	if config.SendPhoneNumberToProvider != nil {
		params["send_phone_number_to_provider"] = strconv.FormatBool(*config.SendPhoneNumberToProvider)
	}
	if config.SendEmailToProvider != nil {
		params["send_email_to_provider"] = strconv.FormatBool(*config.SendEmailToProvider)
	}
	if config.IsFlexible != nil {
		params["is_flexible"] = strconv.FormatBool(*config.IsFlexible)
	}
	return params, nil
}

// DeclineSuggestedPostConfig 是 declineSuggestedPost 的请求参数。使用此方法可以拒绝直接消息聊天中的建议帖子。机器人必须在相应频道聊天中拥有“can_manage_direct_messages”管理员权限。成功则返回 True
type DeclineSuggestedPostConfig struct {
	// ChatID 目标私信聊天的唯一标识符
	ChatID int64
	// MessageID 建议拒绝的帖子消息的标识符
	MessageID int64
	// Comment 对建议帖子的创建者的评论； 0-128 个字符
	Comment *string
}

func (config DeclineSuggestedPostConfig) method() string { return "declineSuggestedPost" }

func (config DeclineSuggestedPostConfig) params() (Params, error) {
	params := make(Params)
	params["chat_id"] = strconv.FormatInt(config.ChatID, 10)
	params["message_id"] = strconv.FormatInt(config.MessageID, 10)
	if config.Comment != nil {
		params["comment"] = *config.Comment
	}
	return params, nil
}

// DeleteAllMessageReactionsConfig 是 deleteAllMessageReactions 的请求参数。使用此方法可删除给定用户或聊天添加的群组或超级群组聊天中最多 10000 个最近的反应。机器人必须在聊天中拥有“can_delete_messages”管理员权限。成功则返回 True
type DeleteAllMessageReactionsConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// UserID 如果反应是由用户添加的，则其反应将被删除的用户的标识符
	UserID *int64
	// ActorChatID 如果反应是由聊天添加的，则其反应将被删除的聊天的标识符
	ActorChatID *int64
}

func (config DeleteAllMessageReactionsConfig) method() string { return "deleteAllMessageReactions" }

func (config DeleteAllMessageReactionsConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if config.UserID != nil {
		params["user_id"] = strconv.FormatInt(*config.UserID, 10)
	}
	if config.ActorChatID != nil {
		params["actor_chat_id"] = strconv.FormatInt(*config.ActorChatID, 10)
	}
	return params, nil
}

// DeleteBusinessAccountGiftConfig 是 deleteBusinessAccountGift 的请求参数。删除托管企业帐户拥有的普通礼物，且不会因此获得 Telegram Stars。需要 can_convert_gifts_to_stars 业务机器人权限。只有不限量（Gift 的 total_count 字段被省略）且未退款的礼物才能删除。成功则返回 True
type DeleteBusinessAccountGiftConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// OwnedGiftID 应删除的普通礼物的唯一标识符
	OwnedGiftID string
}

func (config DeleteBusinessAccountGiftConfig) method() string { return "deleteBusinessAccountGift" }

func (config DeleteBusinessAccountGiftConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["owned_gift_id"] = config.OwnedGiftID
	return params, nil
}

// DeleteBusinessMessagesConfig 是 deleteBusinessMessages 的请求参数。代表企业帐户删除消息。需要 can_delete_sent_messages 业务机器人权限来删除机器人本身发送的消息，或者需要 can_delete_all_messages 业务机器人权限来删除任何消息。成功则返回 True
type DeleteBusinessMessagesConfig struct {
	// BusinessConnectionID 代表其删除消息的业务连接的唯一标识符
	BusinessConnectionID string
	// MessageIds 要删除的消息的 1-100 个标识符的 JSON 序列化列表。所有消息必须来自同一聊天。有关可删除消息的限制，请参阅deleteMessage
	MessageIds []int64
}

func (config DeleteBusinessMessagesConfig) method() string { return "deleteBusinessMessages" }

func (config DeleteBusinessMessagesConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	if err := params.AddInterface("message_ids", config.MessageIds); err != nil {
		return params, err
	}
	return params, nil
}

// DeleteEphemeralMessageConfig 是 deleteEphemeralMessage 的请求参数。使用此方法删除临时消息。请注意，不保证用户会收到消息删除事件，尤其是在离线状态下。成功则返回 True
type DeleteEphemeralMessageConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// ReceiverUserID 接收消息的用户的标识符
	ReceiverUserID int64
	// EphemeralMessageID 要删除的临时消息的标识符
	EphemeralMessageID int64
}

func (config DeleteEphemeralMessageConfig) method() string { return "deleteEphemeralMessage" }

func (config DeleteEphemeralMessageConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["receiver_user_id"] = strconv.FormatInt(config.ReceiverUserID, 10)
	params["ephemeral_message_id"] = strconv.FormatInt(config.EphemeralMessageID, 10)
	return params, nil
}

// DeleteForumTopicConfig 是 deleteForumTopic 的请求参数。使用此方法可以删除论坛主题及其在论坛超级群聊或与用户的私人聊天中的所有消息。在超级群聊天的情况下，机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_delete_messages 管理员权限。成功则返回 True
type DeleteForumTopicConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// MessageThreadID 论坛主题的目标消息线程的唯一标识符
	MessageThreadID int64
}

func (config DeleteForumTopicConfig) method() string { return "deleteForumTopic" }

func (config DeleteForumTopicConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["message_thread_id"] = strconv.FormatInt(config.MessageThreadID, 10)
	return params, nil
}

// DeleteMessageReactionConfig 是 deleteMessageReaction 的请求参数。使用此方法可删除群聊或超级群聊中消息的反应。机器人必须在聊天中拥有“can_delete_messages”管理员权限。成功则返回 True
type DeleteMessageReactionConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// MessageID 目标消息的标识符
	MessageID int64
	// UserID 如果反应是由用户添加的，则其反应将被删除的用户的标识符
	UserID *int64
	// ActorChatID 如果反应是由聊天添加的，则其反应将被删除的聊天的标识符
	ActorChatID *int64
}

func (config DeleteMessageReactionConfig) method() string { return "deleteMessageReaction" }

func (config DeleteMessageReactionConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["message_id"] = strconv.FormatInt(config.MessageID, 10)
	if config.UserID != nil {
		params["user_id"] = strconv.FormatInt(*config.UserID, 10)
	}
	if config.ActorChatID != nil {
		params["actor_chat_id"] = strconv.FormatInt(*config.ActorChatID, 10)
	}
	return params, nil
}

// DeleteMessagesConfig 是 deleteMessages 的请求参数。使用此方法可以同时删除多条消息。如果找不到某些指定的消息，则会跳过它们。成功则返回 True
type DeleteMessagesConfig struct {
	// ChatID 目标聊天的唯一标识符或目标机器人、超级群或频道的用户名，格式为 @username
	ChatID ChatID
	// MessageIds 要删除的消息的 1-100 个标识符的 JSON 序列化列表。有关可删除消息的限制，请参阅deleteMessage
	MessageIds []int64
}

func (config DeleteMessagesConfig) method() string { return "deleteMessages" }

func (config DeleteMessagesConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if err := params.AddInterface("message_ids", config.MessageIds); err != nil {
		return params, err
	}
	return params, nil
}

// DeleteStickerSetConfig 是 deleteStickerSet 的请求参数。使用此方法可以删除机器人创建的贴纸集。成功则返回 True
type DeleteStickerSetConfig struct {
	// Name 贴纸组名称
	Name string
}

func (config DeleteStickerSetConfig) method() string { return "deleteStickerSet" }

func (config DeleteStickerSetConfig) params() (Params, error) {
	params := make(Params)
	params["name"] = config.Name
	return params, nil
}

// DeleteStoryConfig 是 deleteStory 的请求参数。删除机器人之前代表托管企业帐户发布的故事。需要 can_manage_stories 业务机器人权限。成功则返回 True
type DeleteStoryConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// StoryID 要删除的故事的唯一标识符
	StoryID int64
}

func (config DeleteStoryConfig) method() string { return "deleteStory" }

func (config DeleteStoryConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["story_id"] = strconv.FormatInt(config.StoryID, 10)
	return params, nil
}

// EditChatSubscriptionInviteLinkConfig 是 editChatSubscriptionInviteLink 的请求参数。使用此方法可以编辑机器人创建的订阅邀请链接。机器人必须具有 can_invite_users 管理员权限。将编辑后的邀请链接作为 ChatInviteLink 对象返回
type EditChatSubscriptionInviteLinkConfig struct {
	// ChatID 目标聊天的唯一标识符或目标频道的用户名，格式为 @username
	ChatID ChatID
	// InviteLink 要编辑的邀请链接
	InviteLink string
	// Name 邀请链接名称； 0-32 个字符
	Name *string
}

func (config EditChatSubscriptionInviteLinkConfig) method() string {
	return "editChatSubscriptionInviteLink"
}

func (config EditChatSubscriptionInviteLinkConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["invite_link"] = config.InviteLink
	if config.Name != nil {
		params["name"] = *config.Name
	}
	return params, nil
}

// EditEphemeralMessageCaptionConfig 是 editEphemeralMessageCaption 的请求参数。使用此方法可以编辑临时消息的标题。请注意，不保证用户会收到消息编辑事件，尤其是在离线状态下。成功时，返回 True
type EditEphemeralMessageCaptionConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// ReceiverUserID 接收消息的用户的标识符
	ReceiverUserID int64
	// EphemeralMessageID 要编辑的临时消息的标识符
	EphemeralMessageID int64
	// Caption 消息的新标题，实体解析后0-1024个字符
	Caption *string
	// ParseMode 解析消息标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string
	// CaptionEntities 出现在标题中的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities *[]MessageEntity
	// ShowCaptionAboveMedia 如果标题必须显示在消息媒体上方，则传递 True。仅支持动画、实时照片、照片和视频消息
	ShowCaptionAboveMedia *bool
	// ReplyMarkup 内联键盘的 JSON 序列化对象
	ReplyMarkup *InlineKeyboardMarkup
}

func (config EditEphemeralMessageCaptionConfig) method() string { return "editEphemeralMessageCaption" }

func (config EditEphemeralMessageCaptionConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["receiver_user_id"] = strconv.FormatInt(config.ReceiverUserID, 10)
	params["ephemeral_message_id"] = strconv.FormatInt(config.EphemeralMessageID, 10)
	if config.Caption != nil {
		params["caption"] = *config.Caption
	}
	if config.ParseMode != nil {
		params["parse_mode"] = *config.ParseMode
	}
	if config.CaptionEntities != nil {
		if err := params.AddInterface("caption_entities", config.CaptionEntities); err != nil {
			return params, err
		}
	}
	if config.ShowCaptionAboveMedia != nil {
		params["show_caption_above_media"] = strconv.FormatBool(*config.ShowCaptionAboveMedia)
	}
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

// EditEphemeralMessageMediaConfig 是 editEphemeralMessageMedia 的请求参数。使用此方法可以编辑临时消息的媒体。请注意，不保证用户会收到消息编辑事件，尤其是在离线状态下。成功时，返回 True
type EditEphemeralMessageMediaConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// ReceiverUserID 接收消息的用户的标识符
	ReceiverUserID int64
	// EphemeralMessageID 要编辑的临时消息的标识符
	EphemeralMessageID int64
	// Media 消息的新媒体内容的 JSON 序列化对象。可以上传新文件：媒体中的待上传文件会通过 multipart/form-data 一并发送
	Media InputMedia
	// ReplyMarkup 内联键盘的 JSON 序列化对象
	ReplyMarkup *InlineKeyboardMarkup
}

func (config EditEphemeralMessageMediaConfig) method() string { return "editEphemeralMessageMedia" }

func (config EditEphemeralMessageMediaConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["receiver_user_id"] = strconv.FormatInt(config.ReceiverUserID, 10)
	params["ephemeral_message_id"] = strconv.FormatInt(config.EphemeralMessageID, 10)
	media := config.Media
	if prepared := prepareInputMediaParam(inputMediaValue(config.Media), 0); prepared != nil {
		media = InputMedia{Value: prepared}
	}
	if err := params.AddInterface("media", media); err != nil {
		return params, err
	}
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

func (config EditEphemeralMessageMediaConfig) files() []RequestFile {
	return prepareInputMediaFile(inputMediaValue(config.Media), 0)
}

// EditEphemeralMessageReplyMarkupConfig 是 editEphemeralMessageReplyMarkup 的请求参数。使用此方法仅编辑临时消息的回复标记。请注意，不保证用户会收到消息编辑事件，尤其是在离线状态下。成功时，返回 True
type EditEphemeralMessageReplyMarkupConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// ReceiverUserID 接收消息的用户的标识符
	ReceiverUserID int64
	// EphemeralMessageID 要编辑的临时消息的标识符
	EphemeralMessageID int64
	// ReplyMarkup 内联键盘的 JSON 序列化对象
	ReplyMarkup *InlineKeyboardMarkup
}

func (config EditEphemeralMessageReplyMarkupConfig) method() string {
	return "editEphemeralMessageReplyMarkup"
}

func (config EditEphemeralMessageReplyMarkupConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["receiver_user_id"] = strconv.FormatInt(config.ReceiverUserID, 10)
	params["ephemeral_message_id"] = strconv.FormatInt(config.EphemeralMessageID, 10)
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

// EditEphemeralMessageTextConfig 是 editEphemeralMessageText 的请求参数。使用此方法编辑临时文本消息。请注意，不能保证用户会收到消息编辑事件，尤其是在其离线时。成功后返回 true
type EditEphemeralMessageTextConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// ReceiverUserID 接收消息的用户的标识符
	ReceiverUserID int64
	// EphemeralMessageID 要编辑的临时消息的标识符
	EphemeralMessageID int64
	// Text 消息的新文本，实体解析后1-4096个字符；如果未指定 rich_message 则必填。为空时不发送
	Text string
	// ParseMode 解析消息文本中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string
	// Entities 出现在消息文本中的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	Entities *[]MessageEntity
	// RichMessage 消息的新富内容；如果未指定 text 则必填
	RichMessage *InputRichMessage
	// LinkPreviewOptions 消息的链接预览生成选项
	LinkPreviewOptions *LinkPreviewOptions
	// ReplyMarkup 内联键盘的 JSON 序列化对象
	ReplyMarkup *InlineKeyboardMarkup
}

func (config EditEphemeralMessageTextConfig) method() string { return "editEphemeralMessageText" }

func (config EditEphemeralMessageTextConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["receiver_user_id"] = strconv.FormatInt(config.ReceiverUserID, 10)
	params["ephemeral_message_id"] = strconv.FormatInt(config.EphemeralMessageID, 10)
	if config.Text != "" {
		params["text"] = config.Text
	}
	if config.ParseMode != nil {
		params["parse_mode"] = *config.ParseMode
	}
	if config.Entities != nil {
		if err := params.AddInterface("entities", config.Entities); err != nil {
			return params, err
		}
	}
	if config.RichMessage != nil {
		if err := params.AddInterface("rich_message", config.RichMessage); err != nil {
			return params, err
		}
	}
	if config.LinkPreviewOptions != nil {
		if err := params.AddInterface("link_preview_options", config.LinkPreviewOptions); err != nil {
			return params, err
		}
	}
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

// EditForumTopicConfig 是 editForumTopic 的请求参数。使用此方法可以编辑论坛超级群聊或与用户的私人聊天中主题的名称和图标。在超级群聊天的情况下，机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限，除非它是主题的创建者。成功则返回 True
type EditForumTopicConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// MessageThreadID 论坛主题的目标消息线程的唯一标识符
	MessageThreadID int64
	// Name 新主题名称，0-128 个字符。如果未指定或为空，则将保留主题的当前名称
	Name *string
	// IconCustomEmojiID 显示为主题图标的自定义表情符号的新唯一标识符。使用 getForumTopicIconStickers 获取所有允许的自定义表情符号标识符。传递一个空字符串以删除图标。如果未指定，将保留当前图标
	IconCustomEmojiID *string
}

func (config EditForumTopicConfig) method() string { return "editForumTopic" }

func (config EditForumTopicConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["message_thread_id"] = strconv.FormatInt(config.MessageThreadID, 10)
	if config.Name != nil {
		params["name"] = *config.Name
	}
	if config.IconCustomEmojiID != nil {
		params["icon_custom_emoji_id"] = *config.IconCustomEmojiID
	}
	return params, nil
}

// EditGeneralForumTopicConfig 是 editGeneralForumTopic 的请求参数。使用此方法可以编辑论坛超级群聊中“常规”主题的名称。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。成功则返回 True
type EditGeneralForumTopicConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// Name 新主题名称，1-128个字符
	Name string
}

func (config EditGeneralForumTopicConfig) method() string { return "editGeneralForumTopic" }

func (config EditGeneralForumTopicConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["name"] = config.Name
	return params, nil
}

// EditMessageChecklistConfig 是 editMessageChecklist 的请求参数。使用此方法代表连接的企业帐户编辑清单。成功后，将返回编辑后的消息
type EditMessageChecklistConfig struct {
	// BusinessConnectionID 将代表其发送消息的业务连接的唯一标识符
	BusinessConnectionID string
	// ChatID 目标聊天的唯一标识符或目标机器人的用户名，格式为 @username
	ChatID ChatID
	// MessageID 目标消息的唯一标识符
	MessageID int64
	// Checklist 新清单的 JSON 序列化对象
	Checklist InputChecklist
	// ReplyMarkup 消息的新内联键盘的 JSON 序列化对象
	ReplyMarkup *InlineKeyboardMarkup
}

func (config EditMessageChecklistConfig) method() string { return "editMessageChecklist" }

func (config EditMessageChecklistConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["message_id"] = strconv.FormatInt(config.MessageID, 10)
	if err := params.AddInterface("checklist", config.Checklist); err != nil {
		return params, err
	}
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

// EditMessageWidgetDataConfig 是 editMessageWidgetData 的请求参数。使用此方法编辑机器人发送或通过机器人发送（对于内联机器人）的消息中小组件的数据。共享小组件的公共数据每秒最多只能更改一次。成功则返回 True
type EditMessageWidgetDataConfig struct {
	// ChatID 如果未指定 inline_message_id，则为必需。目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID *ChatID
	// MessageID 如果未指定 inline_message_id，则为必需。带有小组件的消息的标识符
	MessageID *int64
	// InlineMessageID 如果未指定 chat_id 和 message_id，则为必需。内联消息的标识符
	InlineMessageID *string
	// PublicData 小组件新的公共数据，0-1024 字节；传递空字符串以删除公共数据。如果省略，则公共数据保持不变
	PublicData *string
	// ChatData 小组件中特定于该消息的新数据，0-1024 字节；传递空字符串以删除数据。如果省略，则数据保持不变
	ChatData *string
}

func (config EditMessageWidgetDataConfig) method() string { return "editMessageWidgetData" }

func (config EditMessageWidgetDataConfig) params() (Params, error) {
	params := make(Params)
	if config.ChatID != nil {
		if err := params.AddInterface("chat_id", config.ChatID); err != nil {
			return params, err
		}
	}
	if config.MessageID != nil {
		params["message_id"] = strconv.FormatInt(*config.MessageID, 10)
	}
	if config.InlineMessageID != nil {
		params["inline_message_id"] = *config.InlineMessageID
	}
	if config.PublicData != nil {
		params["public_data"] = *config.PublicData
	}
	if config.ChatData != nil {
		params["chat_data"] = *config.ChatData
	}
	return params, nil
}

// EditSharedWidgetDataConfig 是 editSharedWidgetData 的请求参数。使用此方法编辑机器人创建的共享小组件的公共数据。共享小组件每秒最多只能编辑一次。成功则返回 True
type EditSharedWidgetDataConfig struct {
	// WidgetID 共享小组件的唯一标识符
	WidgetID string
	// PublicData 小组件新的公共数据，0-1024 字节；传递空字符串以删除公共数据
	PublicData string
	// CacheTime 小组件公共数据在客户端可缓存的最长时间（秒）；5-3600。如果省略，则保留当前值，默认为 30
	CacheTime *int64
}

func (config EditSharedWidgetDataConfig) method() string { return "editSharedWidgetData" }

func (config EditSharedWidgetDataConfig) params() (Params, error) {
	params := make(Params)
	params["widget_id"] = config.WidgetID
	params["public_data"] = config.PublicData
	if config.CacheTime != nil {
		params["cache_time"] = strconv.FormatInt(*config.CacheTime, 10)
	}
	return params, nil
}

// EditStoryConfig 是 editStory 的请求参数。编辑机器人之前代表托管企业帐户发布的故事。需要 can_manage_stories 业务机器人权限。返回成功的故事
type EditStoryConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// StoryID 要编辑的故事的唯一标识符
	StoryID int64
	// Content 故事内容
	Content InputStoryContent
	// Caption 故事标题，实体解析后0-2048个字符
	Caption *string
	// ParseMode 解析故事标题中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string
	// CaptionEntities 出现在标题中的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities *[]MessageEntity
	// Areas 要在故事中显示的可点击区域的 JSON 序列化列表
	Areas *[]StoryArea
}

func (config EditStoryConfig) method() string { return "editStory" }

func (config EditStoryConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["story_id"] = strconv.FormatInt(config.StoryID, 10)
	if err := params.AddInterface("content", config.Content); err != nil {
		return params, err
	}
	if config.Caption != nil {
		params["caption"] = *config.Caption
	}
	if config.ParseMode != nil {
		params["parse_mode"] = *config.ParseMode
	}
	if config.CaptionEntities != nil {
		if err := params.AddInterface("caption_entities", config.CaptionEntities); err != nil {
			return params, err
		}
	}
	if config.Areas != nil {
		if err := params.AddInterface("areas", config.Areas); err != nil {
			return params, err
		}
	}
	return params, nil
}

// EditUserStarSubscriptionConfig 是 editUserStarSubscription 的请求参数。允许机器人取消或重新启用 Telegram Stars 中付费订阅的延期。成功则返回 True
type EditUserStarSubscriptionConfig struct {
	// UserID 将编辑其订阅的用户的标识符
	UserID int64
	// TelegramPaymentChargeID 订阅的 Telegram 付款标识符
	TelegramPaymentChargeID string
	// IsCanceled 通过 True 取消用户订阅的延期；订阅必须在当前订阅期结束前有效。传递 False 以允许用户重新启用之前被机器人取消的订阅
	IsCanceled bool
}

func (config EditUserStarSubscriptionConfig) method() string { return "editUserStarSubscription" }

func (config EditUserStarSubscriptionConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	params["telegram_payment_charge_id"] = config.TelegramPaymentChargeID
	params["is_canceled"] = strconv.FormatBool(config.IsCanceled)
	return params, nil
}

// ForwardMessagesConfig 是 forwardMessages 的请求参数。使用此方法转发任何类型的多条消息。如果无法找到或转发某些指定的消息，则会跳过这些消息。无法转发服务消息和包含受保护内容的消息。为转发的消息保留相册分组。成功后，将返回已发送消息的 MessageId 数组
type ForwardMessagesConfig struct {
	// ChatID 目标聊天的唯一标识符或目标机器人、超级群或频道的用户名，格式为 @username
	ChatID ChatID
	// MessageThreadID 论坛目标消息线程（主题）的唯一标识符；仅适用于论坛超级群和机器人的私人聊天（仅启用论坛主题模式）
	MessageThreadID *int64
	// DirectMessagesTopicID 消息将转发到的直接消息主题的标识符；如果消息转发到直接消息聊天，则需要
	DirectMessagesTopicID *int64
	// FromChatID 发送原始消息的聊天的唯一标识符（或目标机器人、超级群或频道的用户名，格式为 @username）
	FromChatID ChatID
	// MessageIds 要转发的聊天 from_chat_id 中消息的 JSON 序列化列表，其中包含 1-100 个消息标识符。标识符必须按严格递增的顺序指定
	MessageIds []int64
	// DisableNotification 默默地发送消息。用户将收到无声音的通知
	DisableNotification *bool
	// ProtectContent 保护转发消息的内容不被转发和保存
	ProtectContent *bool
}

func (config ForwardMessagesConfig) method() string { return "forwardMessages" }

func (config ForwardMessagesConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if config.MessageThreadID != nil {
		params["message_thread_id"] = strconv.FormatInt(*config.MessageThreadID, 10)
	}
	if config.DirectMessagesTopicID != nil {
		params["direct_messages_topic_id"] = strconv.FormatInt(*config.DirectMessagesTopicID, 10)
	}
	if err := params.AddInterface("from_chat_id", config.FromChatID); err != nil {
		return params, err
	}
	if err := params.AddInterface("message_ids", config.MessageIds); err != nil {
		return params, err
	}
	if config.DisableNotification != nil {
		params["disable_notification"] = strconv.FormatBool(*config.DisableNotification)
	}
	if config.ProtectContent != nil {
		params["protect_content"] = strconv.FormatBool(*config.ProtectContent)
	}
	return params, nil
}

// GetAvailableGiftsConfig 是 getAvailableGifts 的请求参数。返回机器人可以发送给用户和频道聊天的礼物列表。不需要参数。返回 Gifts 对象
type GetAvailableGiftsConfig struct {
}

func (config GetAvailableGiftsConfig) method() string { return "getAvailableGifts" }

func (config GetAvailableGiftsConfig) params() (Params, error) {
	params := make(Params)
	return params, nil
}

// GetBusinessAccountGiftsConfig 是 getBusinessAccountGifts 的请求参数。返回托管企业帐户收到和拥有的礼物。需要 can_view_gifts_and_stars 业务机器人权限。成功时返回 OwnedGifts
type GetBusinessAccountGiftsConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// ExcludeUnsaved 传递 True 以排除未保存到帐户个人资料页面的礼物
	ExcludeUnsaved *bool
	// ExcludeSaved 传递 True 以排除保存到帐户个人资料页面的礼物
	ExcludeSaved *bool
	// ExcludeUnlimited 通过 True 以排除可以无限次购买的礼物
	ExcludeUnlimited *bool
	// ExcludeLimitedUpgradable 通过 True 排除可购买有限次数且可升级为独特的礼物
	ExcludeLimitedUpgradable *bool
	// ExcludeLimitedNonUpgradable 通过 True 以排除可购买有限次数且无法升级为独特的礼物
	ExcludeLimitedNonUpgradable *bool
	// ExcludeUnique 通过 True 以排除独特的礼物
	ExcludeUnique *bool
	// ExcludeFromBlockchain 通过 True 以排除从 TON 区块链分配且无法在 Telegram 中转售或转让的礼物
	ExcludeFromBlockchain *bool
	// SortByPrice 传递 True 可按礼品价格而不是发送日期对结果进行排序。排序在分页之前应用
	SortByPrice *bool
	// Offset 从前一个请求接收到的要返回的第一个条目的偏移量；使用空字符串获取第一块结果
	Offset *string
	// Limit 退回礼品的最大数量； 1-100。默认为 100
	Limit *int64
}

func (config GetBusinessAccountGiftsConfig) method() string { return "getBusinessAccountGifts" }

func (config GetBusinessAccountGiftsConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	if config.ExcludeUnsaved != nil {
		params["exclude_unsaved"] = strconv.FormatBool(*config.ExcludeUnsaved)
	}
	if config.ExcludeSaved != nil {
		params["exclude_saved"] = strconv.FormatBool(*config.ExcludeSaved)
	}
	if config.ExcludeUnlimited != nil {
		params["exclude_unlimited"] = strconv.FormatBool(*config.ExcludeUnlimited)
	}
	if config.ExcludeLimitedUpgradable != nil {
		params["exclude_limited_upgradable"] = strconv.FormatBool(*config.ExcludeLimitedUpgradable)
	}
	if config.ExcludeLimitedNonUpgradable != nil {
		params["exclude_limited_non_upgradable"] = strconv.FormatBool(*config.ExcludeLimitedNonUpgradable)
	}
	if config.ExcludeUnique != nil {
		params["exclude_unique"] = strconv.FormatBool(*config.ExcludeUnique)
	}
	if config.ExcludeFromBlockchain != nil {
		params["exclude_from_blockchain"] = strconv.FormatBool(*config.ExcludeFromBlockchain)
	}
	if config.SortByPrice != nil {
		params["sort_by_price"] = strconv.FormatBool(*config.SortByPrice)
	}
	if config.Offset != nil {
		params["offset"] = *config.Offset
	}
	if config.Limit != nil {
		params["limit"] = strconv.FormatInt(*config.Limit, 10)
	}
	return params, nil
}

// GetBusinessAccountStarBalanceConfig 是 getBusinessAccountStarBalance 的请求参数。返回托管企业帐户拥有的 Telegram Stars 数量。需要 can_view_gifts_and_stars 业务机器人权限。成功时返回 StarAmount
type GetBusinessAccountStarBalanceConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
}

func (config GetBusinessAccountStarBalanceConfig) method() string {
	return "getBusinessAccountStarBalance"
}

func (config GetBusinessAccountStarBalanceConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	return params, nil
}

// GetBusinessConnectionConfig 是 getBusinessConnection 的请求参数。使用此方法获取有关机器人与企业帐户的连接的信息。成功时返回 BusinessConnection 对象
type GetBusinessConnectionConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
}

func (config GetBusinessConnectionConfig) method() string { return "getBusinessConnection" }

func (config GetBusinessConnectionConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	return params, nil
}

// GetChatGiftsConfig 是 getChatGifts 的请求参数。返回聊天所拥有的礼物。成功时返回 OwnedGifts
type GetChatGiftsConfig struct {
	// ChatID 目标聊天的唯一标识符或目标频道的用户名，格式为 @username
	ChatID ChatID
	// ExcludeUnsaved 传递 True 以排除未保存到聊天的个人资料页面的礼物。始终为 True，除非机器人在频道中拥有 can_post_messages 管理员权限
	ExcludeUnsaved *bool
	// ExcludeSaved 传递 True 以排除保存到聊天配置文件页面的礼物。始终为 False，除非机器人在频道中拥有 can_post_messages 管理员权限
	ExcludeSaved *bool
	// ExcludeUnlimited 通过 True 以排除可以无限次购买的礼物
	ExcludeUnlimited *bool
	// ExcludeLimitedUpgradable 通过 True 排除可购买有限次数且可升级为独特的礼物
	ExcludeLimitedUpgradable *bool
	// ExcludeLimitedNonUpgradable 通过 True 以排除可购买有限次数且无法升级为独特的礼物
	ExcludeLimitedNonUpgradable *bool
	// ExcludeFromBlockchain 通过 True 以排除从 TON 区块链分配且无法在 Telegram 中转售或转让的礼物
	ExcludeFromBlockchain *bool
	// ExcludeUnique 通过 True 以排除独特的礼物
	ExcludeUnique *bool
	// SortByPrice 传递 True 可按礼品价格而不是发送日期对结果进行排序。排序在分页之前应用
	SortByPrice *bool
	// Offset 从前一个请求接收到的要返回的第一个条目的偏移量；使用空字符串获取第一块结果
	Offset *string
	// Limit 退回礼品的最大数量； 1-100。默认为 100
	Limit *int64
}

func (config GetChatGiftsConfig) method() string { return "getChatGifts" }

func (config GetChatGiftsConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if config.ExcludeUnsaved != nil {
		params["exclude_unsaved"] = strconv.FormatBool(*config.ExcludeUnsaved)
	}
	if config.ExcludeSaved != nil {
		params["exclude_saved"] = strconv.FormatBool(*config.ExcludeSaved)
	}
	if config.ExcludeUnlimited != nil {
		params["exclude_unlimited"] = strconv.FormatBool(*config.ExcludeUnlimited)
	}
	if config.ExcludeLimitedUpgradable != nil {
		params["exclude_limited_upgradable"] = strconv.FormatBool(*config.ExcludeLimitedUpgradable)
	}
	if config.ExcludeLimitedNonUpgradable != nil {
		params["exclude_limited_non_upgradable"] = strconv.FormatBool(*config.ExcludeLimitedNonUpgradable)
	}
	if config.ExcludeFromBlockchain != nil {
		params["exclude_from_blockchain"] = strconv.FormatBool(*config.ExcludeFromBlockchain)
	}
	if config.ExcludeUnique != nil {
		params["exclude_unique"] = strconv.FormatBool(*config.ExcludeUnique)
	}
	if config.SortByPrice != nil {
		params["sort_by_price"] = strconv.FormatBool(*config.SortByPrice)
	}
	if config.Offset != nil {
		params["offset"] = *config.Offset
	}
	if config.Limit != nil {
		params["limit"] = strconv.FormatInt(*config.Limit, 10)
	}
	return params, nil
}

// GetChatMemberCountConfig 是 getChatMemberCount 的请求参数。使用此方法可以获取聊天中的成员数量。成功时返回整数
type GetChatMemberCountConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群或频道的用户名，格式为 @username
	ChatID ChatID
}

func (config GetChatMemberCountConfig) method() string { return "getChatMemberCount" }

func (config GetChatMemberCountConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	return params, nil
}

// GetChatShareThemeBackdropsConfig 是 getChatShareThemeBackdrops 的请求参数。使用此方法获取背景图案列表，这些背景图案可用作分享用户或聊天链接界面主题的背景。不需要参数。返回 ChatShareThemeBackdrops 对象
type GetChatShareThemeBackdropsConfig struct {
}

func (config GetChatShareThemeBackdropsConfig) method() string { return "getChatShareThemeBackdrops" }

func (config GetChatShareThemeBackdropsConfig) params() (Params, error) {
	params := make(Params)
	return params, nil
}

// GetCustomEmojiStickersConfig 是 getCustomEmojiStickers 的请求参数。使用此方法可以通过标识符获取有关自定义表情符号贴纸的信息。返回 Sticker 对象的数组
type GetCustomEmojiStickersConfig struct {
	// CustomEmojiIds 自定义表情符号标识符的 JSON 序列化列表。最多可以指定 200 个自定义表情符号标识符
	CustomEmojiIds []string
}

func (config GetCustomEmojiStickersConfig) method() string { return "getCustomEmojiStickers" }

func (config GetCustomEmojiStickersConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("custom_emoji_ids", config.CustomEmojiIds); err != nil {
		return params, err
	}
	return params, nil
}

// GetForumTopicIconStickersConfig 是 getForumTopicIconStickers 的请求参数。使用此方法可以获得自定义表情符号贴纸，任何用户都可以将其用作论坛主题图标。不需要参数。返回 Sticker 对象的数组
type GetForumTopicIconStickersConfig struct {
}

func (config GetForumTopicIconStickersConfig) method() string { return "getForumTopicIconStickers" }

func (config GetForumTopicIconStickersConfig) params() (Params, error) {
	params := make(Params)
	return params, nil
}

// GetManagedBotAccessSettingsConfig 是 getManagedBotAccessSettings 的请求参数。使用此方法获取托管机器人的访问设置。成功时返回 BotAccessSettings 对象
type GetManagedBotAccessSettingsConfig struct {
	// UserID 将返回其访问设置的托管机器人的用户标识符
	UserID int64
}

func (config GetManagedBotAccessSettingsConfig) method() string { return "getManagedBotAccessSettings" }

func (config GetManagedBotAccessSettingsConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	return params, nil
}

// GetManagedBotTokenConfig 是 getManagedBotToken 的请求参数。使用此方法获取托管机器人的令牌。成功时以字符串形式返回令牌
type GetManagedBotTokenConfig struct {
	// UserID 将返回其令牌的托管机器人的用户标识符
	UserID int64
}

func (config GetManagedBotTokenConfig) method() string { return "getManagedBotToken" }

func (config GetManagedBotTokenConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	return params, nil
}

// GetMyDescriptionConfig 是 getMyDescription 的请求参数。使用此方法获取给定用户语言的当前机器人描述。成功时返回 BotDescription
type GetMyDescriptionConfig struct {
	// LanguageCode 两个字母的 ISO 639-1 语言代码或空字符串
	LanguageCode *string
}

func (config GetMyDescriptionConfig) method() string { return "getMyDescription" }

func (config GetMyDescriptionConfig) params() (Params, error) {
	params := make(Params)
	if config.LanguageCode != nil {
		params["language_code"] = *config.LanguageCode
	}
	return params, nil
}

// GetMyNameConfig 是 getMyName 的请求参数。使用此方法获取给定用户语言的当前机器人名称。成功时返回 BotName
type GetMyNameConfig struct {
	// LanguageCode 两个字母的 ISO 639-1 语言代码或空字符串
	LanguageCode *string
}

func (config GetMyNameConfig) method() string { return "getMyName" }

func (config GetMyNameConfig) params() (Params, error) {
	params := make(Params)
	if config.LanguageCode != nil {
		params["language_code"] = *config.LanguageCode
	}
	return params, nil
}

// GetMyShortDescriptionConfig 是 getMyShortDescription 的请求参数。使用此方法获取给定用户语言的当前机器人简短描述。成功时返回 BotShortDescription
type GetMyShortDescriptionConfig struct {
	// LanguageCode 两个字母的 ISO 639-1 语言代码或空字符串
	LanguageCode *string
}

func (config GetMyShortDescriptionConfig) method() string { return "getMyShortDescription" }

func (config GetMyShortDescriptionConfig) params() (Params, error) {
	params := make(Params)
	if config.LanguageCode != nil {
		params["language_code"] = *config.LanguageCode
	}
	return params, nil
}

// GetMyStarBalanceConfig 是 getMyStarBalance 的请求参数。一种获取机器人当前 Telegram Stars 余额的方法。不需要参数。成功时，返回 StarAmount 对象
type GetMyStarBalanceConfig struct {
}

func (config GetMyStarBalanceConfig) method() string { return "getMyStarBalance" }

func (config GetMyStarBalanceConfig) params() (Params, error) {
	params := make(Params)
	return params, nil
}

// GetStarTransactionsConfig 是 getStarTransactions 的请求参数。按时间顺序返回机器人的 Telegram Star 交易。成功时，返回 StarTransactions 对象
type GetStarTransactionsConfig struct {
	// Offset 响应中要跳过的事务数
	Offset *int64
	// Limit 要检索的最大交易数量。接受 1-100 之间的值。默认为 100
	Limit *int64
}

func (config GetStarTransactionsConfig) method() string { return "getStarTransactions" }

func (config GetStarTransactionsConfig) params() (Params, error) {
	params := make(Params)
	if config.Offset != nil {
		params["offset"] = strconv.FormatInt(*config.Offset, 10)
	}
	if config.Limit != nil {
		params["limit"] = strconv.FormatInt(*config.Limit, 10)
	}
	return params, nil
}

// GetUniqueGiftConfig 是 getUniqueGift 的请求参数。使用此方法按名称获取独特礼物的信息。成功时返回 UniqueGift 对象
type GetUniqueGiftConfig struct {
	// Name 礼物的唯一名称
	Name string
}

func (config GetUniqueGiftConfig) method() string { return "getUniqueGift" }

func (config GetUniqueGiftConfig) params() (Params, error) {
	params := make(Params)
	params["name"] = config.Name
	return params, nil
}

// GetUserChatBoostsConfig 是 getUserChatBoosts 的请求参数。使用此方法获取用户添加到聊天中的提升列表。需要聊天中的管理员权限。返回 UserChatBoosts 对象
type GetUserChatBoostsConfig struct {
	// ChatID 聊天或频道用户名的唯一标识符，格式为 @username
	ChatID ChatID
	// UserID 目标用户的唯一标识符
	UserID int64
}

func (config GetUserChatBoostsConfig) method() string { return "getUserChatBoosts" }

func (config GetUserChatBoostsConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	return params, nil
}

// GetUserGiftsConfig 是 getUserGifts 的请求参数。返回用户拥有和托管的礼物。成功时返回 OwnedGifts
type GetUserGiftsConfig struct {
	// UserID 用户的唯一标识符
	UserID int64
	// ExcludeUnlimited 通过 True 以排除可以无限次购买的礼物
	ExcludeUnlimited *bool
	// ExcludeLimitedUpgradable 通过 True 排除可购买有限次数且可升级为独特的礼物
	ExcludeLimitedUpgradable *bool
	// ExcludeLimitedNonUpgradable 通过 True 以排除可购买有限次数且无法升级为独特的礼物
	ExcludeLimitedNonUpgradable *bool
	// ExcludeFromBlockchain 通过 True 以排除从 TON 区块链分配且无法在 Telegram 中转售或转让的礼物
	ExcludeFromBlockchain *bool
	// ExcludeUnique 通过 True 以排除独特的礼物
	ExcludeUnique *bool
	// SortByPrice 传递 True 可按礼品价格而不是发送日期对结果进行排序。排序在分页之前应用
	SortByPrice *bool
	// Offset 从前一个请求接收到的要返回的第一个条目的偏移量；使用空字符串获取第一块结果
	Offset *string
	// Limit 退回礼品的最大数量； 1-100。默认为 100
	Limit *int64
}

func (config GetUserGiftsConfig) method() string { return "getUserGifts" }

func (config GetUserGiftsConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	if config.ExcludeUnlimited != nil {
		params["exclude_unlimited"] = strconv.FormatBool(*config.ExcludeUnlimited)
	}
	if config.ExcludeLimitedUpgradable != nil {
		params["exclude_limited_upgradable"] = strconv.FormatBool(*config.ExcludeLimitedUpgradable)
	}
	if config.ExcludeLimitedNonUpgradable != nil {
		params["exclude_limited_non_upgradable"] = strconv.FormatBool(*config.ExcludeLimitedNonUpgradable)
	}
	if config.ExcludeFromBlockchain != nil {
		params["exclude_from_blockchain"] = strconv.FormatBool(*config.ExcludeFromBlockchain)
	}
	if config.ExcludeUnique != nil {
		params["exclude_unique"] = strconv.FormatBool(*config.ExcludeUnique)
	}
	if config.SortByPrice != nil {
		params["sort_by_price"] = strconv.FormatBool(*config.SortByPrice)
	}
	if config.Offset != nil {
		params["offset"] = *config.Offset
	}
	if config.Limit != nil {
		params["limit"] = strconv.FormatInt(*config.Limit, 10)
	}
	return params, nil
}

// GetUserPersonalChatMessagesConfig 是 getUserPersonalChatMessages 的请求参数。使用此方法可从给定用户的个人聊天（即当前添加到其个人资料中的聊天）获取最后一条消息。成功时，将返回 Message 对象数组
type GetUserPersonalChatMessagesConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
	// Limit 返回消息的最大数量； 1-20
	Limit int64
}

func (config GetUserPersonalChatMessagesConfig) method() string { return "getUserPersonalChatMessages" }

func (config GetUserPersonalChatMessagesConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	params["limit"] = strconv.FormatInt(config.Limit, 10)
	return params, nil
}

// GetUserProfileAudiosConfig 是 getUserProfileAudios 的请求参数。使用此方法获取用户的配置文件音频列表。返回 UserProfileAudios 对象
type GetUserProfileAudiosConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
	// Offset 要返回的第一个音频的序号。默认情况下，返回所有音频
	Offset *int64
	// Limit 限制要检索的音频数量。接受 1-100 之间的值。默认为 100
	Limit *int64
}

func (config GetUserProfileAudiosConfig) method() string { return "getUserProfileAudios" }

func (config GetUserProfileAudiosConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	if config.Offset != nil {
		params["offset"] = strconv.FormatInt(*config.Offset, 10)
	}
	if config.Limit != nil {
		params["limit"] = strconv.FormatInt(*config.Limit, 10)
	}
	return params, nil
}

// GiftPremiumSubscriptionConfig 是 giftPremiumSubscription 的请求参数。向指定用户赠送 Telegram Premium 订阅。成功则返回 True
type GiftPremiumSubscriptionConfig struct {
	// UserID 将接收 Telegram Premium 订阅的目标用户的唯一标识符
	UserID int64
	// MonthCount Telegram Premium 订阅对用户有效的月数；必须是 3、6 或 12 之一
	MonthCount int64
	// StarCount 支付 Telegram Premium 订阅费用的 Telegram Star 数量； 3 个月必须为 1000，6 个月必须为 1500，12 个月必须为 2500
	StarCount int64
	// Text 将与有关订阅的服务消息一起显示的文本； 0-128 个字符
	Text *string
	// TextParseMode 解析文本中实体的模式。有关更多详细信息，请参阅格式选项。除“粗体”、“斜体”、“下划线”、“删除线”、“剧透”、“自定义表情符号”和“日期时间”之外的实体将被忽略；对应 JSON 协议字面量依次为 `bold`、`italic`、`underline`、`strikethrough`、`spoiler`、`custom_emoji`、`date_time`
	TextParseMode *string
	// TextEntities 礼物文本中出现的特殊实体的 JSON 序列化列表。可以指定它来代替text_parse_mode。除“粗体”、“斜体”、“下划线”、“删除线”、“剧透”、“自定义表情符号”和“日期时间”之外的实体将被忽略；对应 JSON 协议字面量依次为 `bold`、`italic`、`underline`、`strikethrough`、`spoiler`、`custom_emoji`、`date_time`
	TextEntities *[]MessageEntity
}

func (config GiftPremiumSubscriptionConfig) method() string { return "giftPremiumSubscription" }

func (config GiftPremiumSubscriptionConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	params["month_count"] = strconv.FormatInt(config.MonthCount, 10)
	params["star_count"] = strconv.FormatInt(config.StarCount, 10)
	if config.Text != nil {
		params["text"] = *config.Text
	}
	if config.TextParseMode != nil {
		params["text_parse_mode"] = *config.TextParseMode
	}
	if config.TextEntities != nil {
		if err := params.AddInterface("text_entities", config.TextEntities); err != nil {
			return params, err
		}
	}
	return params, nil
}

// HideGeneralForumTopicConfig 是 hideGeneralForumTopic 的请求参数。使用此方法可以隐藏论坛超级群聊中的“常规”主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。如果该主题已打开，该主题将自动关闭。成功则返回 True
type HideGeneralForumTopicConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
}

func (config HideGeneralForumTopicConfig) method() string { return "hideGeneralForumTopic" }

func (config HideGeneralForumTopicConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	return params, nil
}

// PostStoryConfig 是 postStory 的请求参数。代表托管企业帐户发布故事。需要 can_manage_stories 业务机器人权限。返回成功的故事
type PostStoryConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// Content 故事内容
	Content InputStoryContent
	// ActivePeriod 故事移至存档后的时间（以秒为单位）；必须是 6 * 3600、12 * 3600、86400 或 2 * 86400 之一
	ActivePeriod int64
	// Caption 故事标题，实体解析后0-2048个字符
	Caption *string
	// ParseMode 解析故事标题中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string
	// CaptionEntities 出现在标题中的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities *[]MessageEntity
	// Areas 要在故事中显示的可点击区域的 JSON 序列化列表
	Areas *[]StoryArea
	// PostToChatPage 传递 True 以使故事在过期后仍可访问
	PostToChatPage *bool
	// ProtectContent 如果必须保护故事内容免遭转发和截图，则传递 True
	ProtectContent *bool
}

func (config PostStoryConfig) method() string { return "postStory" }

func (config PostStoryConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	if err := params.AddInterface("content", config.Content); err != nil {
		return params, err
	}
	params["active_period"] = strconv.FormatInt(config.ActivePeriod, 10)
	if config.Caption != nil {
		params["caption"] = *config.Caption
	}
	if config.ParseMode != nil {
		params["parse_mode"] = *config.ParseMode
	}
	if config.CaptionEntities != nil {
		if err := params.AddInterface("caption_entities", config.CaptionEntities); err != nil {
			return params, err
		}
	}
	if config.Areas != nil {
		if err := params.AddInterface("areas", config.Areas); err != nil {
			return params, err
		}
	}
	if config.PostToChatPage != nil {
		params["post_to_chat_page"] = strconv.FormatBool(*config.PostToChatPage)
	}
	if config.ProtectContent != nil {
		params["protect_content"] = strconv.FormatBool(*config.ProtectContent)
	}
	return params, nil
}

// ReadBusinessMessageConfig 是 readBusinessMessage 的请求参数。将传入消息标记为代表企业帐户已读。需要 can_read_messages 业务机器人权限。成功则返回 True
type ReadBusinessMessageConfig struct {
	// BusinessConnectionID 代表其读取消息的业务连接的唯一标识符
	BusinessConnectionID string
	// ChatID 接收消息的聊天的唯一标识符。聊天在过去 24 小时内必须处于活动状态
	ChatID int64
	// MessageID 标记为已读的消息的唯一标识符
	MessageID int64
}

func (config ReadBusinessMessageConfig) method() string { return "readBusinessMessage" }

func (config ReadBusinessMessageConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["chat_id"] = strconv.FormatInt(config.ChatID, 10)
	params["message_id"] = strconv.FormatInt(config.MessageID, 10)
	return params, nil
}

// RefundStarPaymentConfig 是 refundStarPayment 的请求参数。Telegram Stars 中成功付款的退款。成功则返回 True
type RefundStarPaymentConfig struct {
	// UserID 将被退款的用户的标识符
	UserID int64
	// TelegramPaymentChargeID 电报付款标识符
	TelegramPaymentChargeID string
}

func (config RefundStarPaymentConfig) method() string { return "refundStarPayment" }

func (config RefundStarPaymentConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	params["telegram_payment_charge_id"] = config.TelegramPaymentChargeID
	return params, nil
}

// RemoveBusinessAccountProfilePhotoConfig 是 removeBusinessAccountProfilePhoto 的请求参数。删除托管企业帐户的当前个人资料照片。需要 can_edit_profile_photo 业务机器人权限。成功则返回 True
type RemoveBusinessAccountProfilePhotoConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// IsPublic 通过 True 可删除公开照片，即使主照片被企业帐户的隐私设置隐藏，该照片仍然可见。删除主照片后，之前的个人资料照片（如果有）将成为主照片
	IsPublic *bool
}

func (config RemoveBusinessAccountProfilePhotoConfig) method() string {
	return "removeBusinessAccountProfilePhoto"
}

func (config RemoveBusinessAccountProfilePhotoConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	if config.IsPublic != nil {
		params["is_public"] = strconv.FormatBool(*config.IsPublic)
	}
	return params, nil
}

// RemoveChatVerificationConfig 是 removeChatVerification 的请求参数。从当前代表机器人代表的组织验证的聊天中删除验证。成功则返回 True
type RemoveChatVerificationConfig struct {
	// ChatID 目标聊天的唯一标识符或目标机器人或频道的用户名，格式为 @username
	ChatID ChatID
}

func (config RemoveChatVerificationConfig) method() string { return "removeChatVerification" }

func (config RemoveChatVerificationConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	return params, nil
}

// RemoveMyProfilePhotoConfig 是 removeMyProfilePhoto 的请求参数。删除机器人的个人资料照片。不需要参数。成功则返回 True
type RemoveMyProfilePhotoConfig struct {
}

func (config RemoveMyProfilePhotoConfig) method() string { return "removeMyProfilePhoto" }

func (config RemoveMyProfilePhotoConfig) params() (Params, error) {
	params := make(Params)
	return params, nil
}

// RemoveUserVerificationConfig 是 removeUserVerification 的请求参数。删除当前代表机器人代表的组织进行验证的用户的验证。成功则返回 True
type RemoveUserVerificationConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
}

func (config RemoveUserVerificationConfig) method() string { return "removeUserVerification" }

func (config RemoveUserVerificationConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	return params, nil
}

// ReopenForumTopicConfig 是 reopenForumTopic 的请求参数。使用此方法可以重新打开论坛超级群聊中已关闭的主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限，除非它是主题的创建者。成功则返回 True
type ReopenForumTopicConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// MessageThreadID 论坛主题的目标消息线程的唯一标识符
	MessageThreadID int64
}

func (config ReopenForumTopicConfig) method() string { return "reopenForumTopic" }

func (config ReopenForumTopicConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["message_thread_id"] = strconv.FormatInt(config.MessageThreadID, 10)
	return params, nil
}

// ReopenGeneralForumTopicConfig 是 reopenGeneralForumTopic 的请求参数。使用此方法可以在论坛超级群聊天中重新打开已关闭的“常规”主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。如果主题已隐藏，则该主题将自动取消隐藏。成功则返回 True
type ReopenGeneralForumTopicConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
}

func (config ReopenGeneralForumTopicConfig) method() string { return "reopenGeneralForumTopic" }

func (config ReopenGeneralForumTopicConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	return params, nil
}

// ReplaceManagedBotTokenConfig 是 replaceManagedBotToken 的请求参数。使用此方法可撤销托管机器人的当前令牌并生成新令牌。成功时以字符串形式返回新令牌
type ReplaceManagedBotTokenConfig struct {
	// UserID 将替换其令牌的托管机器人的用户标识符
	UserID int64
}

func (config ReplaceManagedBotTokenConfig) method() string { return "replaceManagedBotToken" }

func (config ReplaceManagedBotTokenConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	return params, nil
}

// ReplaceStickerInSetConfig 是 replaceStickerInSet 的请求参数。使用此方法可将贴纸集中的现有贴纸替换为新贴纸。该方法相当于先调用deleteStickerFromSet，然后调用addStickerToSet，然后调用setStickerPositionInSet。成功则返回 True
type ReplaceStickerInSetConfig struct {
	// UserID 贴纸集所有者的用户标识符
	UserID int64
	// Name 贴纸组名称
	Name string
	// OldSticker 被替换贴纸的文件标识符
	OldSticker string
	// Sticker 包含有关所添加贴纸的信息的 JSON 序列化对象。如果完全相同的贴纸已添加到集合中，则集合保持不变
	Sticker InputSticker
}

func (config ReplaceStickerInSetConfig) method() string { return "replaceStickerInSet" }

func (config ReplaceStickerInSetConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	params["name"] = config.Name
	params["old_sticker"] = config.OldSticker
	if err := params.AddInterface("sticker", config.Sticker); err != nil {
		return params, err
	}
	return params, nil
}

// RepostStoryConfig 是 repostStory 的请求参数。代表企业帐户从另一个企业帐户重新发布故事。两个企业帐户必须由同一机器人管理，并且源帐户上的故事必须由机器人发布（或重新发布）。需要两个企业账户都拥有 can_manage_stories 业务机器人权限。返回成功的故事
type RepostStoryConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// FromChatID 发布应重新发布的故事的聊天的唯一标识符
	FromChatID int64
	// FromStoryID 应重新发布的故事的唯一标识符
	FromStoryID int64
	// ActivePeriod 故事移至存档后的时间（以秒为单位）；必须是 6 * 3600、12 * 3600、86400 或 2 * 86400 之一
	ActivePeriod int64
	// PostToChatPage 传递 True 以使故事在过期后仍可访问
	PostToChatPage *bool
	// ProtectContent 如果必须保护故事内容免遭转发和截图，则传递 True
	ProtectContent *bool
}

func (config RepostStoryConfig) method() string { return "repostStory" }

func (config RepostStoryConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["from_chat_id"] = strconv.FormatInt(config.FromChatID, 10)
	params["from_story_id"] = strconv.FormatInt(config.FromStoryID, 10)
	params["active_period"] = strconv.FormatInt(config.ActivePeriod, 10)
	if config.PostToChatPage != nil {
		params["post_to_chat_page"] = strconv.FormatBool(*config.PostToChatPage)
	}
	if config.ProtectContent != nil {
		params["protect_content"] = strconv.FormatBool(*config.ProtectContent)
	}
	return params, nil
}

// SavePreparedInlineMessageConfig 是 savePreparedInlineMessage 的请求参数。存储小程序用户可以发送的消息。返回一个PreparedInlineMessage对象
type SavePreparedInlineMessageConfig struct {
	// UserID 可以使用准备好的消息的目标用户的唯一标识符
	UserID int64
	// Result 描述要发送的消息的 JSON 序列化对象
	Result InlineQueryResult
	// AllowUserChats 如果消息可以发送到与用户的私人聊天，则传递 True
	AllowUserChats *bool
	// AllowBotChats 如果消息可以发送到与机器人的私人聊天，则传递 True
	AllowBotChats *bool
	// AllowGroupChats 如果消息可以发送到群组和超级群组聊天，则传递 True
	AllowGroupChats *bool
	// AllowChannelChats 如果消息可以发送到频道聊天，则传递 True
	AllowChannelChats *bool
}

func (config SavePreparedInlineMessageConfig) method() string { return "savePreparedInlineMessage" }

func (config SavePreparedInlineMessageConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	if err := params.AddInterface("result", config.Result); err != nil {
		return params, err
	}
	if config.AllowUserChats != nil {
		params["allow_user_chats"] = strconv.FormatBool(*config.AllowUserChats)
	}
	if config.AllowBotChats != nil {
		params["allow_bot_chats"] = strconv.FormatBool(*config.AllowBotChats)
	}
	if config.AllowGroupChats != nil {
		params["allow_group_chats"] = strconv.FormatBool(*config.AllowGroupChats)
	}
	if config.AllowChannelChats != nil {
		params["allow_channel_chats"] = strconv.FormatBool(*config.AllowChannelChats)
	}
	return params, nil
}

// SavePreparedKeyboardButtonConfig 是 savePreparedKeyboardButton 的请求参数。存储用户可以在迷你应用程序中使用的键盘按钮。返回一个PreparedKeyboardButton 对象
type SavePreparedKeyboardButtonConfig struct {
	// UserID 可以使用该按钮的目标用户的唯一标识符
	UserID int64
	// Button 描述要保存的按钮的 JSON 序列化对象。该按钮的类型必须是 request_users、request_chat 或 request_management_bot
	Button KeyboardButton
}

func (config SavePreparedKeyboardButtonConfig) method() string { return "savePreparedKeyboardButton" }

func (config SavePreparedKeyboardButtonConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	if err := params.AddInterface("button", config.Button); err != nil {
		return params, err
	}
	return params, nil
}

// SendChatJoinRequestWebAppConfig 是 sendChatJoinRequestWebApp 的请求参数。使用此方法通过在决定结果之前向用户显示迷你应用程序来处理收到的聊天加入请求查询。调用answerChatJoinRequestQuery根据用户与小应用的交互来解析加入请求查询。成功则返回 True
type SendChatJoinRequestWebAppConfig struct {
	// ChatJoinRequestQueryID 加入请求查询的唯一标识符
	ChatJoinRequestQueryID string
	// WebAppURL 要使用初始化 Web 应用程序中指定的附加数据打开 Web 应用程序的 HTTPS URL
	WebAppURL string
}

func (config SendChatJoinRequestWebAppConfig) method() string { return "sendChatJoinRequestWebApp" }

func (config SendChatJoinRequestWebAppConfig) params() (Params, error) {
	params := make(Params)
	params["chat_join_request_query_id"] = config.ChatJoinRequestQueryID
	params["web_app_url"] = config.WebAppURL
	return params, nil
}

// SendChecklistConfig 是 sendChecklist 的请求参数。使用此方法代表连接的企业帐户发送清单。成功后，将返回发送的消息
type SendChecklistConfig struct {
	// BusinessConnectionID 将代表其发送消息的业务连接的唯一标识符
	BusinessConnectionID string
	// ChatID 目标聊天的唯一标识符或目标机器人的用户名，格式为 @username
	ChatID ChatID
	// Checklist 用于发送清单的 JSON 序列化对象
	Checklist InputChecklist
	// DisableNotification 默默地发送消息。用户将收到无声音的通知
	DisableNotification *bool
	// ProtectContent 保护已发送消息的内容不被转发和保存
	ProtectContent *bool
	// MessageEffectID 要添加到消息中的消息效果的唯一标识符
	MessageEffectID *string
	// ReplyParameters 用于描述要回复的消息的 JSON 序列化对象
	ReplyParameters *ReplyParameters
	// ReplyMarkup 内联键盘的 JSON 序列化对象
	ReplyMarkup *InlineKeyboardMarkup
}

func (config SendChecklistConfig) method() string { return "sendChecklist" }

func (config SendChecklistConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if err := params.AddInterface("checklist", config.Checklist); err != nil {
		return params, err
	}
	if config.DisableNotification != nil {
		params["disable_notification"] = strconv.FormatBool(*config.DisableNotification)
	}
	if config.ProtectContent != nil {
		params["protect_content"] = strconv.FormatBool(*config.ProtectContent)
	}
	if config.MessageEffectID != nil {
		params["message_effect_id"] = *config.MessageEffectID
	}
	if config.ReplyParameters != nil {
		if err := params.AddInterface("reply_parameters", config.ReplyParameters); err != nil {
			return params, err
		}
	}
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

// SendGiftConfig 是 sendGift 的请求参数。向给定用户或频道聊天发送礼物。接收者无法将礼物转换为 Telegram Stars。成功则返回 True
type SendGiftConfig struct {
	// UserID 如果未指定 chat_id，则为必需。将收到礼物的目标用户的唯一标识符
	UserID *int64
	// ChatID 如果未指定 user_id，则为必需。将接收礼物的聊天或频道的用户名（格式为@用户名）的唯一标识符
	ChatID *ChatID
	// GiftID 礼物的标识符；有限的礼物无法发送到频道聊天
	GiftID string
	// PayForUpgrade 通过 True 来从机器人的余额中支付礼物升级费用，从而使接收者免费升级
	PayForUpgrade *bool
	// Text 将与礼物一起显示的文字； 0-128 个字符
	Text *string
	// TextParseMode 解析文本中实体的模式。有关更多详细信息，请参阅格式选项。除“粗体”、“斜体”、“下划线”、“删除线”、“剧透”、“自定义表情符号”和“日期时间”之外的实体将被忽略；对应 JSON 协议字面量依次为 `bold`、`italic`、`underline`、`strikethrough`、`spoiler`、`custom_emoji`、`date_time`
	TextParseMode *string
	// TextEntities 礼物文本中出现的特殊实体的 JSON 序列化列表。可以指定它来代替text_parse_mode。除“粗体”、“斜体”、“下划线”、“删除线”、“剧透”、“自定义表情符号”和“日期时间”之外的实体将被忽略；对应 JSON 协议字面量依次为 `bold`、`italic`、`underline`、`strikethrough`、`spoiler`、`custom_emoji`、`date_time`
	TextEntities *[]MessageEntity
}

func (config SendGiftConfig) method() string { return "sendGift" }

func (config SendGiftConfig) params() (Params, error) {
	params := make(Params)
	if config.UserID != nil {
		params["user_id"] = strconv.FormatInt(*config.UserID, 10)
	}
	if config.ChatID != nil {
		if err := params.AddInterface("chat_id", config.ChatID); err != nil {
			return params, err
		}
	}
	params["gift_id"] = config.GiftID
	if config.PayForUpgrade != nil {
		params["pay_for_upgrade"] = strconv.FormatBool(*config.PayForUpgrade)
	}
	if config.Text != nil {
		params["text"] = *config.Text
	}
	if config.TextParseMode != nil {
		params["text_parse_mode"] = *config.TextParseMode
	}
	if config.TextEntities != nil {
		if err := params.AddInterface("text_entities", config.TextEntities); err != nil {
			return params, err
		}
	}
	return params, nil
}

// SendLivePhotoConfig 是 sendLivePhoto 的请求参数。使用此方法发送实时照片。成功后，将返回发送的消息
type SendLivePhotoConfig struct {
	// BusinessConnectionID 将代表其发送消息的业务连接的唯一标识符
	BusinessConnectionID *string
	// ChatID 目标聊天的唯一标识符或目标机器人、超级群或频道的用户名，格式为 @username；除非消息作为对回调查询的临时回复发送，否则必填。零值（Value 为 nil）时不发送
	ChatID ChatID
	// MessageThreadID 论坛目标消息线程（主题）的唯一标识符；仅适用于论坛超级群和机器人的私人聊天（仅启用论坛主题模式）
	MessageThreadID *int64
	// DirectMessagesTopicID 消息将发送到的直接消息主题的标识符；如果消息发送到直接消息聊天，则需要
	DirectMessagesTopicID *int64
	// EphemeralMessageParameters 包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
	// LivePhoto 实时照片视频发送。视频时长不得超过 10 秒，大小不得超过 10 MB。将 file_id 作为字符串传递，以发送 Telegram 服务器上存在的视频（推荐）或使用 multipart/form-data 上传新视频。有关发送文件的更多信息»。目前不支持通过 URL 发送实时照片
	LivePhoto RequestFileData
	// Photo 要发送的静态照片。将 file_id 作为字符串传递，以发送 Telegram 服务器上存在的照片（推荐）或使用 multipart/form-data 上传新视频。有关发送文件的更多信息»。目前不支持通过 URL 发送实时照片
	Photo RequestFileData
	// Caption 视频字幕（通过file_id重新发送视频时也可以使用），实体解析后0-1024个字符
	Caption *string
	// ParseMode 解析视频字幕中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string
	// CaptionEntities 出现在标题中的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities *[]MessageEntity
	// ShowCaptionAboveMedia 如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia *bool
	// HasSpoiler 如果视频需要用剧透动画覆盖，则传递 True
	HasSpoiler *bool
	// DisableNotification 默默地发送消息。用户将收到无声音的通知
	DisableNotification *bool
	// ProtectContent 保护已发送消息的内容不被转发和保存
	ProtectContent *bool
	// AllowPaidBroadcast 通过 True 允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用。相关星星将从机器人的余额中扣除
	AllowPaidBroadcast *bool
	// MessageEffectID 要添加到消息中的消息效果的唯一标识符；仅供私人聊天
	MessageEffectID *string
	// SuggestedPostParameters 一个 JSON 序列化对象，包含要发送的建议帖子的参数；仅适用于直接消息聊天。如果该消息是作为对另一个建议帖子的回复而发送的，则该建议帖子将被自动拒绝
	SuggestedPostParameters *SuggestedPostParameters
	// ReplyParameters 要回复的消息的描述
	ReplyParameters *ReplyParameters
	// ReplyMarkup 附加接口选项。用于内联键盘、自定义回复键盘、删除回复键盘或强制用户回复的说明的 JSON 序列化对象
	ReplyMarkup *ReplyMarkup
}

func (config SendLivePhotoConfig) method() string { return "sendLivePhoto" }

func (config SendLivePhotoConfig) params() (Params, error) {
	params := make(Params)
	if config.BusinessConnectionID != nil {
		params["business_connection_id"] = *config.BusinessConnectionID
	}
	if config.ChatID.Value != nil {
		if err := params.AddInterface("chat_id", config.ChatID); err != nil {
			return params, err
		}
	}
	if config.MessageThreadID != nil {
		params["message_thread_id"] = strconv.FormatInt(*config.MessageThreadID, 10)
	}
	if config.DirectMessagesTopicID != nil {
		params["direct_messages_topic_id"] = strconv.FormatInt(*config.DirectMessagesTopicID, 10)
	}
	if config.EphemeralMessageParameters != nil {
		if err := params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters); err != nil {
			return params, err
		}
	}
	if config.Caption != nil {
		params["caption"] = *config.Caption
	}
	if config.ParseMode != nil {
		params["parse_mode"] = *config.ParseMode
	}
	if config.CaptionEntities != nil {
		if err := params.AddInterface("caption_entities", config.CaptionEntities); err != nil {
			return params, err
		}
	}
	if config.ShowCaptionAboveMedia != nil {
		params["show_caption_above_media"] = strconv.FormatBool(*config.ShowCaptionAboveMedia)
	}
	if config.HasSpoiler != nil {
		params["has_spoiler"] = strconv.FormatBool(*config.HasSpoiler)
	}
	if config.DisableNotification != nil {
		params["disable_notification"] = strconv.FormatBool(*config.DisableNotification)
	}
	if config.ProtectContent != nil {
		params["protect_content"] = strconv.FormatBool(*config.ProtectContent)
	}
	if config.AllowPaidBroadcast != nil {
		params["allow_paid_broadcast"] = strconv.FormatBool(*config.AllowPaidBroadcast)
	}
	if config.MessageEffectID != nil {
		params["message_effect_id"] = *config.MessageEffectID
	}
	if config.SuggestedPostParameters != nil {
		if err := params.AddInterface("suggested_post_parameters", config.SuggestedPostParameters); err != nil {
			return params, err
		}
	}
	if config.ReplyParameters != nil {
		if err := params.AddInterface("reply_parameters", config.ReplyParameters); err != nil {
			return params, err
		}
	}
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

func (config SendLivePhotoConfig) files() []RequestFile {
	files := []RequestFile{}
	if config.LivePhoto != nil {
		files = append(files, RequestFile{Name: "live_photo", Data: config.LivePhoto})
	}
	if config.Photo != nil {
		files = append(files, RequestFile{Name: "photo", Data: config.Photo})
	}
	return files
}

// SendMessageDraftConfig 是 sendMessageDraft 的请求参数。使用此方法可以在生成消息时将部分消息流式传输给用户。请注意，流式传输的草稿是短暂的，并且充当临时的 30 秒预览 - 一旦输出最终确定，您必须使用完整的消息调用 sendMessage 才能将其保留在用户的聊天中。成功则返回 True
type SendMessageDraftConfig struct {
	// ChatID 目标私人聊天的唯一标识符
	ChatID int64
	// MessageThreadID 目标消息线程的唯一标识符
	MessageThreadID *int64
	// DraftID 消息草稿的唯一标识符；必须非零。对具有相同标识符的草稿的更改会以动画方式显示
	DraftID int64
	// Text 要发送的消息文本，实体解析后为0-4096个字符。传递一个空文本以显示“思考...”占位符
	Text *string
	// ParseMode 解析消息文本中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string
	// Entities 出现在消息文本中的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	Entities *[]MessageEntity
	// CanStop 传递 True 以向用户显示停止后续草稿的按钮。用户按下按钮后，机器人将收到“stopped_message_generation”更新
	CanStop *bool
	// KeepOnStop 传递 True 以在按下按钮时将草稿保留在聊天中。草稿仍会在短时间后或机器人发送消息时消失。要完整保留部分草稿，机器人应将其作为新消息发送
	KeepOnStop *bool
}

func (config SendMessageDraftConfig) method() string { return "sendMessageDraft" }

func (config SendMessageDraftConfig) params() (Params, error) {
	params := make(Params)
	params["chat_id"] = strconv.FormatInt(config.ChatID, 10)
	if config.MessageThreadID != nil {
		params["message_thread_id"] = strconv.FormatInt(*config.MessageThreadID, 10)
	}
	params["draft_id"] = strconv.FormatInt(config.DraftID, 10)
	if config.Text != nil {
		params["text"] = *config.Text
	}
	if config.ParseMode != nil {
		params["parse_mode"] = *config.ParseMode
	}
	if config.Entities != nil {
		if err := params.AddInterface("entities", config.Entities); err != nil {
			return params, err
		}
	}
	if config.CanStop != nil {
		params["can_stop"] = strconv.FormatBool(*config.CanStop)
	}
	if config.KeepOnStop != nil {
		params["keep_on_stop"] = strconv.FormatBool(*config.KeepOnStop)
	}
	return params, nil
}

// SendPaidMediaConfig 是 sendPaidMedia 的请求参数。使用此方法发送付费媒体。成功后，将返回发送的消息
type SendPaidMediaConfig struct {
	// BusinessConnectionID 将代表其发送消息的业务连接的唯一标识符
	BusinessConnectionID *string
	// ChatID 目标聊天的唯一标识符或目标机器人、超级群或频道的用户名，格式为 @username。如果聊天是一个频道，则来自该媒体的所有 Telegram Star 收益都将计入聊天余额。否则，它们将记入机器人的余额中
	ChatID ChatID
	// MessageThreadID 论坛目标消息线程（主题）的唯一标识符；仅适用于论坛超级群和机器人的私人聊天（仅启用论坛主题模式）
	MessageThreadID *int64
	// DirectMessagesTopicID 消息将发送到的直接消息主题的标识符；如果消息发送到直接消息聊天，则需要
	DirectMessagesTopicID *int64
	// StarCount 购买媒体访问权必须支付的 Telegram Star 数量； 1-25000
	StarCount int64
	// Media 描述要发送的媒体的 JSON 序列化数组；最多 10 项
	Media []InputPaidMedia
	// Payload 机器人定义的付费媒体负载，0-128 字节。这不会向用户显示，请将其用于您的内部流程
	Payload *string
	// Caption 媒体标题，实体解析后0-1024个字符
	Caption *string
	// ParseMode 解析媒体标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string
	// CaptionEntities 出现在标题中的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities *[]MessageEntity
	// ShowCaptionAboveMedia 如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia *bool
	// DisableNotification 默默地发送消息。用户将收到无声音的通知
	DisableNotification *bool
	// ProtectContent 保护已发送消息的内容不被转发和保存
	ProtectContent *bool
	// AllowPaidBroadcast 通过 True 允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用。相关星星将从机器人的余额中扣除
	AllowPaidBroadcast *bool
	// SuggestedPostParameters 一个 JSON 序列化对象，包含要发送的建议帖子的参数；仅适用于直接消息聊天。如果该消息是作为对另一个建议帖子的回复而发送的，则该建议帖子将被自动拒绝
	SuggestedPostParameters *SuggestedPostParameters
	// ReplyParameters 要回复的消息的描述
	ReplyParameters *ReplyParameters
	// ReplyMarkup 附加接口选项。用于内联键盘、自定义回复键盘、删除回复键盘或强制用户回复的说明的 JSON 序列化对象
	ReplyMarkup *ReplyMarkup
}

func (config SendPaidMediaConfig) method() string { return "sendPaidMedia" }

func (config SendPaidMediaConfig) params() (Params, error) {
	params := make(Params)
	if config.BusinessConnectionID != nil {
		params["business_connection_id"] = *config.BusinessConnectionID
	}
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if config.MessageThreadID != nil {
		params["message_thread_id"] = strconv.FormatInt(*config.MessageThreadID, 10)
	}
	if config.DirectMessagesTopicID != nil {
		params["direct_messages_topic_id"] = strconv.FormatInt(*config.DirectMessagesTopicID, 10)
	}
	params["star_count"] = strconv.FormatInt(config.StarCount, 10)
	if err := params.AddInterface("media", config.Media); err != nil {
		return params, err
	}
	if config.Payload != nil {
		params["payload"] = *config.Payload
	}
	if config.Caption != nil {
		params["caption"] = *config.Caption
	}
	if config.ParseMode != nil {
		params["parse_mode"] = *config.ParseMode
	}
	if config.CaptionEntities != nil {
		if err := params.AddInterface("caption_entities", config.CaptionEntities); err != nil {
			return params, err
		}
	}
	if config.ShowCaptionAboveMedia != nil {
		params["show_caption_above_media"] = strconv.FormatBool(*config.ShowCaptionAboveMedia)
	}
	if config.DisableNotification != nil {
		params["disable_notification"] = strconv.FormatBool(*config.DisableNotification)
	}
	if config.ProtectContent != nil {
		params["protect_content"] = strconv.FormatBool(*config.ProtectContent)
	}
	if config.AllowPaidBroadcast != nil {
		params["allow_paid_broadcast"] = strconv.FormatBool(*config.AllowPaidBroadcast)
	}
	if config.SuggestedPostParameters != nil {
		if err := params.AddInterface("suggested_post_parameters", config.SuggestedPostParameters); err != nil {
			return params, err
		}
	}
	if config.ReplyParameters != nil {
		if err := params.AddInterface("reply_parameters", config.ReplyParameters); err != nil {
			return params, err
		}
	}
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

// SendRichMessageConfig 是 sendRichMessage 的请求参数。使用此方法发送丰富的消息。如果消息包含带有媒体元素的块，则机器人必须有权将媒体发送到聊天。成功后，将返回发送的消息
type SendRichMessageConfig struct {
	// BusinessConnectionID 将代表其发送消息的业务连接的唯一标识符。仅当相应的用户可以发送丰富消息时，机器人才能代表企业帐户发送丰富消息
	BusinessConnectionID *string
	// ChatID 目标聊天的唯一标识符或目标机器人、超级群或频道的用户名，格式为 @username；除非消息作为对回调查询的临时回复发送，否则必填。零值（Value 为 nil）时不发送
	ChatID ChatID
	// MessageThreadID 论坛目标消息线程（主题）的唯一标识符；仅适用于论坛超级群和机器人的私人聊天（仅启用论坛主题模式）
	MessageThreadID *int64
	// DirectMessagesTopicID 消息将发送到的直接消息主题的标识符；如果消息发送到直接消息聊天，则需要
	DirectMessagesTopicID *int64
	// EphemeralMessageParameters 包含要发送的临时消息参数的 JSON 序列化对象
	EphemeralMessageParameters *EphemeralMessageParameters
	// RichMessage 要发送的消息
	RichMessage InputRichMessage
	// DisableNotification 默默地发送消息。用户将收到无声音的通知
	DisableNotification *bool
	// ProtectContent 保护已发送消息的内容不被转发和保存
	ProtectContent *bool
	// AllowPaidBroadcast 通过 True 允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用。相关星星将从机器人的余额中扣除
	AllowPaidBroadcast *bool
	// MessageEffectID 要添加到消息中的消息效果的唯一标识符；仅供私人聊天
	MessageEffectID *string
	// SuggestedPostParameters 一个 JSON 序列化对象，包含要发送的建议帖子的参数；仅适用于直接消息聊天。如果该消息是作为对另一个建议帖子的回复而发送的，则该建议帖子将被自动拒绝
	SuggestedPostParameters *SuggestedPostParameters
	// ReplyParameters 要回复的消息的描述
	ReplyParameters *ReplyParameters
	// ReplyMarkup 附加接口选项。用于内联键盘、自定义回复键盘、删除回复键盘或强制用户回复的说明的 JSON 序列化对象
	ReplyMarkup *ReplyMarkup
}

func (config SendRichMessageConfig) method() string { return "sendRichMessage" }

func (config SendRichMessageConfig) params() (Params, error) {
	params := make(Params)
	if config.BusinessConnectionID != nil {
		params["business_connection_id"] = *config.BusinessConnectionID
	}
	if config.ChatID.Value != nil {
		if err := params.AddInterface("chat_id", config.ChatID); err != nil {
			return params, err
		}
	}
	if config.MessageThreadID != nil {
		params["message_thread_id"] = strconv.FormatInt(*config.MessageThreadID, 10)
	}
	if config.DirectMessagesTopicID != nil {
		params["direct_messages_topic_id"] = strconv.FormatInt(*config.DirectMessagesTopicID, 10)
	}
	if config.EphemeralMessageParameters != nil {
		if err := params.AddInterface("ephemeral_message_parameters", config.EphemeralMessageParameters); err != nil {
			return params, err
		}
	}
	if err := params.AddInterface("rich_message", config.RichMessage); err != nil {
		return params, err
	}
	if config.DisableNotification != nil {
		params["disable_notification"] = strconv.FormatBool(*config.DisableNotification)
	}
	if config.ProtectContent != nil {
		params["protect_content"] = strconv.FormatBool(*config.ProtectContent)
	}
	if config.AllowPaidBroadcast != nil {
		params["allow_paid_broadcast"] = strconv.FormatBool(*config.AllowPaidBroadcast)
	}
	if config.MessageEffectID != nil {
		params["message_effect_id"] = *config.MessageEffectID
	}
	if config.SuggestedPostParameters != nil {
		if err := params.AddInterface("suggested_post_parameters", config.SuggestedPostParameters); err != nil {
			return params, err
		}
	}
	if config.ReplyParameters != nil {
		if err := params.AddInterface("reply_parameters", config.ReplyParameters); err != nil {
			return params, err
		}
	}
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

// SendRichMessageDraftConfig 是 sendRichMessageDraft 的请求参数。使用此方法在生成消息时将部分丰富消息流式传输给用户。请注意，流式传输的草稿是短暂的，并且充当临时的 30 秒预览 - 一旦输出最终确定，您必须使用完整的消息调用 sendRichMessage 才能将其保留在用户的聊天中。成功则返回 True
type SendRichMessageDraftConfig struct {
	// ChatID 目标私人聊天的唯一标识符
	ChatID int64
	// MessageThreadID 目标消息线程的唯一标识符
	MessageThreadID *int64
	// DraftID 消息草稿的唯一标识符；必须非零。对具有相同标识符的草稿的更改会以动画方式显示
	DraftID int64
	// RichMessage 要流式传输的部分消息。不支持直接上传新文件，也不支持通过 URL 显式上传文件
	RichMessage InputRichMessage
	// CanStop 传递 True 以向用户显示停止后续草稿的按钮。用户按下按钮后，机器人将收到“stopped_message_generation”更新
	CanStop *bool
	// KeepOnStop 传递 True 以在按下按钮时将草稿保留在聊天中。草稿仍会在短时间后或机器人发送消息时消失。要完整保留部分草稿，机器人应将其作为新消息发送
	KeepOnStop *bool
}

func (config SendRichMessageDraftConfig) method() string { return "sendRichMessageDraft" }

func (config SendRichMessageDraftConfig) params() (Params, error) {
	params := make(Params)
	params["chat_id"] = strconv.FormatInt(config.ChatID, 10)
	if config.MessageThreadID != nil {
		params["message_thread_id"] = strconv.FormatInt(*config.MessageThreadID, 10)
	}
	params["draft_id"] = strconv.FormatInt(config.DraftID, 10)
	if err := params.AddInterface("rich_message", config.RichMessage); err != nil {
		return params, err
	}
	if config.CanStop != nil {
		params["can_stop"] = strconv.FormatBool(*config.CanStop)
	}
	if config.KeepOnStop != nil {
		params["keep_on_stop"] = strconv.FormatBool(*config.KeepOnStop)
	}
	return params, nil
}

// SendSharedWidgetConfig 是 sendSharedWidget 的请求参数。使用此方法再次发送机器人创建的共享小组件。目前在生产环境中，小组件只能发送到私人聊天，并且发送的小组件会自动受内容保护，因此无法转发。成功后，将返回发送的消息
type SendSharedWidgetConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// MessageThreadID 论坛目标消息线程（主题）的唯一标识符；仅适用于论坛超级群和机器人的私人聊天（仅启用论坛主题模式）
	MessageThreadID *int64
	// WidgetID 共享小组件的唯一标识符
	WidgetID string
	// ChatData 小组件中特定于该消息的数据，0-1024 字节
	ChatData *string
	// Caption 小组件标题，实体解析后 0-1024 个字符
	Caption *string
	// ParseMode 解析小组件标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string
	// CaptionEntities 出现在标题中的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities *[]MessageEntity
	// ShowCaptionAboveMedia 如果标题必须显示在小组件上方，则传递 True
	ShowCaptionAboveMedia *bool
	// DisableNotification 默默地发送消息。用户将收到无声音的通知
	DisableNotification *bool
	// ProtectContent 保护已发送消息的内容不被转发和保存
	ProtectContent *bool
	// AllowPaidBroadcast 通过 True 允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用。相关星星将从机器人的余额中扣除
	AllowPaidBroadcast *bool
	// MessageEffectID 要添加到消息中的消息效果的唯一标识符；仅供私人聊天
	MessageEffectID *string
	// ReplyParameters 要回复的消息的描述
	ReplyParameters *ReplyParameters
	// ReplyMarkup 附加接口选项。用于内联键盘、自定义回复键盘、删除回复键盘或强制用户回复的说明的 JSON 序列化对象
	ReplyMarkup *ReplyMarkup
}

func (config SendSharedWidgetConfig) method() string { return "sendSharedWidget" }

func (config SendSharedWidgetConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if config.MessageThreadID != nil {
		params["message_thread_id"] = strconv.FormatInt(*config.MessageThreadID, 10)
	}
	params["widget_id"] = config.WidgetID
	if config.ChatData != nil {
		params["chat_data"] = *config.ChatData
	}
	if config.Caption != nil {
		params["caption"] = *config.Caption
	}
	if config.ParseMode != nil {
		params["parse_mode"] = *config.ParseMode
	}
	if config.CaptionEntities != nil {
		if err := params.AddInterface("caption_entities", config.CaptionEntities); err != nil {
			return params, err
		}
	}
	if config.ShowCaptionAboveMedia != nil {
		params["show_caption_above_media"] = strconv.FormatBool(*config.ShowCaptionAboveMedia)
	}
	if config.DisableNotification != nil {
		params["disable_notification"] = strconv.FormatBool(*config.DisableNotification)
	}
	if config.ProtectContent != nil {
		params["protect_content"] = strconv.FormatBool(*config.ProtectContent)
	}
	if config.AllowPaidBroadcast != nil {
		params["allow_paid_broadcast"] = strconv.FormatBool(*config.AllowPaidBroadcast)
	}
	if config.MessageEffectID != nil {
		params["message_effect_id"] = *config.MessageEffectID
	}
	if config.ReplyParameters != nil {
		if err := params.AddInterface("reply_parameters", config.ReplyParameters); err != nil {
			return params, err
		}
	}
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

// SendWidgetConfig 是 sendWidget 的请求参数。使用此方法发送带有 HTML 小组件的消息。目前在生产环境中，小组件只能发送到私人聊天，并且发送的小组件会自动受内容保护，因此无法转发。成功后，将返回发送的消息
type SendWidgetConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// MessageThreadID 论坛目标消息线程（主题）的唯一标识符；仅适用于论坛超级群和机器人的私人聊天（仅启用论坛主题模式）
	MessageThreadID *int64
	// HTML 小组件的 HTML 代码，1-32768 字节。使用 zlib 最高压缩级别压缩后不得超过 4096 字节
	HTML string
	// Width 小组件的宽度（逻辑像素）；如果小组件必须占满消息气泡的整个宽度则省略。应用会将宽度限制在 200 到消息气泡最大宽度之间
	Width *int64
	// Height 小组件的高度（逻辑像素）；如果小组件的高度不固定则省略。应用会将高度限制在 50-600 之间
	Height *int64
	// PublicData 小组件的公共数据，0-1024 字节，在显示该小组件的任何地方都可用。如果小组件是共享的，则所有带有它的消息具有相同的公共数据
	PublicData *string
	// ChatData 小组件中特定于该消息的数据，0-1024 字节
	ChatData *string
	// Caption 小组件标题，实体解析后 0-1024 个字符
	Caption *string
	// ParseMode 解析小组件标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string
	// CaptionEntities 出现在标题中的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities *[]MessageEntity
	// ShowCaptionAboveMedia 如果标题必须显示在小组件上方，则传递 True
	ShowCaptionAboveMedia *bool
	// AllowQueries 传递 True 以允许小组件向机器人发送查询
	AllowQueries *bool
	// IsShared 传递 True 以创建共享小组件，之后可以使用 sendSharedWidget 方法再次发送
	IsShared *bool
	// DisableNotification 默默地发送消息。用户将收到无声音的通知
	DisableNotification *bool
	// ProtectContent 保护已发送消息的内容不被转发和保存
	ProtectContent *bool
	// AllowPaidBroadcast 通过 True 允许每秒最多 1000 条消息，忽略广播限制，每条消息收取 0.1 Telegram Stars 的费用。相关星星将从机器人的余额中扣除
	AllowPaidBroadcast *bool
	// MessageEffectID 要添加到消息中的消息效果的唯一标识符；仅供私人聊天
	MessageEffectID *string
	// ReplyParameters 要回复的消息的描述
	ReplyParameters *ReplyParameters
	// ReplyMarkup 附加接口选项。用于内联键盘、自定义回复键盘、删除回复键盘或强制用户回复的说明的 JSON 序列化对象
	ReplyMarkup *ReplyMarkup
}

func (config SendWidgetConfig) method() string { return "sendWidget" }

func (config SendWidgetConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if config.MessageThreadID != nil {
		params["message_thread_id"] = strconv.FormatInt(*config.MessageThreadID, 10)
	}
	params["html"] = config.HTML
	if config.Width != nil {
		params["width"] = strconv.FormatInt(*config.Width, 10)
	}
	if config.Height != nil {
		params["height"] = strconv.FormatInt(*config.Height, 10)
	}
	if config.PublicData != nil {
		params["public_data"] = *config.PublicData
	}
	if config.ChatData != nil {
		params["chat_data"] = *config.ChatData
	}
	if config.Caption != nil {
		params["caption"] = *config.Caption
	}
	if config.ParseMode != nil {
		params["parse_mode"] = *config.ParseMode
	}
	if config.CaptionEntities != nil {
		if err := params.AddInterface("caption_entities", config.CaptionEntities); err != nil {
			return params, err
		}
	}
	if config.ShowCaptionAboveMedia != nil {
		params["show_caption_above_media"] = strconv.FormatBool(*config.ShowCaptionAboveMedia)
	}
	if config.AllowQueries != nil {
		params["allow_queries"] = strconv.FormatBool(*config.AllowQueries)
	}
	if config.IsShared != nil {
		params["is_shared"] = strconv.FormatBool(*config.IsShared)
	}
	if config.DisableNotification != nil {
		params["disable_notification"] = strconv.FormatBool(*config.DisableNotification)
	}
	if config.ProtectContent != nil {
		params["protect_content"] = strconv.FormatBool(*config.ProtectContent)
	}
	if config.AllowPaidBroadcast != nil {
		params["allow_paid_broadcast"] = strconv.FormatBool(*config.AllowPaidBroadcast)
	}
	if config.MessageEffectID != nil {
		params["message_effect_id"] = *config.MessageEffectID
	}
	if config.ReplyParameters != nil {
		if err := params.AddInterface("reply_parameters", config.ReplyParameters); err != nil {
			return params, err
		}
	}
	if config.ReplyMarkup != nil {
		if err := params.AddInterface("reply_markup", config.ReplyMarkup); err != nil {
			return params, err
		}
	}
	return params, nil
}

// SetBusinessAccountBioConfig 是 setBusinessAccountBio 的请求参数。更改托管企业帐户的简介。需要 can_change_bio 业务机器人权限。成功则返回 True
type SetBusinessAccountBioConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// Bio 企业帐户的个人简介的新值； 0-140 个字符
	Bio *string
}

func (config SetBusinessAccountBioConfig) method() string { return "setBusinessAccountBio" }

func (config SetBusinessAccountBioConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	if config.Bio != nil {
		params["bio"] = *config.Bio
	}
	return params, nil
}

// SetBusinessAccountGiftSettingsConfig 是 setBusinessAccountGiftSettings 的请求参数。更改与托管企业帐户中收到的礼物相关的隐私设置。需要 can_change_gift_settings 业务机器人权限。成功则返回 True
type SetBusinessAccountGiftSettingsConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// ShowGiftButton 如果用于向用户或通过企业帐户发送礼物的按钮必须始终显示在输入字段中，则传递 True
	ShowGiftButton bool
	// AcceptedGiftTypes 企业账户接受的礼品类型
	AcceptedGiftTypes AcceptedGiftTypes
}

func (config SetBusinessAccountGiftSettingsConfig) method() string {
	return "setBusinessAccountGiftSettings"
}

func (config SetBusinessAccountGiftSettingsConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["show_gift_button"] = strconv.FormatBool(config.ShowGiftButton)
	if err := params.AddInterface("accepted_gift_types", config.AcceptedGiftTypes); err != nil {
		return params, err
	}
	return params, nil
}

// SetBusinessAccountNameConfig 是 setBusinessAccountName 的请求参数。更改托管企业帐户的名字和姓氏。需要 can_change_name 业务机器人权限。成功则返回 True
type SetBusinessAccountNameConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// FirstName 企业帐户名字的新值； 1-64 个字符
	FirstName string
	// LastName 企业帐户姓氏的新值； 0-64 个字符
	LastName *string
}

func (config SetBusinessAccountNameConfig) method() string { return "setBusinessAccountName" }

func (config SetBusinessAccountNameConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["first_name"] = config.FirstName
	if config.LastName != nil {
		params["last_name"] = *config.LastName
	}
	return params, nil
}

// SetBusinessAccountProfilePhotoConfig 是 setBusinessAccountProfilePhoto 的请求参数。更改托管企业帐户的个人资料照片。需要 can_edit_profile_photo 业务机器人权限。成功则返回 True
type SetBusinessAccountProfilePhotoConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// Photo 要设置的新个人资料照片
	Photo InputProfilePhoto
	// IsPublic 通过 True 可设置公开照片，即使主照片被企业帐户的隐私设置隐藏，该照片也将可见。一个帐户只能拥有一张公开照片
	IsPublic *bool
}

func (config SetBusinessAccountProfilePhotoConfig) method() string {
	return "setBusinessAccountProfilePhoto"
}

func (config SetBusinessAccountProfilePhotoConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	if err := params.AddInterface("photo", config.Photo); err != nil {
		return params, err
	}
	if config.IsPublic != nil {
		params["is_public"] = strconv.FormatBool(*config.IsPublic)
	}
	return params, nil
}

// SetBusinessAccountUsernameConfig 是 setBusinessAccountUsername 的请求参数。更改托管企业帐户的用户名。需要 can_change_username 业务机器人权限。成功则返回 True
type SetBusinessAccountUsernameConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// Username 企业帐户用户名的新值； 0-32 个字符
	Username *string
}

func (config SetBusinessAccountUsernameConfig) method() string { return "setBusinessAccountUsername" }

func (config SetBusinessAccountUsernameConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	if config.Username != nil {
		params["username"] = *config.Username
	}
	return params, nil
}

// SetCustomEmojiStickerSetThumbnailConfig 是 setCustomEmojiStickerSetThumbnail 的请求参数。使用此方法设置自定义表情符号贴纸集的缩略图。成功则返回 True
type SetCustomEmojiStickerSetThumbnailConfig struct {
	// Name 贴纸组名称
	Name string
	// CustomEmojiID 贴纸集中贴纸的自定义表情符号标识符；传递一个空字符串以放置缩略图并使用第一个贴纸作为缩略图
	CustomEmojiID *string
}

func (config SetCustomEmojiStickerSetThumbnailConfig) method() string {
	return "setCustomEmojiStickerSetThumbnail"
}

func (config SetCustomEmojiStickerSetThumbnailConfig) params() (Params, error) {
	params := make(Params)
	params["name"] = config.Name
	if config.CustomEmojiID != nil {
		params["custom_emoji_id"] = *config.CustomEmojiID
	}
	return params, nil
}

// SetManagedBotAccessSettingsConfig 是 setManagedBotAccessSettings 的请求参数。使用此方法更改托管机器人的访问设置。成功则返回 True
type SetManagedBotAccessSettingsConfig struct {
	// UserID 其访问设置将被更改的托管机器人的用户标识符
	UserID int64
	// IsAccessRestricted 如果只有选定的用户可以访问机器人，则传递 True。机器人的所有者始终可以访问它
	IsAccessRestricted bool
	// AddedUserIds JSON 序列化列表，最多包含 10 个用户标识符，这些用户除了所有者之外还可以访问机器人。如果 is_access_restricted 为 False，则忽略
	AddedUserIds *[]int64
}

func (config SetManagedBotAccessSettingsConfig) method() string { return "setManagedBotAccessSettings" }

func (config SetManagedBotAccessSettingsConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	params["is_access_restricted"] = strconv.FormatBool(config.IsAccessRestricted)
	if config.AddedUserIds != nil {
		if err := params.AddInterface("added_user_ids", config.AddedUserIds); err != nil {
			return params, err
		}
	}
	return params, nil
}

// SetMessageReactionConfig 是 setMessageReaction 的请求参数。使用此方法可以更改对消息的所选反应。无法响应某些类型的服务消息。从频道自动转发到其讨论组的消息与频道中的消息具有相同的可用反应。机器人不能使用付费反应。成功则返回 True
type SetMessageReactionConfig struct {
	// ChatID 目标聊天的唯一标识符或目标机器人、超级群或频道的用户名，格式为 @username
	ChatID ChatID
	// MessageID 目标消息的标识符。如果消息属于媒体组，则反应将设置为组中第一条未删除的消息
	MessageID int64
	// Reaction 要在消息上设置的反应类型的 JSON 序列化列表。目前，作为非高级用户，机器人可以为每条消息设置一个反应。如果消息中已存在自定义表情符号反应或聊天管理员明确允许，则可以使用自定义表情符号反应。机器人不能使用付费反应
	Reaction *[]ReactionType
	// IsBig 通过 True 设置带有大动画的反应
	IsBig *bool
}

func (config SetMessageReactionConfig) method() string { return "setMessageReaction" }

func (config SetMessageReactionConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["message_id"] = strconv.FormatInt(config.MessageID, 10)
	if config.Reaction != nil {
		if err := params.AddInterface("reaction", config.Reaction); err != nil {
			return params, err
		}
	}
	if config.IsBig != nil {
		params["is_big"] = strconv.FormatBool(*config.IsBig)
	}
	return params, nil
}

// SetMyDescriptionConfig 是 setMyDescription 的请求参数。使用此方法更改机器人的描述，如果聊天为空，则该描述会显示在与机器人的聊天中。成功则返回 True
type SetMyDescriptionConfig struct {
	// Description 新的机器人描述； 0-512 个字符。传递空字符串以删除给定语言的专用描述
	Description *string
	// LanguageCode 两个字母的 ISO 639-1 语言代码。如果为空，则说明将应用于其语言没有专用说明的所有用户
	LanguageCode *string
}

func (config SetMyDescriptionConfig) method() string { return "setMyDescription" }

func (config SetMyDescriptionConfig) params() (Params, error) {
	params := make(Params)
	if config.Description != nil {
		params["description"] = *config.Description
	}
	if config.LanguageCode != nil {
		params["language_code"] = *config.LanguageCode
	}
	return params, nil
}

// SetMyNameConfig 是 setMyName 的请求参数。使用此方法更改机器人的名称。成功则返回 True
type SetMyNameConfig struct {
	// Name 新机器人名称； 0-64 个字符。传递一个空字符串以删除给定语言的专用名称
	Name *string
	// LanguageCode 两个字母的 ISO 639-1 语言代码。如果为空，则该名称将向其语言没有专用名称的所有用户显示
	LanguageCode *string
}

func (config SetMyNameConfig) method() string { return "setMyName" }

func (config SetMyNameConfig) params() (Params, error) {
	params := make(Params)
	if config.Name != nil {
		params["name"] = *config.Name
	}
	if config.LanguageCode != nil {
		params["language_code"] = *config.LanguageCode
	}
	return params, nil
}

// SetMyProfilePhotoConfig 是 setMyProfilePhoto 的请求参数。更改机器人的个人资料照片。成功则返回 True
type SetMyProfilePhotoConfig struct {
	// Photo 要设置的新个人资料照片
	Photo InputProfilePhoto
}

func (config SetMyProfilePhotoConfig) method() string { return "setMyProfilePhoto" }

func (config SetMyProfilePhotoConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("photo", config.Photo); err != nil {
		return params, err
	}
	return params, nil
}

// SetMySettingsConfig 是 setMySettings 的请求参数。使用此方法更改机器人的设置。未指定的设置保持不变。成功则返回 True
type SetMySettingsConfig struct {
	// SupportsInlineQueries 传递 True 以为机器人启用内联模式，传递 False 以禁用
	SupportsInlineQueries *bool
	// InlineQueryPlaceholder 内联查询的新占位符，显示在输入字段中机器人用户名之后。传递空字符串以使用默认占位符
	InlineQueryPlaceholder *string
	// NeedsInlineQueryLocation 传递 True 以在每次内联查询时请求用户的位置，传递 False 以停止请求
	NeedsInlineQueryLocation *bool
	// InlineFeedbackShareDenominator 机器人接收的所选内联结果份额的分母；机器人每 inline_feedback_share_denominator 个所选结果接收 1 个。必须是 1、10、100 或 1000 之一。传递 0 以停止接收所选内联结果
	InlineFeedbackShareDenominator *int64
	// CanJoinGroups 传递 True 以允许将机器人添加到群组，传递 False 以禁止
	CanJoinGroups *bool
	// CanReadAllGroupMessages 传递 True 以为机器人禁用隐私模式，传递 False 以启用
	CanReadAllGroupMessages *bool
	// CanConnectToBusiness 传递 True 以允许将机器人连接到用户帐户来管理它们，传递 False 以禁止
	CanConnectToBusiness *bool
	// CanManageBots 传递 True 以允许创建由该机器人控制的其他机器人，传递 False 以禁止
	CanManageBots *bool
	// SupportsGuestQueries 传递 True 以允许机器人接收来自其不是成员的聊天的访客查询，传递 False 以禁止
	SupportsGuestQueries *bool
	// SupportsJoinRequestQueries 传递 True 以允许机器人被分配处理加入请求查询，传递 False 以禁止
	SupportsJoinRequestQueries *bool
	// HasTopicsEnabled 传递 True 以在与机器人的私人聊天中启用论坛主题模式，传递 False 以禁用
	HasTopicsEnabled *bool
	// AllowsUsersToCreateTopics 传递 True 以允许用户在与机器人的私人聊天中创建和删除主题，传递 False 以禁止
	AllowsUsersToCreateTopics *bool
	// HasTopicSidebar 传递 True 以在侧边栏中显示与机器人私人聊天中的主题，传递 False 以停止在侧边栏中显示
	HasTopicSidebar *bool
	// CanCommunicateWithBots 传递 True 以允许机器人在群组、私人聊天中以及通过企业帐户与其他机器人通信，传递 False 以禁止
	CanCommunicateWithBots *bool
	// CallbackQueryMode 机器人接收来自其所发消息中按钮的回调查询的模式。必须是“default”（始终使用 message 字段，如果机器人无法访问该消息，则其中为 InaccessibleMessage）、“auto”（如果机器人无法访问该消息，则使用 inline_message_id 字段代替 message 字段；如果消息刚被删除，message 字段仍可能包含不可访问的消息）或“inline”（始终使用 inline_message_id 字段代替 message 字段）之一；对应 JSON 协议字面量依次为 `default`、`auto`、`inline`
	CallbackQueryMode *string
}

func (config SetMySettingsConfig) method() string { return "setMySettings" }

func (config SetMySettingsConfig) params() (Params, error) {
	params := make(Params)
	if config.SupportsInlineQueries != nil {
		params["supports_inline_queries"] = strconv.FormatBool(*config.SupportsInlineQueries)
	}
	if config.InlineQueryPlaceholder != nil {
		params["inline_query_placeholder"] = *config.InlineQueryPlaceholder
	}
	if config.NeedsInlineQueryLocation != nil {
		params["needs_inline_query_location"] = strconv.FormatBool(*config.NeedsInlineQueryLocation)
	}
	if config.InlineFeedbackShareDenominator != nil {
		params["inline_feedback_share_denominator"] = strconv.FormatInt(*config.InlineFeedbackShareDenominator, 10)
	}
	if config.CanJoinGroups != nil {
		params["can_join_groups"] = strconv.FormatBool(*config.CanJoinGroups)
	}
	if config.CanReadAllGroupMessages != nil {
		params["can_read_all_group_messages"] = strconv.FormatBool(*config.CanReadAllGroupMessages)
	}
	if config.CanConnectToBusiness != nil {
		params["can_connect_to_business"] = strconv.FormatBool(*config.CanConnectToBusiness)
	}
	if config.CanManageBots != nil {
		params["can_manage_bots"] = strconv.FormatBool(*config.CanManageBots)
	}
	if config.SupportsGuestQueries != nil {
		params["supports_guest_queries"] = strconv.FormatBool(*config.SupportsGuestQueries)
	}
	if config.SupportsJoinRequestQueries != nil {
		params["supports_join_request_queries"] = strconv.FormatBool(*config.SupportsJoinRequestQueries)
	}
	if config.HasTopicsEnabled != nil {
		params["has_topics_enabled"] = strconv.FormatBool(*config.HasTopicsEnabled)
	}
	if config.AllowsUsersToCreateTopics != nil {
		params["allows_users_to_create_topics"] = strconv.FormatBool(*config.AllowsUsersToCreateTopics)
	}
	if config.HasTopicSidebar != nil {
		params["has_topic_sidebar"] = strconv.FormatBool(*config.HasTopicSidebar)
	}
	if config.CanCommunicateWithBots != nil {
		params["can_communicate_with_bots"] = strconv.FormatBool(*config.CanCommunicateWithBots)
	}
	if config.CallbackQueryMode != nil {
		params["callback_query_mode"] = *config.CallbackQueryMode
	}
	return params, nil
}

// SetMyShortDescriptionConfig 是 setMyShortDescription 的请求参数。使用此方法更改机器人的简短描述，该描述显示在机器人的个人资料页面上，并在用户共享机器人时与链接一起发送。成功则返回 True
type SetMyShortDescriptionConfig struct {
	// ShortDescription 机器人的新简短描述； 0-120 个字符。传递一个空字符串以删除给定语言的专用简短描述
	ShortDescription *string
	// LanguageCode 两个字母的 ISO 639-1 语言代码。如果为空，则简短描述将应用于其语言没有专用简短描述的所有用户
	LanguageCode *string
}

func (config SetMyShortDescriptionConfig) method() string { return "setMyShortDescription" }

func (config SetMyShortDescriptionConfig) params() (Params, error) {
	params := make(Params)
	if config.ShortDescription != nil {
		params["short_description"] = *config.ShortDescription
	}
	if config.LanguageCode != nil {
		params["language_code"] = *config.LanguageCode
	}
	return params, nil
}

// SetPassportDataErrorsConfig 是 setPassportDataErrors 的请求参数。通知用户他们提供的某些 Telegram Passport 元素包含错误。在错误得到修复之前，用户将无法重新向您提交护照（您返回错误的字段的内容必须更改）。成功则返回 True
type SetPassportDataErrorsConfig struct {
	// UserID 用户标识符
	UserID int64
	// Errors 描述错误的 JSON 序列化数组
	Errors []PassportElementError
}

func (config SetPassportDataErrorsConfig) method() string { return "setPassportDataErrors" }

func (config SetPassportDataErrorsConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	if err := params.AddInterface("errors", config.Errors); err != nil {
		return params, err
	}
	return params, nil
}

// SetStickerEmojiListConfig 是 setStickerEmojiList 的请求参数。使用此方法可以更改分配给常规或自定义表情符号贴纸的表情符号列表。该贴纸必须属于机器人创建的贴纸集。成功则返回 True
type SetStickerEmojiListConfig struct {
	// Sticker 贴纸的文件标识符
	Sticker string
	// EmojiList 与贴纸关联的 1-20 个表情符号的 JSON 序列化列表
	EmojiList []string
}

func (config SetStickerEmojiListConfig) method() string { return "setStickerEmojiList" }

func (config SetStickerEmojiListConfig) params() (Params, error) {
	params := make(Params)
	params["sticker"] = config.Sticker
	if err := params.AddInterface("emoji_list", config.EmojiList); err != nil {
		return params, err
	}
	return params, nil
}

// SetStickerKeywordsConfig 是 setStickerKeywords 的请求参数。使用此方法可以更改分配给常规或自定义表情符号贴纸的搜索关键字。该贴纸必须属于机器人创建的贴纸集。成功则返回 True
type SetStickerKeywordsConfig struct {
	// Sticker 贴纸的文件标识符
	Sticker string
	// Keywords 贴纸的 0-20 个搜索关键字的 JSON 序列化列表，总长度最多 64 个字符
	Keywords *[]string
}

func (config SetStickerKeywordsConfig) method() string { return "setStickerKeywords" }

func (config SetStickerKeywordsConfig) params() (Params, error) {
	params := make(Params)
	params["sticker"] = config.Sticker
	if config.Keywords != nil {
		if err := params.AddInterface("keywords", config.Keywords); err != nil {
			return params, err
		}
	}
	return params, nil
}

// SetStickerMaskPositionConfig 是 setStickerMaskPosition 的请求参数。使用此方法可以更改蒙版贴纸的蒙版位置。该贴纸必须属于机器人创建的贴纸集。成功则返回 True
type SetStickerMaskPositionConfig struct {
	// Sticker 贴纸的文件标识符
	Sticker string
	// MaskPosition 一个 JSON 序列化对象，其中包含面罩应放置在脸上的位置。省略该参数可删除掩码位置
	MaskPosition *MaskPosition
}

func (config SetStickerMaskPositionConfig) method() string { return "setStickerMaskPosition" }

func (config SetStickerMaskPositionConfig) params() (Params, error) {
	params := make(Params)
	params["sticker"] = config.Sticker
	if config.MaskPosition != nil {
		if err := params.AddInterface("mask_position", config.MaskPosition); err != nil {
			return params, err
		}
	}
	return params, nil
}

// SetStickerSetThumbnailConfig 是 setStickerSetThumbnail 的请求参数。使用此方法设置常规或蒙版贴纸集的缩略图。缩略图文件的格式必须与集合中贴纸的格式匹配。成功则返回 True
type SetStickerSetThumbnailConfig struct {
	// Name 贴纸组名称
	Name string
	// UserID 贴纸集所有者的用户标识符
	UserID int64
	// Thumbnail 带有缩略图的 .WEBP 或 .PNG 图像的大小必须达到 128 KB，并且宽度和高度恰好为 100 像素，或者缩略图大小达到 32 KB 的 .TGS 动画（有关动画贴纸技术要求，请参阅 https://core.telegram.org/stickers#animation-requirements），或者缩略图达到 32 KB 的 .WEBM 视频尺寸；请参阅 https://core.telegram.org/stickers#video-requirements 了解视频贴纸技术要求。将 file_id 作为字符串传递以发送 Telegram 服务器上已存在的文件，将 HTTP URL 作为字符串传递给 Telegram 以从互联网获取文件，或使用 multipart/form-data 上传新文件。有关发送文件的更多信息»。动画和视频贴纸集缩略图无法通过 HTTP URL 上传。如果省略，则会删除缩略图并使用第一个贴纸作为缩略图
	Thumbnail RequestFileData
	// Format 缩略图的格式必须是“静态”（对于 .WEBP 或 .PNG 图像）、“动画”（对于 .TGS 动画）或“视频”（对于 .WEBM 视频）之一；对应 JSON 协议字面量依次为 `static`、`animated`、`video`
	Format string
}

func (config SetStickerSetThumbnailConfig) method() string { return "setStickerSetThumbnail" }

func (config SetStickerSetThumbnailConfig) params() (Params, error) {
	params := make(Params)
	params["name"] = config.Name
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	params["format"] = config.Format
	return params, nil
}

func (config SetStickerSetThumbnailConfig) files() []RequestFile {
	files := []RequestFile{}
	if config.Thumbnail != nil {
		files = append(files, RequestFile{Name: "thumbnail", Data: config.Thumbnail})
	}
	return files
}

// SetStickerSetTitleConfig 是 setStickerSetTitle 的请求参数。使用此方法设置创建的贴纸集的标题。成功则返回 True
type SetStickerSetTitleConfig struct {
	// Name 贴纸组名称
	Name string
	// Title 贴纸集标题，1-64 个字符
	Title string
}

func (config SetStickerSetTitleConfig) method() string { return "setStickerSetTitle" }

func (config SetStickerSetTitleConfig) params() (Params, error) {
	params := make(Params)
	params["name"] = config.Name
	params["title"] = config.Title
	return params, nil
}

// SetUserEmojiStatusConfig 是 setUserEmojiStatus 的请求参数。更改给定用户的表情符号状态，该用户之前允许机器人通过迷你应用程序方法 requestEmojiStatusAccess 管理其表情符号状态。成功则返回 True
type SetUserEmojiStatusConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
	// EmojiStatusCustomEmojiID 要设置的表情符号状态的自定义表情符号标识符。传递一个空字符串以删除状态
	EmojiStatusCustomEmojiID *string
	// EmojiStatusExpirationDate 表情符号状态的到期日期（如果有）
	EmojiStatusExpirationDate *int64
}

func (config SetUserEmojiStatusConfig) method() string { return "setUserEmojiStatus" }

func (config SetUserEmojiStatusConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	if config.EmojiStatusCustomEmojiID != nil {
		params["emoji_status_custom_emoji_id"] = *config.EmojiStatusCustomEmojiID
	}
	if config.EmojiStatusExpirationDate != nil {
		params["emoji_status_expiration_date"] = strconv.FormatInt(*config.EmojiStatusExpirationDate, 10)
	}
	return params, nil
}

// TransferBusinessAccountStarsConfig 是 transferBusinessAccountStars 的请求参数。将 Telegram Stars 从企业帐户余额转移到机器人的余额。需要 can_transfer_stars 业务机器人权限。成功则返回 True
type TransferBusinessAccountStarsConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// StarCount 要转移的 Telegram Star 数量； 1-10000
	StarCount int64
}

func (config TransferBusinessAccountStarsConfig) method() string {
	return "transferBusinessAccountStars"
}

func (config TransferBusinessAccountStarsConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["star_count"] = strconv.FormatInt(config.StarCount, 10)
	return params, nil
}

// TransferGiftConfig 是 transferGift 的请求参数。将拥有的独特礼物转让给其他用户。需要 can_transfer_and_upgrade_gifts 业务机器人权限。如果转账已付款，则需要 can_transfer_stars 业务机器人权限。成功则返回 True
type TransferGiftConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// OwnedGiftID 应转让的常规礼物的唯一标识符
	OwnedGiftID string
	// NewOwnerChatID 拥有礼物的聊天的唯一标识符。聊天必须在过去 24 小时内处于活动状态
	NewOwnerChatID int64
	// StarCount 从企业账户余额转账时支付的 Telegram Stars 金额。如果是肯定的，则需要 can_transfer_stars 业务机器人权限
	StarCount *int64
}

func (config TransferGiftConfig) method() string { return "transferGift" }

func (config TransferGiftConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["owned_gift_id"] = config.OwnedGiftID
	params["new_owner_chat_id"] = strconv.FormatInt(config.NewOwnerChatID, 10)
	if config.StarCount != nil {
		params["star_count"] = strconv.FormatInt(*config.StarCount, 10)
	}
	return params, nil
}

// UnhideGeneralForumTopicConfig 是 unhideGeneralForumTopic 的请求参数。使用此方法可以取消隐藏论坛超级群聊中的“常规”主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。成功则返回 True
type UnhideGeneralForumTopicConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
}

func (config UnhideGeneralForumTopicConfig) method() string { return "unhideGeneralForumTopic" }

func (config UnhideGeneralForumTopicConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	return params, nil
}

// UnpinAllForumTopicMessagesConfig 是 unpinAllForumTopicMessages 的请求参数。使用此方法可清除论坛超级群聊或与用户的私人聊天中论坛主题中的固定消息列表。在超级群聊天的情况下，机器人必须是聊天中的管理员才能正常工作，并且必须在超级群中拥有 can_pin_messages 管理员权限。成功则返回 True
type UnpinAllForumTopicMessagesConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
	// MessageThreadID 论坛主题的目标消息线程的唯一标识符
	MessageThreadID int64
}

func (config UnpinAllForumTopicMessagesConfig) method() string { return "unpinAllForumTopicMessages" }

func (config UnpinAllForumTopicMessagesConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	params["message_thread_id"] = strconv.FormatInt(config.MessageThreadID, 10)
	return params, nil
}

// UnpinAllGeneralForumTopicMessagesConfig 是 unpinAllGeneralForumTopicMessages 的请求参数。使用此方法可以清除常规论坛主题中固定消息的列表。机器人必须是聊天中的管理员才能正常工作，并且必须在超级群中拥有 can_pin_messages 管理员权限。成功则返回 True
type UnpinAllGeneralForumTopicMessagesConfig struct {
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username
	ChatID ChatID
}

func (config UnpinAllGeneralForumTopicMessagesConfig) method() string {
	return "unpinAllGeneralForumTopicMessages"
}

func (config UnpinAllGeneralForumTopicMessagesConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	return params, nil
}

// UpgradeGiftConfig 是 upgradeGift 的请求参数。将给定的常规礼物升级为独特的礼物。需要 can_transfer_and_upgrade_gifts 业务机器人权限。如果升级已付费，还需要 can_transfer_stars 业务机器人。成功则返回 True
type UpgradeGiftConfig struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string
	// OwnedGiftID 应升级为唯一礼物的常规礼物的唯一标识符
	OwnedGiftID string
	// KeepOriginalDetails 通过True，在升级后的礼物中保留原来的礼物文字、发送者和接收者
	KeepOriginalDetails *bool
	// StarCount 从企业账户余额中支付升级所需的 Telegram Stars 金额。如果gift.prepaid_upgrade_star_count > 0，则传递0，否则需要can_transfer_stars业务机器人权限，并且必须传递gift.upgrade_star_count
	StarCount *int64
}

func (config UpgradeGiftConfig) method() string { return "upgradeGift" }

func (config UpgradeGiftConfig) params() (Params, error) {
	params := make(Params)
	params["business_connection_id"] = config.BusinessConnectionID
	params["owned_gift_id"] = config.OwnedGiftID
	if config.KeepOriginalDetails != nil {
		params["keep_original_details"] = strconv.FormatBool(*config.KeepOriginalDetails)
	}
	if config.StarCount != nil {
		params["star_count"] = strconv.FormatInt(*config.StarCount, 10)
	}
	return params, nil
}

// VerifyChatConfig 是 verifyChat 的请求参数。代表机器人所代表的组织验证聊天。成功则返回 True
type VerifyChatConfig struct {
	// ChatID 目标聊天的唯一标识符或目标机器人、超级群或频道的用户名，格式为 @username。无法验证频道私信聊天
	ChatID ChatID
	// CustomDescription 用于验证的自定义描述； 0-70 个字符。如果不允许组织提供自定义验证描述，则必须为空
	CustomDescription *string
	// CustomDescriptionParseMode 解析自定义描述中实体的模式。有关更多详细信息，请参阅格式选项。仅支持“text_link”实体
	CustomDescriptionParseMode *string
	// CustomDescriptionEntities 出现在自定义描述中的特殊实体的 JSON 序列化列表，可以指定它而不是 custom_description_parse_mode。仅支持“text_link”实体
	CustomDescriptionEntities *[]MessageEntity
}

func (config VerifyChatConfig) method() string { return "verifyChat" }

func (config VerifyChatConfig) params() (Params, error) {
	params := make(Params)
	if err := params.AddInterface("chat_id", config.ChatID); err != nil {
		return params, err
	}
	if config.CustomDescription != nil {
		params["custom_description"] = *config.CustomDescription
	}
	if config.CustomDescriptionParseMode != nil {
		params["custom_description_parse_mode"] = *config.CustomDescriptionParseMode
	}
	if config.CustomDescriptionEntities != nil {
		if err := params.AddInterface("custom_description_entities", config.CustomDescriptionEntities); err != nil {
			return params, err
		}
	}
	return params, nil
}

// VerifyUserConfig 是 verifyUser 的请求参数。代表机器人所代表的组织验证用户。成功则返回 True
type VerifyUserConfig struct {
	// UserID 目标用户的唯一标识符
	UserID int64
	// CustomDescription 用于验证的自定义描述； 0-70 个字符。如果不允许组织提供自定义验证描述，则必须为空
	CustomDescription *string
	// CustomDescriptionParseMode 解析自定义描述中实体的模式。有关更多详细信息，请参阅格式选项。仅支持“text_link”实体
	CustomDescriptionParseMode *string
	// CustomDescriptionEntities 出现在自定义描述中的特殊实体的 JSON 序列化列表，可以指定它而不是 custom_description_parse_mode。仅支持“text_link”实体
	CustomDescriptionEntities *[]MessageEntity
}

func (config VerifyUserConfig) method() string { return "verifyUser" }

func (config VerifyUserConfig) params() (Params, error) {
	params := make(Params)
	params["user_id"] = strconv.FormatInt(config.UserID, 10)
	if config.CustomDescription != nil {
		params["custom_description"] = *config.CustomDescription
	}
	if config.CustomDescriptionParseMode != nil {
		params["custom_description_parse_mode"] = *config.CustomDescriptionParseMode
	}
	if config.CustomDescriptionEntities != nil {
		if err := params.AddInterface("custom_description_entities", config.CustomDescriptionEntities); err != nil {
			return params, err
		}
	}
	return params, nil
}
