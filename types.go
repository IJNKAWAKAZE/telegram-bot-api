package tgbotapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"time"
)

// APIResponse 是来自 Telegram API 的响应，其结果以原始形式存储。
type APIResponse struct {
	// Ok 如果一切正常（商品可用等）并且机器人已准备好继续处理订单，请指定 True。如果有任何问题，请使用 False
	Ok bool `json:"ok"`
	// Result 查询的结果。必须是“批准”以允许用户加入聊天，“拒绝”以禁止用户加入聊天，或“排队”以将决定留给其他管理员；对应 JSON 协议字面量依次为 `approve`、`decline`、`queue`
	Result json.RawMessage `json:"result,omitempty"`
	// ErrorCode 字段说明待补充。
	ErrorCode int `json:"error_code,omitempty"`
	// Description 命令的描述； 1-256 个字符
	Description string `json:"description,omitempty"`
	// Parameters 字段说明待补充。
	Parameters *ResponseParameters `json:"parameters,omitempty"`
}

// Error 是包含 Telegram API 返回的额外信息的错误。
type Error struct {
	// Code 字段说明待补充。
	Code int
	// Message 可选。业务介绍的消息文本
	Message string
	// ResponseParameters 嵌入基础配置。
	ResponseParameters
}

// Error 返回错误消息字符串。
func (e Error) Error() string {
	return e.Message
}

// Update 该对象代表传入的更新。任何给定更新中最多可以出现一个可选字段
type Update struct {
	// UpdateID 更新的唯一标识符。更新标识符从某个正数开始，依次递增。如果您使用 Webhooks，此标识符会变得特别方便，
	// 因为它允许您忽略重复的更新或在更新顺序发生混乱时恢复正确的更新顺序。如果至少一周没有新的更新，则将随机选择下一次更新的标识符，而不是顺序选择
	UpdateID int64 `json:"update_id"`
	// Message 可选。任何类型的新传入消息 - 文本、照片、贴纸等
	Message *Message `json:"message,omitempty"`
	// GuestMessage 可选。新客人留言。机器人可以使用 Message.guest_query_id 字段和 answerGuestQuery
	// 方法发送消息作为响应
	GuestMessage *Message `json:"guest_message,omitempty"`
	// EditedMessage 可选。机器人已知且已编辑的消息的新版本。此更新有时可能是由机器人不可用或未主动使用的消息字段更改触发的
	EditedMessage *Message `json:"edited_message,omitempty"`
	// ChannelPost 可选。任何类型的新传入频道帖子 - 文本、照片、贴纸等
	ChannelPost *Message `json:"channel_post,omitempty"`
	// EditedChannelPost 可选。机器人已知且已编辑的频道帖子的新版本。此更新有时可能是由机器人不可用或未主动使用的消息字段更改触发的
	EditedChannelPost *Message `json:"edited_channel_post,omitempty"`
	// InlineQuery 可选。新传入的内联查询
	InlineQuery *InlineQuery `json:"inline_query,omitempty"`
	// ChosenInlineResult 可选。用户选择并发送给其聊天伙伴的内联查询的结果。请参阅我们有关反馈收集的文档，了解有关如何为您的机器人启用这些更新的详细信息
	ChosenInlineResult *ChosenInlineResult `json:"chosen_inline_result,omitempty"`
	// CallbackQuery 可选。新传入回调查询
	CallbackQuery *CallbackQuery `json:"callback_query,omitempty"`
	// WidgetQuery 可选。来自机器人发送或通过机器人发送的消息中的小组件的新传入查询
	WidgetQuery *WidgetQuery `json:"widget_query,omitempty"`
	// SharedWidgetQuery 可选。来自带有共享小组件的转发消息的新传入查询
	SharedWidgetQuery *SharedWidgetQuery `json:"shared_widget_query,omitempty"`
	// ShippingQuery 可选。新的传入运输查询。仅适用于灵活价格的发票
	ShippingQuery *ShippingQuery `json:"shipping_query,omitempty"`
	// PreCheckoutQuery 可选。新传入的预结账查询。包含有关结帐的完整信息
	PreCheckoutQuery *PreCheckoutQuery `json:"pre_checkout_query,omitempty"`
	// Poll 可选。新的民意调查状态。机器人仅接收有关手动停止的民意调查和由机器人发送的民意调查的更新
	Poll *Poll `json:"poll,omitempty"`
	// PollAnswer 可选。用户在非匿名投票中更改了答案。机器人仅在机器人本身发送的民意调查中收到新选票
	PollAnswer *PollAnswer `json:"poll_answer,omitempty"`
	// MyChatMember 可选。机器人的聊天成员状态已在聊天中更新。对于私人聊天，仅当机器人被用户阻止或取消阻止时才会收到此更新
	MyChatMember *ChatMemberUpdated `json:"my_chat_member,omitempty"`
	// ChatMember 可选。聊天成员的状态已在聊天中更新。机器人必须是聊天中的管理员，并且必须在 allowed_updates
	// 列表中显式指定“chat_member”才能接收这些更新
	ChatMember *ChatMemberUpdated `json:"chat_member,omitempty"`
	// ChatJoinRequest 可选。加入聊天的请求已发送。机器人必须在聊天中拥有 can_invite_users 管理员权限才能接收这些更新
	ChatJoinRequest *ChatJoinRequest `json:"chat_join_request,omitempty"`
	// BusinessConnection 可选。机器人已连接到企业帐户或与企业帐户断开连接，或者用户编辑了与机器人的现有连接
	BusinessConnection *BusinessConnection `json:"business_connection,omitempty"`
	// BusinessMessage 可选。来自关联企业帐户的新消息
	BusinessMessage *Message `json:"business_message,omitempty"`
	// EditedBusinessMessage 可选。来自已连接企业帐户的消息的新版本
	EditedBusinessMessage *Message `json:"edited_business_message,omitempty"`
	// DeletedBusinessMessages 可选。消息已从关联的企业帐户中删除
	DeletedBusinessMessages *BusinessMessagesDeleted `json:"deleted_business_messages,omitempty"`
	// MessageReaction 可选。用户更改了对消息的反应。机器人必须是聊天中的管理员，并且必须在 allowed_updates 列表中显式指定 “message_reaction” 才能接收这些更新。机器人设置的反应不会收到更新
	MessageReaction *MessageReactionUpdated `json:"message_reaction,omitempty"`
	// MessageReactionCount 可选。对带有匿名反应的消息的反应已更改。机器人必须是聊天中的管理员，并且必须在 allowed_updates 列表中显式指定 “message_reaction_count” 才能接收这些更新。更新会被分组，并且可以延迟最多几分钟发送
	MessageReactionCount *MessageReactionCountUpdated `json:"message_reaction_count,omitempty"`
	// PurchasedPaidMedia 可选。用户在非频道聊天中使用机器人发送的非空负载购买了付费媒体
	PurchasedPaidMedia *PaidMediaPurchased `json:"purchased_paid_media,omitempty"`
	// ChatBoost 可选。添加或更改了聊天增强功能。机器人必须是聊天中的管理员才能接收这些更新
	ChatBoost *ChatBoostUpdated `json:"chat_boost,omitempty"`
	// RemovedChatBoost 可选。聊天中的提升已被删除。机器人必须是聊天中的管理员才能接收这些更新
	RemovedChatBoost *ChatBoostRemoved `json:"removed_chat_boost,omitempty"`
	// ManagedBot 可选。创建了新机器人以由该机器人管理，或者托管机器人的令牌或所有者已更改
	ManagedBot *ManagedBotUpdated `json:"managed_bot,omitempty"`
	// Subscription 可选。用户付费订阅已更改
	Subscription *BotSubscriptionUpdated `json:"subscription,omitempty"`
	// StoppedMessageGeneration 可选。用户要求机器人停止生成消息
	StoppedMessageGeneration *MessageGenerationStopped `json:"stopped_message_generation,omitempty"`
}

// SentFrom 返回发送更新的用户。如果 Telegram 未在更新对象中提供用户信息，则返回 nil。
func (u *Update) SentFrom() *User {
	switch {
	case u.Message != nil:
		return u.Message.From
	case u.GuestMessage != nil:
		return u.GuestMessage.From
	case u.EditedMessage != nil:
		return u.EditedMessage.From
	case u.InlineQuery != nil:
		return u.InlineQuery.From
	case u.ChosenInlineResult != nil:
		return u.ChosenInlineResult.From
	case u.CallbackQuery != nil:
		return u.CallbackQuery.From
	case u.WidgetQuery != nil:
		return u.WidgetQuery.From
	case u.SharedWidgetQuery != nil:
		return u.SharedWidgetQuery.From
	case u.ShippingQuery != nil:
		return u.ShippingQuery.From
	case u.PreCheckoutQuery != nil:
		return u.PreCheckoutQuery.From
	default:
		return nil
	}
}

// CallbackData 返回回调查询数据（如果存在）。
func (u *Update) CallbackData() string {
	if u.CallbackQuery != nil {
		return u.CallbackQuery.Data
	}
	return ""
}

// FromChat 返回发生更新的聊天。
func (u *Update) FromChat() *Chat {
	switch {
	case u.Message != nil:
		return u.Message.Chat
	case u.GuestMessage != nil:
		return u.GuestMessage.Chat
	case u.EditedMessage != nil:
		return u.EditedMessage.Chat
	case u.ChannelPost != nil:
		return u.ChannelPost.Chat
	case u.EditedChannelPost != nil:
		return u.EditedChannelPost.Chat
	case u.CallbackQuery != nil && u.CallbackQuery.Message != nil:
		return u.CallbackQuery.Message.Chat
	case u.WidgetQuery != nil && u.WidgetQuery.Chat != nil:
		return u.WidgetQuery.Chat
	case u.StoppedMessageGeneration != nil:
		return &u.StoppedMessageGeneration.Chat
	default:
		return nil
	}
}

// ChatID 返回发生更新的聊天 ID；无法确定时返回 0。
func (u *Update) ChatID() int64 {
	if u == nil {
		return 0
	}
	if chat := u.FromChat(); chat != nil {
		return chat.ID
	}
	return 0
}

// UserID 返回触发更新的用户 ID；无法确定时返回 0。
func (u *Update) UserID() int64 {
	if u == nil {
		return 0
	}
	if user := u.SentFrom(); user != nil {
		return user.ID
	}
	return 0
}

// MessageID 返回更新中消息的 ID；无法确定时返回 0。
func (u *Update) MessageID() int64 {
	if u == nil {
		return 0
	}

	switch {
	case u.Message != nil:
		return u.Message.MessageID
	case u.GuestMessage != nil:
		return u.GuestMessage.MessageID
	case u.EditedMessage != nil:
		return u.EditedMessage.MessageID
	case u.ChannelPost != nil:
		return u.ChannelPost.MessageID
	case u.EditedChannelPost != nil:
		return u.EditedChannelPost.MessageID
	case u.BusinessMessage != nil:
		return u.BusinessMessage.MessageID
	case u.EditedBusinessMessage != nil:
		return u.EditedBusinessMessage.MessageID
	case u.CallbackQuery != nil && u.CallbackQuery.Message != nil:
		return u.CallbackQuery.Message.MessageID
	default:
		return 0
	}
}

// UpdatesChannel 是获取更新的通道。
type UpdatesChannel <-chan Update

// Clear 丢弃所有未处理的传入更新。
func (ch UpdatesChannel) Clear() {
	for len(ch) != 0 {
		<-ch
	}
}

// BotFullInfo 该对象包含机器人自身的完整信息，由 getMe 返回
type BotFullInfo struct {
	// ID 该机器人的唯一标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此 64
	// 位整数或双精度浮点类型可以安全地存储该标识符
	ID int64 `json:"id"`
	// IsBot 始终为 True
	IsBot bool `json:"is_bot"`
	// FirstName 机器人的名字
	FirstName string `json:"first_name"`
	// UserName 可选。机器人的用户名
	UserName string `json:"username,omitempty"`
	// ActiveUsernames 可选。如果非空，则为机器人所有活跃用户名的列表
	ActiveUsernames []string `json:"active_usernames,omitempty"`
	// CanJoinGroups 当机器人可以被添加到群组
	CanJoinGroups bool `json:"can_join_groups"`
	// CanReadAllGroupMessages 当机器人禁用了隐私模式
	CanReadAllGroupMessages bool `json:"can_read_all_group_messages"`
	// SupportsGuestQueries 当机器人支持来自其不是成员的聊天的访客查询
	SupportsGuestQueries bool `json:"supports_guest_queries"`
	// SupportsInlineQueries 当机器人支持内联查询
	SupportsInlineQueries bool `json:"supports_inline_queries"`
	// InlineQueryPlaceholder 可选。内联查询的占位符，显示在输入字段中机器人用户名之后；如果使用默认占位符则省略
	InlineQueryPlaceholder string `json:"inline_query_placeholder,omitempty"`
	// NeedsInlineQueryLocation 当机器人在每次内联查询时都请求用户的位置
	NeedsInlineQueryLocation bool `json:"needs_inline_query_location"`
	// CanConnectToBusiness 当机器人可以连接到用户帐户来管理它
	CanConnectToBusiness bool `json:"can_connect_to_business"`
	// HasMainWebApp 当机器人有一个主 Web 应用程序
	HasMainWebApp bool `json:"has_main_web_app"`
	// HasTopicsEnabled 当机器人在私人聊天中启用了论坛主题模式
	HasTopicsEnabled bool `json:"has_topics_enabled"`
	// AllowsUsersToCreateTopics 当机器人允许用户在私人聊天中创建和删除主题
	AllowsUsersToCreateTopics bool `json:"allows_users_to_create_topics"`
	// HasTopicSidebar 当与机器人的私人聊天中的主题显示在侧边栏中
	HasTopicSidebar bool `json:"has_topic_sidebar"`
	// CanManageBots 当可以创建由该机器人控制的其他机器人
	CanManageBots bool `json:"can_manage_bots"`
	// SupportsJoinRequestQueries 当机器人支持加入请求查询并且可以被分配来处理它们
	SupportsJoinRequestQueries bool `json:"supports_join_request_queries"`
}

// User 该对象代表 Telegram 用户或机器人
type User struct {
	// ID 该用户或机器人的唯一标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此 64
	// 位整数或双精度浮点类型可以安全地存储该标识符
	ID int64 `json:"id"`
	// IsBot 是的，如果该用户是机器人
	IsBot bool `json:"is_bot,omitempty"`
	// IsPremium 可选。当该用户是 Telegram Premium 用户
	IsPremium bool `json:"is_premium,omitempty"`
	// FirstName 用户或机器人的名字
	FirstName string `json:"first_name"`
	// LastName 可选。用户或机器人的姓氏
	LastName string `json:"last_name,omitempty"`
	// Username 可选。用户或机器人的用户名
	UserName string `json:"username,omitempty"`
	// LanguageCode 可选。用户语言的 IETF 语言标签。更多信息：https://en.wikipedia.org/wiki/IETF_language_tag
	LanguageCode string `json:"language_code,omitempty"`
	// AddedToAttachmentMenu 可选。当该用户将机器人添加到附件菜单
	AddedToAttachmentMenu bool `json:"added_to_attachment_menu,omitempty"`
}

// String 显示用户的简单文本版本。
//
// 通常是用户的用户名；如果没有用户名，则回退到可用的
// 名字或姓氏。
func (u *User) String() string {
	if u == nil {
		return ""
	}
	if u.UserName != "" {
		return u.UserName
	}

	name := u.FirstName
	if u.LastName != "" {
		name += " " + u.LastName
	}

	return name
}

// Chat 该对象代表一次聊天
type Chat struct {
	// ID 此聊天的唯一标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号 64
	// 位整数或双精度浮点类型可以安全地存储此标识符
	ID int64 `json:"id"`
	// Type 聊天类型，可以是“私人”、“群组”、“超级群组”或“频道”；对应 JSON 协议字面量依次为 `private`、`group`、`supergroup`、`channel`
	Type string `json:"type"`
	// Title 可选。标题，适用于超级群组、频道和群聊
	Title string `json:"title,omitempty"`
	// Username 可选。用户名，用于私人聊天、超级群和频道（如果有）
	UserName string `json:"username,omitempty"`
	// FirstName 可选。私人聊天中对方的名字
	FirstName string `json:"first_name,omitempty"`
	// LastName 可选。私人聊天中对方的姓氏
	LastName string `json:"last_name,omitempty"`
	// IsForum 可选。当超级群聊天是论坛（已启用主题）
	IsForum bool `json:"is_forum,omitempty"`
	// IsDirectMessages 可选。当聊天是某个频道的私信聊天
	IsDirectMessages bool `json:"is_direct_messages,omitempty"`
	// Photo 聊天照片。仅通过 getChat 返回。
	Photo *ChatPhoto `json:"photo"`
	// Bio 私人聊天中对方的个人简介。仅通过 getChat 返回。
	Bio string `json:"bio,omitempty"`
	// 如果对方的隐私设置在
	// 私人聊天仅允许在聊天中使用 tg://user?id=<user_id> 链接
	// 与用户。仅在 getChat 中返回。
	//
	// 可选
	HasPrivateForwards bool `json:"has_private_forwards,omitempty"`
	// Description 群组、超级群和频道的聊天描述。
	Description string `json:"description,omitempty"`
	// InviteLink 群组、超级群和频道的聊天邀请链接。
	InviteLink string `json:"invite_link,omitempty"`
	// PinnedMessage 是固定消息，适用于组、超级组和频道
	//
	// 可选的
	PinnedMessage *Message `json:"pinned_message,omitempty"`
	// Permissions 用于新用户权限的 JSON 序列化对象
	Permissions *ChatPermissions `json:"permissions,omitempty"`
	// SlowModeDelay 用于超组，之间允许的最小延迟
	// 每个非特权用户发送的连续消息。仅返回于
	// 获取聊天。
	//
	// 可选
	SlowModeDelay int `json:"slow_mode_delay,omitempty"`
	// MessageAutoDeleteTime 是所有消息发送到
	// 聊天记录将被自动删除；几秒钟内。仅在 getChat 中返回。
	//
	// 可选
	MessageAutoDeleteTime int `json:"message_auto_delete_time,omitempty"`
	// 如果无法转发聊天消息，则 HasProtectedContent 为 true
	// 到其他聊天。仅在 getChat 中返回。
	//
	// 可选
	HasProtectedContent bool `json:"has_protected_content,omitempty"`
	// StickerSetName 超级群当前群组贴纸集的名称。仅通过 getChat 返回。
	StickerSetName string `json:"sticker_set_name,omitempty"`
	// 如果机器人可以更改群组贴纸集，则 CanSetStickerSet 为 true。
	// 仅在 getChat 中返回。
	//
	// 可选
	CanSetStickerSet bool `json:"can_set_sticker_set,omitempty"`
	// LinkedChatID 是链接聊天的唯一标识符，即
	// 频道的讨论组标识符，反之亦然；对于超群
	// 和频道聊天。
	//
	// 可选
	LinkedChatID int64 `json:"linked_chat_id,omitempty"`
	// Location是针对超组的，超组所在的位置
	// 连接。仅在 getChat 中返回。
	//
	// 可选
	Location *ChatLocation `json:"location,omitempty"`
}

// IsPrivate 返回聊天是否为私人对话。
func (c Chat) IsPrivate() bool {
	return c.Type == "private"
}

// IsGroup 返回聊天是否为群组。
func (c Chat) IsGroup() bool {
	return c.Type == "group"
}

// IsSuperGroup 返回聊天是否为超级群。
func (c Chat) IsSuperGroup() bool {
	return c.Type == "supergroup"
}

// IsChannel 返回聊天是否为频道。
func (c Chat) IsChannel() bool {
	return c.Type == "channel"
}

// ChatConfig 返回聊天相关方法的 ChatConfig 结构。
func (c Chat) ChatConfig() ChatConfig {
	return ChatConfig{ChatID: c.ID}
}

// Message 该对象代表一条消息
type Message struct {
	// MessageID 此聊天中的唯一消息标识符； 0 表示短暂消息。在特定情况下（例如，发送到大型聊天的包含视频的消息），服务器可能会自动安排消息而不是立即发送。
	// 在这种情况下，该字段将为 0，并且相关消息在实际发送之前将不可用
	MessageID int64 `json:"message_id"`
	// From 可选。消息的发送者；对于发送到通道的消息可能为空。为了向后兼容，如果消息是代表聊天发送的，则该字段包含非频道聊天中的假发件人用户
	From *User `json:"from,omitempty"`
	// SenderChat 可选。代表聊天时发送消息的发送者。例如，超级群本身用于由其匿名管理员发送的消息，或者链接频道用于自动转发到该频道的讨论组的消息。为了向后兼容，
	// 如果消息是代表聊天发送的，则来自的字段将包含非频道聊天中的假发件人用户
	SenderChat *Chat `json:"sender_chat,omitempty"`
	// SenderTag 可选。消息发送者的标签或自定义标题；仅适用于超级群
	SenderTag string `json:"sender_tag,omitempty"`
	// Date 以 Unix 时间发送消息的日期。它始终是一个正数，表示有效日期
	Date int64 `json:"date"`
	// Chat 聊天消息所属
	Chat *Chat `json:"chat"`
	// GuestQueryID 可选。访客查询的唯一标识符。将此标识符与answerGuestQuery 方法结合使用来发送响应消息。如果非空，
	// 则该消息属于调用访客机器人的聊天，该聊天可能与共享相同标识符的其他现有机器人聊天不一致
	GuestQueryID string `json:"guest_query_id,omitempty"`
	// GuestBotCallerUser 可选。对于访客机器人发送的消息，这是其原始消息触发机器人响应的用户
	GuestBotCallerUser *User `json:"guest_bot_caller_user,omitempty"`
	// GuestBotCallerChat 可选。对于访客机器人发送的消息，这是其原始消息触发机器人响应的聊天
	GuestBotCallerChat *Chat `json:"guest_bot_caller_chat,omitempty"`
	// ForwardFrom 为转发消息，原始消息的发送者；
	//
	// 可选
	ForwardFrom *User `json:"forward_from,omitempty"`
	// ForwardFromChat 用于从频道转发的消息，
	// 有关原始频道的信息；
	//
	// 可选
	ForwardFromChat *Chat `json:"forward_from_chat,omitempty"`
	// ForwardFromMessageID 用于从通道转发的消息，
	// 通道中原始消息的标识符；
	//
	// 可选
	ForwardFromMessageID int `json:"forward_from_message_id,omitempty"`
	// ForwardSignature 用于从通道转发的消息，签名
	// 帖子作者（如果在场）
	//
	// 可选的
	ForwardSignature string `json:"forward_signature,omitempty"`
	// ForwardSenderName 是从用户转发的邮件的发件人名称
	// 谁不允许在转发的消息中添加指向其帐户的链接
	//
	// 可选的
	ForwardSenderName string `json:"forward_sender_name,omitempty"`
	// ForwardDate 用于转发消息，以 Unix 时间发送原始消息的日期；
	//
	// 可选
	ForwardDate int `json:"forward_date,omitempty"`
	// IsAutomaticForward 可选。当该消息是自动转发到连接的讨论组的频道帖子
	IsAutomaticForward bool `json:"is_automatic_forward,omitempty"`
	// ReplyToMessage 可选。对于同一聊天和消息线程中的回复，即原始消息。请注意，该字段中的 Message 对象将不会包含进一步的reply_to_mess
	// age 字段，即使它本身是回复。如果该消息是对临时消息的回复，则可以省略该字段
	ReplyToMessage *Message `json:"reply_to_message,omitempty"`
	// ViaBot 可选。发送消息的机器人
	ViaBot *User `json:"via_bot,omitempty"`
	// EditDate 可选。上次编辑消息的日期（Unix 时间）
	EditDate int `json:"edit_date,omitempty"`
	// HasProtectedContent 可选。确实，如果消息无法转发
	HasProtectedContent bool `json:"has_protected_content,omitempty"`
	// MediaGroupID 可选。该消息所属的媒体消息组的该聊天中的唯一标识符
	MediaGroupID string `json:"media_group_id,omitempty"`
	// AuthorSignature 可选。频道中消息的帖子作者签名，或匿名群组管理员的自定义标题
	AuthorSignature string `json:"author_signature,omitempty"`
	// Text 可选。对于文本消息，消息的实际 UTF-8 文本
	Text string `json:"text,omitempty"`
	// Entities 可选。对于文本消息，文本中出现的特殊实体，例如用户名、URL、机器人命令等
	Entities []MessageEntity `json:"entities,omitempty"`
	// Animation 可选。消息是一个动画，关于动画的信息。为了向后兼容，当设置该字段时，文档字段也将被设置
	Animation *Animation `json:"animation,omitempty"`
	// PremiumAnimation消息是一个动画，关于动画的信息。
	// 为了向后兼容，当设置该字段时，文档字段也会被设置；
	//
	// 可选
	PremiumAnimation *Animation `json:"premium_animation,omitempty"`
	// Audio 可选。消息是一个音频文件，有关该文件的信息
	Audio *Audio `json:"audio,omitempty"`
	// Document 可选。 Message是一个通用文件，有关该文件的信息
	Document *Document `json:"document,omitempty"`
	// Photo 可选。消息是一张照片，照片可用尺寸
	Photo []PhotoSize `json:"photo,omitempty"`
	// Sticker 可选。消息是贴纸，关于贴纸的信息
	Sticker *Sticker `json:"sticker,omitempty"`
	// Video 可选。消息是视频，有关视频的信息
	Video *Video `json:"video,omitempty"`
	// VideoNote 可选。消息是视频笔记，有关视频消息的信息
	VideoNote *VideoNote `json:"video_note,omitempty"`
	// Voice 可选。 Message是语音消息，有关文件的信息
	Voice *Voice `json:"voice,omitempty"`
	// Widget 可选。消息是 HTML 小组件，有关小组件的信息
	Widget *Widget `json:"widget,omitempty"`
	// Caption 可选。动画、音频、文档、付费媒体、照片、视频或语音的字幕
	Caption string `json:"caption,omitempty"`
	// CaptionEntities 可选。对于带有标题的消息，标题中出现的特殊实体，例如用户名、URL、机器人命令等
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// Contact 可选。消息是共享联系人，有关该联系人的信息
	Contact *Contact `json:"contact,omitempty"`
	// Dice 可选。消息是一个具有随机值的骰子
	Dice *Dice `json:"dice,omitempty"`
	// Game 可选。消息是一个游戏，关于游戏的信息。更多关于游戏的信息 »
	Game *Game `json:"game,omitempty"`
	// Poll 可选。 Message是原生民意调查，有关民意调查的信息
	Poll *Poll `json:"poll,omitempty"`
	// Venue 可选。消息是一个场地，关于场地的信息。为了向后兼容，当设置该字段时，位置字段也将被设置
	Venue *Venue `json:"venue,omitempty"`
	// Location 可选。消息是共享位置，有关该位置的信息
	Location *Location `json:"location,omitempty"`
	// NewChatMembers 可选。添加到组或超级群的新成员以及有关他们的信息（机器人本身可能是这些成员之一）
	NewChatMembers []User `json:"new_chat_members,omitempty"`
	// LeftChatMember 可选。成员已从群组中删除，有关他们的信息（该成员可能是机器人本身）
	LeftChatMember *User `json:"left_chat_member,omitempty"`
	// NewChatTitle 可选。聊天标题已更改为此值
	NewChatTitle string `json:"new_chat_title,omitempty"`
	// NewChatPhoto 可选。聊天照片更改为该值
	NewChatPhoto []PhotoSize `json:"new_chat_photo,omitempty"`
	// DeleteChatPhoto 可选。服务消息：聊天照片已删除
	DeleteChatPhoto bool `json:"delete_chat_photo,omitempty"`
	// GroupChatCreated 可选。服务消息：群组已创建
	GroupChatCreated bool `json:"group_chat_created,omitempty"`
	// SupergroupChatCreated 可选。服务消息：超级群已创建。无法在通过更新发送的消息中接收此字段，因为机器人在创建时不能是超级群的成员。
	// 仅当有人回复直接创建的超级群中的第一条消息时，才能在reply_to_message中找到它
	SuperGroupChatCreated bool `json:"supergroup_chat_created,omitempty"`
	// ChannelChatCreated 可选。服务消息：通道已创建。无法在通过更新发送的消息中接收此字段，因为机器人在创建时不能成为频道的成员。
	// 仅当有人回复频道中的第一条消息时，才能在reply_to_message 中找到它
	ChannelChatCreated bool `json:"channel_chat_created,omitempty"`
	// MessageAutoDeleteTimerChanged 可选。服务消息：自动删除聊天中更改的计时器设置
	MessageAutoDeleteTimerChanged *MessageAutoDeleteTimerChanged `json:"message_auto_delete_timer_changed,omitempty"`
	// MigrateToChatID 可选。该组已迁移到具有指定标识符的超级群。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。
	// 但它最多有 52 个有效位，因此有符号 64 位整数或双精度浮点类型可以安全地存储此标识符
	MigrateToChatID int64 `json:"migrate_to_chat_id,omitempty"`
	// MigrateFromChatID 可选。超级群已从具有指定标识符的组迁移。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。
	// 但它最多有 52 个有效位，因此有符号 64 位整数或双精度浮点类型可以安全地存储此标识符
	MigrateFromChatID int64 `json:"migrate_from_chat_id,omitempty"`
	// PinnedMessage 可选。指定的消息已固定。请注意，该字段中的 Message 对象将不会包含进一步的reply_to_message 字段，
	// 即使它本身是回复
	PinnedMessage *MaybeInaccessibleMessage `json:"pinned_message,omitempty"`
	// Invoice 可选。消息是付款的发票，有关发票的信息。有关付款的更多信息 »
	Invoice *Invoice `json:"invoice,omitempty"`
	// SuccessfulPayment 可选。消息是关于支付成功的服务消息，关于支付的信息。有关付款的更多信息 »
	SuccessfulPayment *SuccessfulPayment `json:"successful_payment,omitempty"`
	// ConnectedWebsite 可选。用户登录的网站的域名。有关 Telegram Login 的更多信息 »
	ConnectedWebsite string `json:"connected_website,omitempty"`
	// PassportData 可选。 Telegram 护照数据
	PassportData *PassportData `json:"passport_data,omitempty"`
	// ProximityAlertTriggered 可选。服务消息：聊天中的用户在共享实时位置时触发了另一个用户的接近警报
	ProximityAlertTriggered *ProximityAlertTriggered `json:"proximity_alert_triggered,omitempty"`
	// VideoChatScheduled 可选。服务消息：已安排视频聊天
	VideoChatScheduled *VideoChatScheduled `json:"video_chat_scheduled,omitempty"`
	// VideoChatStarted 可选。服务消息：视频聊天开始
	VideoChatStarted *VideoChatStarted `json:"video_chat_started,omitempty"`
	// VideoChatEnded 可选。服务消息：视频聊天结束
	VideoChatEnded *VideoChatEnded `json:"video_chat_ended,omitempty"`
	// VideoChatParticipantsInvited 可选。服务消息：邀请新参与者加入视频聊天
	VideoChatParticipantsInvited *VideoChatParticipantsInvited `json:"video_chat_participants_invited,omitempty"`
	// WebAppData 可选。服务消息：Web App发送的数据
	WebAppData *WebAppData `json:"web_app_data,omitempty"`
	// MessageThreadID 可选。消息所属的消息线程或论坛主题的唯一标识符；仅适用于超级群组和私人聊天
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopic 可选。有关包含该消息的私信聊天主题的信息
	DirectMessagesTopic *DirectMessagesTopic `json:"direct_messages_topic,omitempty"`
	// SenderBoostCount 可选。如果消息的发送者对聊天进行了提升，则用户添加的提升数量
	SenderBoostCount *int64 `json:"sender_boost_count,omitempty"`
	// SenderBusinessBot 可选。实际代表企业帐户发送消息的机器人。仅适用于代表连接的企业帐户发送的传出消息
	SenderBusinessBot *User `json:"sender_business_bot,omitempty"`
	// ReceiverUser 可选。对于临时消息，接收消息的用户
	ReceiverUser *User `json:"receiver_user,omitempty"`
	// EphemeralMessageID 可选。对于临时消息，此聊天内临时消息的标识符。在消息被删除或过期之后，标识符可以被重新用于另一个临时消息
	EphemeralMessageID *int64 `json:"ephemeral_message_id,omitempty"`
	// BusinessConnectionID 可选。从中接收消息的业务连接的唯一标识符。如果非空，则该消息属于相应企业帐户的聊天，该聊天独立于可能共享相同标识符的任何潜在机器人聊天
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ForwardOrigin 可选。有关转发消息的原始消息的信息
	ForwardOrigin *MessageOrigin `json:"forward_origin,omitempty"`
	// IsTopicMessage 可选。当消息发送到论坛超级群中的主题或与机器人的私人聊天
	IsTopicMessage *bool `json:"is_topic_message,omitempty"`
	// ExternalReply 可选。有关正在回复的消息的信息，可能来自另一个聊天或论坛主题
	ExternalReply *ExternalReplyInfo `json:"external_reply,omitempty"`
	// Quote 可选。对于引用原始消息部分的回复，消息中引用的部分
	Quote *TextQuote `json:"quote,omitempty"`
	// ReplyToStory 可选。对于故事的回复，原始故事
	ReplyToStory *Story `json:"reply_to_story,omitempty"`
	// ReplyToChecklistTaskID 可选。正在回复的特定清单任务的标识符
	ReplyToChecklistTaskID *int64 `json:"reply_to_checklist_task_id,omitempty"`
	// ReplyToPollOptionID 可选。正在回复的特定轮询选项的持久标识符
	ReplyToPollOptionID *string `json:"reply_to_poll_option_id,omitempty"`
	// IsFromOffline 可选。True，如果消息是通过隐式操作发送的，例如，作为离开或问候业务消息，或者作为计划消息
	IsFromOffline *bool `json:"is_from_offline,omitempty"`
	// IsPaidPost 可选。确实如此，如果该消息是付费帖子。请注意，此类帖子在收到付款后 24 小时内不得删除，且无法编辑
	IsPaidPost *bool `json:"is_paid_post,omitempty"`
	// PaidStarCount 可选。消息发送者为发送消息而支付的 Telegram Star 数量
	PaidStarCount *int64 `json:"paid_star_count,omitempty"`
	// LinkPreviewOptions 可选。用于消息链接预览生成的选项（如果是文本消息）并且链接预览选项已更改
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
	// SuggestedPostInfo 可选。如果消息是频道直接消息聊天中的建议帖子，则有关建议帖子参数的信息。如果该消息是已批准或已拒绝的建议帖子，则无法对其进行编辑
	SuggestedPostInfo *SuggestedPostInfo `json:"suggested_post_info,omitempty"`
	// EffectID 可选。消息中添加的消息效果唯一标识
	EffectID *string `json:"effect_id,omitempty"`
	// RichMessage 可选。消息是格式丰富的消息
	RichMessage *RichMessage `json:"rich_message,omitempty"`
	// LivePhoto 可选。消息是实时照片，有关实时照片的信息。为了向后兼容，当设置此字段时，照片字段也会被设置
	LivePhoto *LivePhoto `json:"live_photo,omitempty"`
	// PaidMedia 可选。消息包含付费媒体；有关付费媒体的信息
	PaidMedia *PaidMediaInfo `json:"paid_media,omitempty"`
	// Story 可选。消息是转发的故事
	Story *Story `json:"story,omitempty"`
	// ShowCaptionAboveMedia 可选。当标题必须显示在消息媒体上方
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// HasMediaSpoiler 可选。确实，如果消息媒体被扰流动画覆盖
	HasMediaSpoiler *bool `json:"has_media_spoiler,omitempty"`
	// Checklist 可选。消息是一个清单
	Checklist *Checklist `json:"checklist,omitempty"`
	// ChatOwnerLeft 可选。服务消息：聊天所有者已离开
	ChatOwnerLeft *ChatOwnerLeft `json:"chat_owner_left,omitempty"`
	// ChatOwnerChanged 可选。服务消息：聊天所有者已更改
	ChatOwnerChanged *ChatOwnerChanged `json:"chat_owner_changed,omitempty"`
	// RefundedPayment 可选。消息是有关退款的服务消息，有关付款的信息。有关付款的更多信息 »
	RefundedPayment *RefundedPayment `json:"refunded_payment,omitempty"`
	// UsersShared 可选。服务消息：用户已与机器人共享
	UsersShared *UsersShared `json:"users_shared,omitempty"`
	// ChatShared 可选。服务消息：已与机器人共享聊天
	ChatShared *ChatShared `json:"chat_shared,omitempty"`
	// Gift 可选。服务信息：已发送或收到常规礼物
	Gift *GiftInfo `json:"gift,omitempty"`
	// UniqueGift 可选。服务信息：发送或收到一份独特的礼物
	UniqueGift *UniqueGiftInfo `json:"unique_gift,omitempty"`
	// GiftUpgradeSent 可选。服务提示：赠品发送后已购买赠品升级
	GiftUpgradeSent *GiftInfo `json:"gift_upgrade_sent,omitempty"`
	// WriteAccessAllowed 可选。服务消息：用户允许机器人在将其添加到附件或侧边菜单、从链接启动 Web 应用程序或接受由 requestWriteAccess 方法发送的 Web 应用程序的显式请求后写入消息
	WriteAccessAllowed *WriteAccessAllowed `json:"write_access_allowed,omitempty"`
	// BoostAdded 可选。服务消息：用户促进了聊天
	BoostAdded *ChatBoostAdded `json:"boost_added,omitempty"`
	// ChatBackgroundSet 可选。服务留言：聊天背景设置
	ChatBackgroundSet *ChatBackground `json:"chat_background_set,omitempty"`
	// ChecklistTasksDone 可选。服务消息：清单中的某些任务被标记为已完成或未完成
	ChecklistTasksDone *ChecklistTasksDone `json:"checklist_tasks_done,omitempty"`
	// ChecklistTasksAdded 可选。服务消息：任务已添加到清单中
	ChecklistTasksAdded *ChecklistTasksAdded `json:"checklist_tasks_added,omitempty"`
	// CommunityChatAdded 可选。服务消息：聊天已添加到社区
	CommunityChatAdded *CommunityChatAdded `json:"community_chat_added,omitempty"`
	// CommunityChatJoined 可选。服务消息：社区中的用户加入了聊天
	CommunityChatJoined *CommunityChatJoined `json:"community_chat_joined,omitempty"`
	// CommunityChatRemoved 可选。服务消息：聊天已从社区中删除
	CommunityChatRemoved *CommunityChatRemoved `json:"community_chat_removed,omitempty"`
	// DirectMessagePriceChanged 可选。服务消息：频道对应私信聊天中的付费消息价格发生变化
	DirectMessagePriceChanged *DirectMessagePriceChanged `json:"direct_message_price_changed,omitempty"`
	// ForumTopicCreated 可选。服务消息：论坛主题已创建
	ForumTopicCreated *ForumTopicCreated `json:"forum_topic_created,omitempty"`
	// ForumTopicEdited 可选。服务留言：论坛主题已编辑
	ForumTopicEdited *ForumTopicEdited `json:"forum_topic_edited,omitempty"`
	// ForumTopicClosed 可选。服务消息：论坛主题已关闭
	ForumTopicClosed *ForumTopicClosed `json:"forum_topic_closed,omitempty"`
	// ForumTopicReopened 可选。服务留言：论坛话题重新开放
	ForumTopicReopened *ForumTopicReopened `json:"forum_topic_reopened,omitempty"`
	// GeneralForumTopicHidden 可选。服务消息：“常规”论坛主题已隐藏
	GeneralForumTopicHidden *GeneralForumTopicHidden `json:"general_forum_topic_hidden,omitempty"`
	// GeneralForumTopicUnhidden 可选。服务消息：“常规”论坛主题未隐藏
	GeneralForumTopicUnhidden *GeneralForumTopicUnhidden `json:"general_forum_topic_unhidden,omitempty"`
	// GiveawayCreated 可选。服务消息：已创建预定赠品
	GiveawayCreated *GiveawayCreated `json:"giveaway_created,omitempty"`
	// Giveaway 可选。该消息是预定的赠品消息
	Giveaway *Giveaway `json:"giveaway,omitempty"`
	// GiveawayWinners 可选。公开获奖者的赠品活动已完成
	GiveawayWinners *GiveawayWinners `json:"giveaway_winners,omitempty"`
	// GiveawayCompleted 可选。服务讯息：无公开获奖者的赠品活动已完成
	GiveawayCompleted *GiveawayCompleted `json:"giveaway_completed,omitempty"`
	// ManagedBotCreated 可选。服务消息：用户创建了一个机器人，该机器人将由当前机器人管理
	ManagedBotCreated *ManagedBotCreated `json:"managed_bot_created,omitempty"`
	// PaidMessagePriceChanged 可选。服务消息：聊天中付费消息的价格已更改
	PaidMessagePriceChanged *PaidMessagePriceChanged `json:"paid_message_price_changed,omitempty"`
	// PaidMessagesWaived 可选。服务消息：消息发送者使用了对方用户的链接，该链接允许向该用户发送消息而无需支付 Telegram Stars
	PaidMessagesWaived *PaidMessagesWaived `json:"paid_messages_waived,omitempty"`
	// PollOptionAdded 可选。服务消息：回答选项已添加到投票中
	PollOptionAdded *PollOptionAdded `json:"poll_option_added,omitempty"`
	// PollOptionDeleted 可选。服务消息：回答选项已从投票中删除
	PollOptionDeleted *PollOptionDeleted `json:"poll_option_deleted,omitempty"`
	// SuggestedPostApproved 可选。服务消息：建议的帖子已获得批准
	SuggestedPostApproved *SuggestedPostApproved `json:"suggested_post_approved,omitempty"`
	// SuggestedPostApprovalFailed 可选。服务消息：建议帖子批准失败
	SuggestedPostApprovalFailed *SuggestedPostApprovalFailed `json:"suggested_post_approval_failed,omitempty"`
	// SuggestedPostDeclined 可选。服务消息：建议的帖子被拒绝
	SuggestedPostDeclined *SuggestedPostDeclined `json:"suggested_post_declined,omitempty"`
	// SuggestedPostPaid 可选。服务消息：已收到建议帖子的付款
	SuggestedPostPaid *SuggestedPostPaid `json:"suggested_post_paid,omitempty"`
	// SuggestedPostRefunded 可选。服务消息：建议帖子的付款已退还
	SuggestedPostRefunded *SuggestedPostRefunded `json:"suggested_post_refunded,omitempty"`
	// TonWalletTransfer 可选。服务消息：通过 TON 钱包进行的转账
	TonWalletTransfer *TonWalletTransfer `json:"ton_wallet_transfer,omitempty"`
	// ReplyMarkup 可选。内嵌键盘附加到消息中。 login_url 按钮表示为普通的 url 按钮
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Time 将消息时间戳转换为时间。
func (m *Message) Time() time.Time {
	return time.Unix(int64(m.Date), 0)
}

// IsCommand 返回消息是否以“bot_command”实体开头。
func (m *Message) IsCommand() bool {
	if len(m.Entities) == 0 {
		return false
	}

	entity := m.Entities[0]
	return entity.Offset == 0 && entity.IsCommand()
}

// Command 检查消息是否为命令；如果是，则返回不带 @ 后缀的命令。
// 如果消息不是命令，则返回空字符串。
//
// 如果命令包含 at name 语法，则会将其移除。
// 如果不希望移除，请使用 CommandWithAt()。
func (m *Message) Command() string {
	command := m.CommandWithAt()

	if i := strings.Index(command, "@"); i != -1 {
		command = command[:i]
	}

	return command
}

// CommandWithAt 检查消息是否为命令；如果是，则返回命令，
// 包括可能存在的 @ 后缀。如果消息不是命令，则返回空字符串。
//
// 如果命令包含 at name 语法，则不会将其移除。
// 如果需要移除，请使用 Command()。
func (m *Message) CommandWithAt() string {
	if !m.IsCommand() {
		return ""
	}

	// IsCommand() 检查消息是否以 bot_command 实体开头
	entity := m.Entities[0]
	return m.Text[1:entity.Length]
}

// CommandArguments 检查消息是否为命令；如果是，则返回命令名称之后的所有文本。
// 如果消息不是命令，则返回空字符串。
//
// 注意：命令名称后的第一个字符会被省略：
// - “/foo bar baz”产生“bar baz”
// - “/foo-bar baz”也产生“bar baz”
// 尽管后者不是符合规范的命令，但 API 仍会将 “/foo” 标记为命令实体。
func (m *Message) CommandArguments() string {
	if !m.IsCommand() {
		return ""
	}

	// IsCommand() 检查消息是否以 bot_command 实体开头
	entity := m.Entities[0]

	if len(m.Text) == entity.Length {
		return "" // 该命令构成整条消息
	}

	return m.Text[entity.Length+1:]
}

// MessageID 该对象代表唯一的消息标识符
type MessageID struct {
	// MessageID 唯一的消息标识符。在特定情况下（例如，包含发送到大型聊天的视频的消息），服务器可能会自动安排消息而不是立即发送。在这种情况下，该字段将为 0，并且相关消息在实际发送之前将不可用
	MessageID int `json:"message_id"`
}

// MessageEntity 该对象代表文本消息中的一个特殊实体。例如，主题标签、用户名、URL 等
type MessageEntity struct {
	// Type 实体的类型。目前，可以是“提及”(@username)、“hashtag”(#hashtag 或 #hashtag@chatusername)、“cashtag”($USD 或 $USD@chatusername)、“bot_command”(/start@jobs_bot)、“url”(https://telegram.org)、“email”(do-not-reply@telegram.org)、“phone_number” (+1-212-555-0123)、“bank_card_number”（银行卡号）、“ton_address”（TON 区块链中的地址）、“bold”（粗体文本）、“italic”（斜体文本）、“underline”（下划线文本）、“strikethrough”（删除线文本）、“spoiler”（剧透消息）、“blockquote”（块引用）、“expandable_blockquote”（默认折叠块引用）、“code”（等宽字符串）、“pre” （等宽块）、“text_link”（用于可点击的文本 URL）、“text_mention”（用于没有用户名的用户）、“custom_emoji”（用于内联自定义表情符号贴纸）或“date_time”（用于格式化日期和时间）
	Type string `json:"type"`
	// Offset UTF-16 代码单元到实体开头的偏移量
	Offset int `json:"offset"`
	// Length UTF-16 代码单元中实体的长度
	Length int `json:"length"`
	// URL 可选。仅适用于“text_link”，用户点击文本后将打开的 URL
	URL string `json:"url,omitempty"`
	// User 可选。仅对于“text_mention”，提及的用户
	User *User `json:"user,omitempty"`
	// Language 可选。仅适用于“pre”，实体文本的编程语言
	Language string `json:"language,omitempty"`
	// CustomEmojiID 可选。仅适用于“custom_emoji”，自定义表情符号的唯一标识符。使用 getCustomEmojiStickers 获取有关贴纸的完整信息
	CustomEmojiID string `json:"custom_emoji_id,omitempty"`
	// UnixTime 可选。仅适用于“date_time”，与实体关联的 Unix 时间
	UnixTime int64 `json:"unix_time,omitempty"`
	// DateTimeFormat 可选。仅适用于“date_time”，定义日期和时间格式的字符串
	DateTimeFormat string `json:"date_time_format,omitempty"`
}

// ParseURL 尝试解析 MessageEntity 中包含的 URL。
func (e MessageEntity) ParseURL() (*url.URL, error) {
	if e.URL == "" {
		return nil, errors.New(ErrBadURL)
	}

	return url.Parse(e.URL)
}

// 如果消息实体的类型是“mention”（@username），则 IsMention 返回 true。
func (e MessageEntity) IsMention() bool {
	return e.Type == "mention"
}

// 如果消息实体的类型是“text_mention”，则 IsTextMention 返回 true
// （此时user字段存在，在标记没有用户名的会员时出现）
func (e MessageEntity) IsTextMention() bool {
	return e.Type == "text_mention"
}

// 如果消息实体的类型是“hashtag”，则 IsHashtag 返回 true。
func (e MessageEntity) IsHashtag() bool {
	return e.Type == "hashtag"
}

// 如果消息实体的类型是“bot_command”，则 IsCommand 返回 true。
func (e MessageEntity) IsCommand() bool {
	return e.Type == "bot_command"
}

// 如果消息实体的类型是“url”，则 IsURL 返回 true。
func (e MessageEntity) IsURL() bool {
	return e.Type == "url"
}

// 如果消息实体的类型是“电子邮件”，则 IsEmail 返回 true。
func (e MessageEntity) IsEmail() bool {
	return e.Type == "email"
}

// 如果消息实体的类型是“bold”（粗体文本），则 IsBold 返回 true。
func (e MessageEntity) IsBold() bool {
	return e.Type == "bold"
}

// 如果消息实体的类型是“斜体”（斜体文本），则 IsItalic 返回 true。
func (e MessageEntity) IsItalic() bool {
	return e.Type == "italic"
}

// 如果消息实体的类型是“code”（等宽字符串），则 IsCode 返回 true。
func (e MessageEntity) IsCode() bool {
	return e.Type == "code"
}

// 如果消息实体的类型是“pre”（等宽块），则 IsPre 返回 true。
func (e MessageEntity) IsPre() bool {
	return e.Type == "pre"
}

// 如果消息实体的类型是“text_link”（可点击的文本 URL），则 IsTextLink 返回 true。
func (e MessageEntity) IsTextLink() bool {
	return e.Type == "text_link"
}

// PhotoSize 该对象代表照片或文件/贴纸缩略图的一种尺寸
type PhotoSize struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// Width 照片宽度
	Width int `json:"width"`
	// Height 照片高度
	Height int `json:"height"`
	// FileSize 可选。文件大小（以字节为单位）
	FileSize int `json:"file_size,omitempty"`
}

// Animation 该对象表示一个动画文件（GIF 或 H.264/MPEG-4 AVC 无声视频）
type Animation struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// Width 视频宽度由发送者定义
	Width int `json:"width"`
	// Height 发送者定义的视频高度
	Height int `json:"height"`
	// Duration 发送者定义的视频持续时间（以秒为单位）
	Duration int `json:"duration"`
	// Thumbnail 可选。发送者定义的动画缩略图
	Thumbnail *PhotoSize `json:"thumbnail,omitempty"`
	// FileName 可选。发送者定义的原始动画文件名
	FileName string `json:"file_name,omitempty"`
	// MimeType 可选。发送者定义的文件的 MIME 类型
	MimeType string `json:"mime_type,omitempty"`
	// FileSize 可选。文件大小（以字节为单位）。它可以大于 2^31，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号
	// 64 位整数或双精度浮点类型可以安全地存储该值
	FileSize int `json:"file_size,omitempty"`
}

// Audio 该对象表示被 Telegram 客户端视为音乐的音频文件
type Audio struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// Duration 发送者定义的音频持续时间（以秒为单位）
	Duration int `json:"duration"`
	// Performer 可选。由发送者或音频标签定义的音频执行者
	Performer string `json:"performer,omitempty"`
	// Title 可选。由发送者或音频标签定义的音频标题
	Title string `json:"title,omitempty"`
	// FileName 可选。发件人定义的原始文件名
	FileName string `json:"file_name,omitempty"`
	// MimeType 可选。发送者定义的文件的 MIME 类型
	MimeType string `json:"mime_type,omitempty"`
	// FileSize 可选。文件大小（以字节为单位）。它可以大于 2^31，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号
	// 64 位整数或双精度浮点类型可以安全地存储该值
	FileSize int `json:"file_size,omitempty"`
	// Thumbnail 可选。音乐文件所属专辑封面的缩略图
	Thumbnail *PhotoSize `json:"thumbnail,omitempty"`
}

// Document 该对象代表一般文件（而不是照片、语音消息和音频文件）
type Document struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// Thumbnail 可选。发件人定义的文档缩略图
	Thumbnail *PhotoSize `json:"thumbnail,omitempty"`
	// FileName 可选。发件人定义的原始文件名
	FileName string `json:"file_name,omitempty"`
	// MimeType 可选。发送者定义的文件的 MIME 类型
	MimeType string `json:"mime_type,omitempty"`
	// FileSize 可选。文件大小（以字节为单位）。它可以大于 2^31，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号
	// 64 位整数或双精度浮点类型可以安全地存储该值
	FileSize int `json:"file_size,omitempty"`
}

// Video 该对象代表一个视频文件
type Video struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// Width 视频宽度由发送者定义
	Width int `json:"width"`
	// Height 发送者定义的视频高度
	Height int `json:"height"`
	// Duration 发送者定义的视频持续时间（以秒为单位）
	Duration int `json:"duration"`
	// Thumbnail 可选。视频缩略图
	Thumbnail *PhotoSize `json:"thumbnail,omitempty"`
	// Cover 可选。消息中视频封面的可用尺寸
	Cover []PhotoSize `json:"cover,omitempty"`
	// StartTimestamp 可选。消息中视频开始播放的时间戳（秒）
	StartTimestamp int `json:"start_timestamp,omitempty"`
	// Qualities 可选。视频的可用画质列表
	Qualities []VideoQuality `json:"qualities,omitempty"`
	// FileName 可选。发件人定义的原始文件名
	FileName string `json:"file_name,omitempty"`
	// MimeType 可选。发送者定义的文件的 MIME 类型
	MimeType string `json:"mime_type,omitempty"`
	// FileSize 可选。文件大小（以字节为单位）。它可以大于 2^31，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号
	// 64 位整数或双精度浮点类型可以安全地存储该值
	FileSize int `json:"file_size,omitempty"`
}

// VideoNote 该对象代表视频消息（自 v.4.0 起可在 Telegram 应用程序中使用）
type VideoNote struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// Length 发送者定义的视频宽度和高度（视频消息的直径）
	Length int `json:"length"`
	// Duration 发送者定义的视频持续时间（以秒为单位）
	Duration int `json:"duration"`
	// Thumbnail 可选。视频缩略图
	Thumbnail *PhotoSize `json:"thumbnail,omitempty"`
	// FileSize 可选。文件大小（以字节为单位）
	FileSize int `json:"file_size,omitempty"`
}

// Voice 该对象代表语音注释
type Voice struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// Duration 发送者定义的音频持续时间（以秒为单位）
	Duration int `json:"duration"`
	// MimeType 可选。发送者定义的文件的 MIME 类型
	MimeType string `json:"mime_type,omitempty"`
	// FileSize 可选。文件大小（以字节为单位）。它可以大于 2^31，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号
	// 64 位整数或双精度浮点类型可以安全地存储该值
	FileSize int `json:"file_size,omitempty"`
}

// Contact 该对象代表电话联系人
type Contact struct {
	// PhoneNumber 联系人电话号码
	PhoneNumber string `json:"phone_number"`
	// FirstName 联系人的名字
	FirstName string `json:"first_name"`
	// LastName 可选。联系人的姓氏
	LastName string `json:"last_name,omitempty"`
	// UserID 可选。 Telegram 中联系人的用户标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有
	// 52 个有效位，因此 64 位整数或双精度浮点类型可以安全地存储该标识符
	UserID int64 `json:"user_id,omitempty"`
	// Vcard 可选。 vCard 形式的有关联系人的附加数据
	VCard string `json:"vcard,omitempty"`
}

// Dice 该对象表示显示随机值的动画表情符号
type Dice struct {
	// Emoji 掷骰子动画所基于的表情符号
	Emoji string `json:"emoji"`
	// Value 骰子的值，🎲、🎯 和 🎳 基本表情符号为 1-6，🏀 和 ⚽ 基本表情符号为 1-5，🎰 基本表情符号为 1-64
	Value int `json:"value"`
}

// PollOption 该对象包含有关投票中一个答案选项的信息
type PollOption struct {
	// PersistentID 选项的唯一标识符，在选项添加和删除时保持不变
	PersistentID string `json:"persistent_id"`
	// Text 选项文本，1-100 个字符
	Text string `json:"text"`
	// TextEntities 可选。选项文本中出现的特殊实体。目前，民意调查选项文本中仅允许自定义表情符号实体
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
	// Media 可选。添加到投票选项的媒体
	Media *PollMedia `json:"media,omitempty"`
	// VoterCount 投票支持此选项的用户数量；如果未知则可能为 0
	VoterCount int64 `json:"voter_count"`
	// AddedByUser 可选。添加该选项的用户；如果用户在创建投票后未添加该选项，则省略
	AddedByUser *User `json:"added_by_user,omitempty"`
	// AddedByChat 可选。聊天添加了该选项；如果在创建民意调查后聊天未添加该选项，则省略
	AddedByChat *Chat `json:"added_by_chat,omitempty"`
	// AdditionDate 可选。添加选项时的时间点（Unix 时间戳）；如果原始民意调查中存在该选项，则省略
	AdditionDate int64 `json:"addition_date,omitempty"`
}

// PollAnswer 该对象代表用户在非匿名投票中的答案
type PollAnswer struct {
	// PollID 唯一的投票标识符
	PollID string `json:"poll_id"`
	// VoterChat 可选。如果投票者是匿名的，则为更改投票答案的聊天
	VoterChat *Chat `json:"voter_chat,omitempty"`
	// User 可选。更改投票答案的用户（如果投票者不是匿名的）
	User User `json:"user"`
	// OptionIds 所选答案选项的基于 0 的标识符。如果投票被撤回，则可能为空
	OptionIDs []int `json:"option_ids"`
	// OptionPersistentIDs 所选答案选项的持久标识符。如果撤回了投票，则可能为空
	OptionPersistentIDs []string `json:"option_persistent_ids"`
}

// Poll 该对象包含有关民意调查的信息
type Poll struct {
	// ID 唯一的投票标识符
	ID string `json:"id"`
	// Question 投票问题，1-300 个字符
	Question string `json:"question"`
	// QuestionEntities 可选。问题中出现的特殊实体。目前，民意调查问题中仅允许自定义表情符号实体
	QuestionEntities []MessageEntity `json:"question_entities,omitempty"`
	// Options 投票选项列表
	Options []PollOption `json:"options"`
	// TotalVoterCount 在投票中投票的用户总数
	TotalVoterCount int64 `json:"total_voter_count"`
	// IsClosed 是的，如果投票已结束
	IsClosed bool `json:"is_closed"`
	// IsAnonymous 是的，如果民意调查是匿名的
	IsAnonymous bool `json:"is_anonymous"`
	// Type 投票类型，目前可以是“常规”或“测验”；对应 JSON 协议字面量依次为 `regular`、`quiz`
	Type string `json:"type"`
	// AllowsMultipleAnswers 是的，如果民意调查允许多个答案
	AllowsMultipleAnswers bool `json:"allows_multiple_answers"`
	// AllowsRevoting 是的，如果民意调查允许更改所选的答案选项
	AllowsRevoting bool `json:"allows_revoting"`
	// MembersOnly 如果投票仅限于最初发送投票的聊天室成员超过 24 小时的用户，则为 true
	MembersOnly bool `json:"members_only"`
	// CountryCodes 可选。两个字母的 ISO 3166-1 alpha-2 国家/地区代码列表，指示用户可以在投票中投票的国家/地区。国家代码 “FT” 用于匿名号码的用户。如果省略，则来自任何国家/地区的用户都可以参与投票
	CountryCodes []string `json:"country_codes,omitempty"`
	// CorrectOptionID 是正确答案选项的从 0 开始的标识符。
	// 仅适用于测验模式下的民意调查，该民意调查已关闭或已发送（不适用于
	// 转发）由机器人或与机器人进行私人聊天。
	//
	// 可选
	CorrectOptionID int `json:"correct_option_id,omitempty"`
	// CorrectOptionIDs 可选。正确答案选项的从 0 开始的标识符数组。仅适用于测验模式下的民意调查，该民意调查已关闭或由机器人发送（未转发）或与机器人进行私人聊天
	CorrectOptionIDs []int64 `json:"correct_option_ids,omitempty"`
	// Explanation 可选。当用户选择错误答案或在测验式民意调查中点击灯图标时显示的文本，0-200 个字符
	Explanation string `json:"explanation,omitempty"`
	// ExplanationEntities 可选。解释中出现的特殊实体，例如用户名、URL、机器人命令等
	ExplanationEntities []MessageEntity `json:"explanation_entities,omitempty"`
	// ExplanationMedia 可选。测验解释中添加了媒体
	ExplanationMedia *PollMedia `json:"explanation_media,omitempty"`
	// OpenPeriod 可选。创建后投票将处于活动状态的时间（以秒为单位）
	OpenPeriod int `json:"open_period,omitempty"`
	// CloseDate 可选。投票将自动关闭的时间点（Unix 时间戳）
	CloseDate int `json:"close_date,omitempty"`
	// Description 可选。民意调查的描述；仅适用于 Message 对象内的轮询
	Description string `json:"description,omitempty"`
	// DescriptionEntities 可选。描述中出现的特殊实体，例如用户名、URL、机器人命令等
	DescriptionEntities []MessageEntity `json:"description_entities,omitempty"`
	// Media 可选。投票描述中添加了媒体；仅适用于 Message 对象内的轮询
	Media *PollMedia `json:"media,omitempty"`
}

// Location 该对象代表地图上的一个点
type Location struct {
	// Longitude 发送者定义的经度
	Longitude float64 `json:"longitude"`
	// Latitude 发送者定义的纬度
	Latitude float64 `json:"latitude"`
	// HorizontalAccuracy 可选。位置的不确定半径，以米为单位； 0-1500
	HorizontalAccuracy float64 `json:"horizontal_accuracy,omitempty"`
	// LivePeriod 可选。相对于消息发送日期的时间，在此期间可以更新位置；几秒钟内。仅适用于活跃的实时位置
	LivePeriod int `json:"live_period,omitempty"`
	// Heading 可选。用户移动的方向，以度为单位； 1-360。仅适用于活跃的实时位置
	Heading int `json:"heading,omitempty"`
	// ProximityAlertRadius 可选。关于接近另一个聊天成员的接近警报的最大距离（以米为单位）。仅适用于发送的实时位置
	ProximityAlertRadius int `json:"proximity_alert_radius,omitempty"`
}

// Venue 该对象代表一个场地
type Venue struct {
	// Location 场地位置。不可能是现场位置
	Location Location `json:"location"`
	// Title 场地名称
	Title string `json:"title"`
	// Address 场地地址
	Address string `json:"address"`
	// FoursquareID 可选。场地的 Foursquare 标识符
	FoursquareID string `json:"foursquare_id,omitempty"`
	// FoursquareType 可选。场地类型为方形。 （例如，“arts_entertainment/default”、“arts_entertainment/aq
	// uarium”或“food/icecream”。）
	FoursquareType string `json:"foursquare_type,omitempty"`
	// GooglePlaceID 可选。地点的 Google 地方信息标识符
	GooglePlaceID string `json:"google_place_id,omitempty"`
	// GooglePlaceType 可选。 Google 地方信息的场地类型。 （请参阅支持的类型。）
	GooglePlaceType string `json:"google_place_type,omitempty"`
}

// WebAppData 描述从 Web 应用程序发送到机器人的数据
type WebAppData struct {
	// Data 数据。请注意，不良客户端可以在此字段中发送任意数据
	Data string `json:"data"`
	// ButtonText 打开 Web 应用程序的 web_app 键盘按钮的文本。请注意，不良客户端可以在此字段中发送任意数据
	ButtonText string `json:"button_text"`
}

// ProximityAlertTriggered 该对象表示服务消息的内容，每当聊天中的用户触发另一个用户设置的接近警报时发送
type ProximityAlertTriggered struct {
	// Traveler 触发警报的用户
	Traveler User `json:"traveler"`
	// Watcher 设置警报的用户
	Watcher User `json:"watcher"`
	// Distance 用户之间的距离
	Distance int `json:"distance"`
}

// MessageAutoDeleteTimerChanged 该对象表示有关自动删除计时器设置更改的服务消息
type MessageAutoDeleteTimerChanged struct {
	// MessageAutoDeleteTime 新增聊天消息自动删除时间；几秒钟内
	MessageAutoDeleteTime int `json:"message_auto_delete_time"`
}

// VideoChatScheduled 该对象表示有关聊天中安排的视频聊天的服务消息
type VideoChatScheduled struct {
	// StartDate 聊天管理员应该启动视频聊天的时间点（Unix 时间戳）
	StartDate int `json:"start_date"`
}

// 时间将计划的开始日期转换为时间。
func (m *VideoChatScheduled) Time() time.Time {
	return time.Unix(int64(m.StartDate), 0)
}

// VideoChatStarted 表示聊天中视频聊天已开始的服务消息
type VideoChatStarted struct{}

// VideoChatEnded 该对象表示关于在聊天中结束的视频聊天的服务消息
type VideoChatEnded struct {
	// Duration 视频聊天时长（以秒为单位）
	Duration int `json:"duration"`
}

// VideoChatParticipantsInvited 该对象表示有关受邀参加视频聊天的新成员的服务消息
type VideoChatParticipantsInvited struct {
	// Users 受邀参加视频聊天的新成员
	Users []User `json:"users,omitempty"`
}

// UserProfilePhotos 该对象代表用户的个人资料图片
type UserProfilePhotos struct {
	// TotalCount 目标用户拥有的头像总数
	TotalCount int `json:"total_count"`
	// Photos 要求的个人资料照片（每张最多 4 种尺寸）
	Photos [][]PhotoSize `json:"photos"`
}

// File 该对象表示准备下载的文件。该文件可以通过链接 https://api.telegram.org/file/bot<token>/<file_path> 下载。保证链接有效期至少1小时。当链接过期时，可以通过调用 getFile 来请求新的链接
type File struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// FileSize 可选。文件大小（以字节为单位）。它可以大于 2^31，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号
	// 64 位整数或双精度浮点类型可以安全地存储该值
	FileSize int `json:"file_size,omitempty"`
	// FilePath 可选。文件路径。使用 https://api.telegram.org/file/bot<token>/<file_path> 获取文件
	FilePath string `json:"file_path,omitempty"`
}

// Link 返回文件下载 URL 的完整路径。
//
// 它需要 Bot 令牌才能创建链接。
func (f *File) Link(token string) string {
	return fmt.Sprintf(FileEndpoint, token, f.FilePath)
}

// WebAppInfo 描述 Web 应用程序
type WebAppInfo struct {
	// URL 要使用初始化 Web 应用程序中指定的附加数据打开 Web 应用程序的 HTTPS URL
	URL string `json:"url"`
}

// ReplyKeyboardMarkup 该对象代表带有回复选项的自定义键盘（有关详细信息和示例，请参阅机器人简介）。渠道和代表企业帐户发送的消息不支持
type ReplyKeyboardMarkup struct {
	// Keyboard 按钮行数组，每个按钮行由 KeyboardButton 对象数组表示
	Keyboard [][]KeyboardButton `json:"keyboard"`
	// IsPersistent 可选。要求客户端在常规键盘隐藏时始终显示该键盘。默认为 False，此时自定义键盘可以被隐藏并通过键盘图标打开
	IsPersistent bool `json:"is_persistent,omitempty"`
	// ResizeKeyboard 可选。要求客户垂直调整键盘大小以获得最佳配合（例如，如果只有两行按钮，则缩小键盘）。默认为 False，在这种情况下，
	// 自定义键盘始终与应用程序的标准键盘具有相同的高度
	ResizeKeyboard bool `json:"resize_keyboard,omitempty"`
	// OneTimeKeyboard 可选。要求客户在使用键盘后立即隐藏键盘。键盘仍然可用，但客户端将自动在聊天中显示常用的字母键盘 -
	// 用户可以按输入字段中的特殊按钮再次看到自定义键盘。默认为 False
	OneTimeKeyboard bool `json:"one_time_keyboard,omitempty"`
	// InputFieldPlaceholder 可选。当键盘处于活动状态时，在输入字段中显示的占位符； 1-64 个字符
	InputFieldPlaceholder string `json:"input_field_placeholder,omitempty"`
	// Selective 可选。如果您只想向特定用户显示键盘，请使用此参数。目标：1）在Message对象的文本中@提及的用户； 2)
	// 如果机器人的消息是对同一聊天和论坛主题中的消息的回复，则为原始消息的发件人。示例：用户请求更改机器人的语言，机器人使用键盘回复请求以选择新语言。
	// 组中的其他用户看不到键盘
	Selective bool `json:"selective,omitempty"`
	// ForceReply 可选。如果必须向用户显示回复界面，就像用户手动选择了机器人的消息并点击了“回复”一样，则传递 True
	ForceReply bool `json:"force_reply,omitempty"`
}

// KeyboardButton 该对象代表回复键盘的一个按钮。最多只能使用除文本、icon_custom_emoji_id 和 style
// 之外的其中一个字段来指定按钮的类型。对于简单的文本按钮，可以使用 String 代替该对象来指定按钮文本
type KeyboardButton struct {
	// Text 按钮的文本。如果除了文本、icon_custom_emoji_id 和 style 之外没有使用任何字段，则按下按钮时它将作为消息发送
	Text string `json:"text"`
	// IconCustomEmojiID 可选。显示在按钮文本前的自定义表情符号的唯一标识符
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	// Style 可选。按钮的样式。必须是“danger”（红色）、“success”（绿色）或“primary”（蓝色）之一。如果省略，则使用应用特定的样式
	Style string `json:"style,omitempty"`
	// RequestUsers 可选。如果指定，按下按钮将打开合适用户的列表，所选用户的标识符将通过“users_shared”服务消息发送给机器人。仅在私人聊天中可用
	RequestUsers *KeyboardButtonRequestUsers `json:"request_users,omitempty"`
	// RequestChat 可选。如果指定，按下按钮将打开合适聊天的列表，点击聊天将通过“chat_shared”服务消息将其标识符发送给机器人。仅在私人聊天中可用
	RequestChat *KeyboardButtonRequestChat `json:"request_chat,omitempty"`
	// RequestManagedBot 可选。如果指定，按下按钮将要求用户创建并分享一个由当前机器人管理的机器人。仅在私人聊天中可用
	RequestManagedBot *KeyboardButtonRequestManagedBot `json:"request_managed_bot,omitempty"`
	// RequestContact 可选。如果为 True，则按下按钮时，用户的电话号码将作为联系人发送。仅在私人聊天中可用
	RequestContact bool `json:"request_contact,omitempty"`
	// RequestLocation 可选。如果为 True，则按下按钮时将发送用户的当前位置。仅在私人聊天中可用
	RequestLocation bool `json:"request_location,omitempty"`
	// RequestPoll 可选。如果指定，系统将要求用户创建民意调查并在按下按钮时将其发送给机器人。仅在私人聊天中可用
	RequestPoll *KeyboardButtonPollType `json:"request_poll,omitempty"`
	// WebApp 可选。如果指定，则按下按钮时将启动所描述的 Web 应用程序。 Web 应用程序将能够发送“web_app_data”服务消息。仅在私人聊天中可用
	WebApp *WebAppInfo `json:"web_app,omitempty"`
}

// KeyboardButtonPollType 该对象代表民意调查的类型，按下相应按钮时允许创建和发送民意调查
type KeyboardButtonPollType struct {
	// Type 可选。如果测验通过，用户将只能在测验模式下创建投票。如果定期投票通过，则只允许定期投票。否则，用户将被允许创建任何类型的民意调查
	Type string `json:"type"`
}

// ReplyKeyboardRemove 收到带有此对象的消息后，Telegram 客户端将删除当前的自定义键盘并显示默认的字母键盘。默认情况下，会显示自定义键盘，
// 直到机器人发送新键盘为止。一次性键盘是一个例外，它在用户按下按钮后立即隐藏（请参阅 ReplyKeyboardMarkup）。渠道和代表企业帐户发送的消息不支持
type ReplyKeyboardRemove struct {
	// RemoveKeyboard 请求客户端删除自定义键盘（用户将无法召唤此键盘；如果您想隐藏键盘但保持其可访问性，请在 ReplyKeyboardMarkup
	// 中使用 one_time_keyboard）
	RemoveKeyboard bool `json:"remove_keyboard"`
	// Selective 可选。如果您只想删除特定用户的键盘，请使用此参数。目标：1）在Message对象的文本中@提及的用户； 2)
	// 如果机器人的消息是对同一聊天和论坛主题中的消息的回复，则为原始消息的发件人。示例：用户在民意调查中投票，机器人会返回确认消息以回复投票，并删除该用户的键盘，
	// 同时仍向尚未投票的用户显示带有民意调查选项的键盘
	Selective bool `json:"selective,omitempty"`
}

// InlineKeyboardMarkup 该对象代表一个内嵌键盘，它出现在它所属的消息旁边
type InlineKeyboardMarkup struct {
	// InlineKeyboard 按钮行数组，每个按钮行由 InlineKeyboardButton 对象数组表示
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
	// ForceReply 可选。如果必须向用户显示回复界面，就像用户手动选择了机器人的消息并点击了“回复”一样，则传递 True。编辑内联键盘时无法更改该字段的值
	ForceReply bool `json:"force_reply,omitempty"`
}

// InlineKeyboardButton 该对象代表内联键盘的一个按钮。必须使用除文本、icon_custom_emoji_id 和 style
// 之外的字段之一来指定按钮的类型
type InlineKeyboardButton struct {
	// Text 按钮上的标签文本
	Text string `json:"text"`
	// IconCustomEmojiID 可选。显示在按钮文本前的自定义表情符号的唯一标识符
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
	// Style 可选。按钮的样式。必须是“danger”（红色）、“success”（绿色）或“primary”（蓝色）之一。如果省略，则使用应用特定的样式
	Style *string `json:"style,omitempty"`
	// URL 可选。按下按钮时要打开的 HTTP 或 tg:// URL。如果隐私设置允许，链接 tg://user?id=<user_id> 可用于通过标识符提及用户，而无需使用用户名
	URL *string `json:"url,omitempty"`
	// LoginURL 可选。用于自动授权用户的 HTTPS URL。可用作 Telegram 登录小部件的替代品
	LoginURL *LoginURL `json:"login_url,omitempty"`
	// CallbackData 可选。按下按钮时要在回调查询中发送到机器人的数据，1-64 字节
	CallbackData *string `json:"callback_data,omitempty"`
	// WebApp 可选。用户按下按钮时将启动的 Web 应用程序的描述。 Web 应用程序将能够使用answerWebAppQuery 方法代表用户发送任意消息。
	// 仅在用户和机器人之间的私人聊天中可用。不支持代表企业帐户发送的消息
	WebApp *WebAppInfo `json:"web_app,omitempty"`
	// SwitchInlineQuery 可选。如果设置，按下该按钮将提示用户选择其中一个聊天，打开该聊天并在输入字段中插入机器人的用户名和指定的内联查询。可能为空，
	// 在这种情况下仅插入机器人的用户名。不支持在频道直接消息聊天中以及代表企业帐户发送的消息
	SwitchInlineQuery *string `json:"switch_inline_query,omitempty"`
	// SwitchInlineQueryCurrentChat 可选。如果设置，按下按钮将在当前聊天的输入字段中插入机器人的用户名和指定的内联查询。可能为空，
	// 在这种情况下仅插入机器人的用户名。这为用户提供了一种在同一聊天中以内联模式打开机器人的快速方法 - 适合从多个选项中进行选择。
	// 不支持在频道中以及在频道直接消息聊天中以及代表企业帐户发送的消息
	SwitchInlineQueryCurrentChat *string `json:"switch_inline_query_current_chat,omitempty"`
	// SwitchInlineQueryChosenChat 可选。如果设置，按下按钮将提示用户选择指定类型的聊天之一，打开该聊天并在输入字段中插入机器人的用户名和指定的内联查询
	SwitchInlineQueryChosenChat *SwitchInlineQueryChosenChat `json:"switch_inline_query_chosen_chat,omitempty"`
	// CopyText 可选。将指定文本复制到剪贴板的按钮的描述
	CopyText *CopyTextButton `json:"copy_text,omitempty"`
	// CallbackGame 可选。用户按下按钮时将启动的游戏的描述。注意：此类按钮必须始终是第一行中的第一个按钮
	CallbackGame *CallbackGame `json:"callback_game,omitempty"`
	// Pay 可选。指定 True，以发送支付按钮。按钮文本中的子字符串“⭐”和“XTR”将替换为 Telegram Star 图标。注意：
	// 此类按钮必须始终是第一行中的第一个按钮，并且只能在发票消息中使用
	Pay bool `json:"pay,omitempty"`
	// Disabled 可选。如果设置，则按钮被禁用且不执行任何操作
	Disabled *DisabledButton `json:"disabled,omitempty"`
}

// LoginURL 表示内联键盘按钮的参数，用于
// 自动授权用户。作为一个很好的替代品
// 当用户来自 Telegram 时，Telegram 登录小部件。所有用户
// 需要做的就是点击/单击按钮并确认他们想要登录。
type LoginURL struct {
	// URL 用于发送更新的 HTTPS URL。使用空字符串删除 Webhook 集成
	URL string `json:"url"`
	// ForwardText 是转发消息中按钮的新文本
	//
	// 可选的
	ForwardText string `json:"forward_text,omitempty"`
	// BotUsername 是机器人的用户名，将用于用户
	// 授权。有关更多详细信息，请参阅设置机器人。如果没有指定，
	// 将假定当前机器人的用户名。 url 的域名必须是
	// 与机器人链接的域相同。请参阅将您的域链接到
	// 机器人了解更多详细信息。
	//
	// 可选
	BotUsername string `json:"bot_username,omitempty"`
	// RequestWriteAccess 如果 true 请求您的机器人发送的权限
	// 给用户的消息
	//
	// 可选的
	RequestWriteAccess bool `json:"request_write_access,omitempty"`
}

// CallbackQuery 该对象表示来自内联键盘中的回调按钮的传入回调查询。如果发起查询的按钮附加到机器人发送的消息中，则将显示字段消息。
// 如果按钮附加到通过机器人发送的消息（在内联模式下），则字段 inline_message_id 将出现。 data 或 game_short_name
// 字段之一将出现
type CallbackQuery struct {
	// ID 此查询的唯一标识符
	ID string `json:"id"`
	// From 发件人
	From *User `json:"from"`
	// Message 可选。机器人通过发起查询的回调按钮发送的消息
	Message *Message `json:"message,omitempty"`
	// InlineMessageID 可选。发起查询的通过机器人以内联模式发送的消息的标识符
	InlineMessageID string `json:"inline_message_id,omitempty"`
	// ChatInstance 全局标识符，唯一对应于带有回调按钮的消息发送到的聊天。对于在游戏中获得高分很有用
	ChatInstance string `json:"chat_instance"`
	// Data 可选。与回调按钮关联的数据。请注意，发起查询的消息不能包含带有此数据的回调按钮
	Data string `json:"data,omitempty"`
	// GameShortName 可选。返回的游戏简称，作为游戏的唯一标识符
	GameShortName string `json:"game_short_name,omitempty"`
}

// Widget 该对象描述一个 HTML 小组件
type Widget struct {
	// ID 可选。共享小组件的唯一标识符，可用于通过 sendSharedWidget 方法再次发送该小组件；如果小组件未共享则省略
	ID *string `json:"id,omitempty"`
	// Width 可选。小组件的宽度（逻辑像素）；如果小组件必须占满消息气泡的整个宽度则省略
	Width *int64 `json:"width,omitempty"`
	// Height 可选。小组件的高度（逻辑像素）；如果小组件的高度不固定则省略
	Height *int64 `json:"height,omitempty"`
	// HTML 小组件的 HTML 代码
	HTML string `json:"html"`
	// PublicData 可选。小组件的公共数据，在显示该小组件的任何地方都可用。所有带有同一共享小组件的消息具有相同的公共数据
	PublicData *string `json:"public_data,omitempty"`
	// ChatData 可选。小组件中特定于该消息的数据
	ChatData *string `json:"chat_data,omitempty"`
}

// WidgetQueryTypeData 查询包含发给机器人的数据
type WidgetQueryTypeData struct {
	// Type 查询类型，始终为“data”
	Type string `json:"type"`
	// WalletCard 可选。发送查询的用户的 TON 钱包卡片，如果它随查询一起发送给机器人
	WalletCard *TonWalletCard `json:"wallet_card,omitempty"`
}

// WidgetQueryTypeSignData 查询包含由发送查询的用户的 TON 钱包签名的数据。数据针对域名 bot<bot_id> 签名，其中 <bot_id> 是机器人的标识符
type WidgetQueryTypeSignData struct {
	// Type 查询类型，始终为“sign_data”
	Type string `json:"type"`
	// Wallet 签署数据的钱包
	Wallet WidgetQueryWallet `json:"wallet"`
	// SignData JSON 序列化的已签名数据
	SignData string `json:"sign_data"`
}

// WidgetQueryTypeSentTransaction 查询通知机器人，发送查询的用户已从其 TON 钱包发出一笔交易
type WidgetQueryTypeSentTransaction struct {
	// Type 查询类型，始终为“sent_transaction”
	Type string `json:"type"`
	// Wallet 发出交易的钱包
	Wallet WidgetQueryWallet `json:"wallet"`
	// MsgHash 交易的 msg_hash 值
	MsgHash string `json:"msg_hash"`
}

// WidgetQueryWallet 该对象描述用户的 TON 钱包，用于来自小组件的查询
type WidgetQueryWallet struct {
	// Address 钱包地址
	Address string `json:"address"`
	// Amount 钱包余额，以该加密货币的最小单位表示的十进制数
	Amount string `json:"amount"`
	// PublicKey 可选。十六进制编码的钱包公钥；未知时省略
	PublicKey *string `json:"public_key,omitempty"`
	// StateInit 可选。Base64 编码的钱包合约序列化 StateInit；当且仅当 public_key 省略时省略
	StateInit *string `json:"state_init,omitempty"`
}

// WidgetQuery 该对象表示来自机器人发送或通过机器人发送的消息中小组件的传入查询。使用 answerWidgetQuery 回答查询。每个用户每 5 秒最多可以从机器人的所有小组件向机器人发送 5 个查询
type WidgetQuery struct {
	// ID 此查询的唯一标识符
	ID string `json:"id"`
	// From 发送者
	From *User `json:"from"`
	// Chat 可选。包含小组件的消息所在的聊天；如果小组件位于内联消息中则省略
	Chat *Chat `json:"chat,omitempty"`
	// MessageID 可选。包含小组件的消息的标识符；如果小组件位于内联消息中则省略
	MessageID *int64 `json:"message_id,omitempty"`
	// InlineMessageID 可选。包含小组件的内联消息的标识符
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	// ChatInstance 全局标识符，唯一对应于发送带有小组件的消息的聊天
	ChatInstance string `json:"chat_instance"`
	// ChatType 可选。对于内联消息中的小组件，为消息发送到的聊天类型。可以是“sender”（与内联查询发送者的私人聊天）、“private”、“group”、“supergroup”或“channel”
	ChatType *string `json:"chat_type,omitempty"`
	// Type 查询类型
	Type WidgetQueryType `json:"type"`
	// Data 查询数据，1-64 字节
	Data string `json:"data"`
	// WidgetID 可选。发送查询的共享小组件的唯一标识符；如果小组件未共享则省略
	WidgetID *string `json:"widget_id,omitempty"`
}

// SharedWidgetQuery 该对象表示来自带有机器人创建的共享小组件的转发消息的传入查询。使用 answerWidgetQuery 回答查询。每个用户每 5 秒最多可以从机器人的所有小组件向机器人发送 5 个查询
type SharedWidgetQuery struct {
	// ID 此查询的唯一标识符
	ID string `json:"id"`
	// From 发送者
	From *User `json:"from"`
	// Type 查询类型
	Type WidgetQueryType `json:"type"`
	// Data 查询数据，1-64 字节
	Data string `json:"data"`
	// WidgetID 发送查询的共享小组件的唯一标识符
	WidgetID string `json:"widget_id"`
}

// MessageGenerationStopped 该对象描述用户停止消息生成的更新
type MessageGenerationStopped struct {
	// Chat 正在生成消息的聊天
	Chat Chat `json:"chat"`
	// MessageThreadID 可选。正在生成消息的消息线程的唯一标识符
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DraftID 被停止的消息草稿的唯一标识符
	DraftID int64 `json:"draft_id"`
}

// ForceReply 收到带有此对象的消息后，Telegram 客户端将向用户显示回复界面（就好像用户已选择机器人的消息并点击“回复”）。
// 如果您想创建用户友好的分步界面而不牺牲隐私模式，这可能非常有用。渠道和代表用户帐户发送的消息不支持
type ForceReply struct {
	// ForceReply 向用户显示回复界面，就像他们手动选择机器人的消息并点击“回复”一样
	ForceReply bool `json:"force_reply"`
	// InputFieldPlaceholder 可选。当回复处于活动状态时，在输入字段中显示的占位符； 1-64 个字符
	InputFieldPlaceholder string `json:"input_field_placeholder,omitempty"`
	// Selective 可选。如果您只想强制特定用户回复，请使用此参数。目标：1）在Message对象的文本中@提及的用户； 2)
	// 如果机器人的消息是对同一聊天和论坛主题中的消息的回复，则为原始消息的发件人
	Selective bool `json:"selective,omitempty"`
}

// ChatPhoto 该对象代表一张聊天照片
type ChatPhoto struct {
	// SmallFileID 小 (160x160) 聊天照片的文件标识符。此 file_id 只能用于照片下载，并且只能在照片未更改的情况下使用
	SmallFileID string `json:"small_file_id"`
	// SmallFileUniqueID 小 (160x160) 聊天照片的唯一文件标识符，随着时间的推移和不同的机器人，它应该是相同的。不能用于下载或重复使用该文件
	SmallFileUniqueID string `json:"small_file_unique_id"`
	// BigFileID 大 (640x640) 聊天照片的文件标识符。此 file_id 只能用于照片下载，并且只能在照片未更改的情况下使用
	BigFileID string `json:"big_file_id"`
	// BigFileUniqueID 大 (640x640) 聊天照片的唯一文件标识符，随着时间的推移和不同的机器人，它应该是相同的。不能用于下载或重复使用该文件
	BigFileUniqueID string `json:"big_file_unique_id"`
}

// ChatInviteLink 代表聊天的邀请链接
type ChatInviteLink struct {
	// InviteLink 邀请链接。如果该链接是由其他聊天管理员创建的，则该链接的第二部分将替换为“...”
	InviteLink string `json:"invite_link"`
	// Creator 链接的创建者
	Creator User `json:"creator"`
	// CreatesJoinRequest 确实如此，如果通过链接加入聊天的用户需要得到聊天管理员的批准
	CreatesJoinRequest bool `json:"creates_join_request,omitempty"`
	// IsPrimary 当链接是主要链接
	IsPrimary bool `json:"is_primary"`
	// IsRevoked 确实，如果链接被撤销
	IsRevoked bool `json:"is_revoked"`
	// Name 可选。邀请链接名称
	Name string `json:"name,omitempty"`
	// ExpireDate 可选。链接即将过期或已经过期的时间点（Unix 时间戳）
	ExpireDate int `json:"expire_date,omitempty"`
	// MemberLimit 可选。通过此邀请链接加入聊天后可以同时成为聊天成员的最大用户数； 1-99999
	MemberLimit int `json:"member_limit,omitempty"`
	// PendingJoinRequestCount 可选。使用此链接创建的待处理加入请求的数量
	PendingJoinRequestCount int `json:"pending_join_request_count,omitempty"`
	// SubscriptionPeriod 可选。订阅在下次付款前有效的秒数
	SubscriptionPeriod int `json:"subscription_period,omitempty"`
	// SubscriptionPrice 可选。用户最初以及每个后续订阅周期后为成为聊天成员必须支付的 Telegram Stars 数量
	SubscriptionPrice int `json:"subscription_price,omitempty"`
}

type ChatAdministratorRights struct {
	// IsAnonymous 当用户在聊天中的存在被隐藏
	IsAnonymous bool `json:"is_anonymous"`
	// CanManageChat 确实如此，如果管理员可以访问聊天事件日志、获取增强列表、查看隐藏的超级群和频道成员、报告垃圾邮件、忽略慢速模式以及将消息发送到聊天而无需支付 Telegram Stars。由任何其他管理员权限暗示
	CanManageChat bool `json:"can_manage_chat"`
	// CanDeleteMessages 当管理员可以删除其他用户的消息
	CanDeleteMessages bool `json:"can_delete_messages"`
	// CanManageVideoChats 确实如此，如果管理员可以管理视频聊天
	CanManageVideoChats bool `json:"can_manage_video_chats"`
	// CanRestrictMembers 当管理员可以限制、禁止或取消禁止聊天成员，或者访问超级群统计信息
	CanRestrictMembers bool `json:"can_restrict_members"`
	// CanPromoteMembers 当管理员可以添加具有其自身权限子集的新管理员或直接或间接降级他们已提升的管理员（由用户指定的管理员提升）
	CanPromoteMembers bool `json:"can_promote_members"`
	// CanChangeInfo 当允许用户更改聊天标题、照片和其他设置
	CanChangeInfo bool `json:"can_change_info"`
	// CanInviteUsers 当允许用户邀请新用户加入聊天
	CanInviteUsers bool `json:"can_invite_users"`
	// CanPostStories 确实如此，如果管理员可以在聊天中发布故事
	CanPostStories bool `json:"can_post_stories"`
	// CanEditStories 确实如此，如果管理员可以编辑其他用户发布的故事、将故事发布到聊天页面、固定聊天故事以及访问聊天的故事存档
	CanEditStories bool `json:"can_edit_stories"`
	// CanDeleteStories 当管理员可以删除其他用户发布的故事
	CanDeleteStories bool `json:"can_delete_stories"`
	// CanPostMessages 可选。确实如此，如果管理员可以在频道中发布消息、批准建议的帖子或访问频道统计数据；仅适用于频道
	CanPostMessages bool `json:"can_post_messages,omitempty"`
	// CanEditMessages 可选。确实如此，如果管理员可以编辑其他用户的消息并且可以固定消息；仅适用于频道
	CanEditMessages bool `json:"can_edit_messages,omitempty"`
	// CanPinMessages 可选。如果允许用户固定消息，则为 true；仅适用于团体和超团体
	CanPinMessages bool `json:"can_pin_messages,omitempty"`
	// CanManageTopics 可选。当允许用户创建、重命名、关闭和重新打开论坛主题；仅适用于超级群
	CanManageTopics bool `json:"can_manage_topics,omitempty"`
	// CanManageDirectMessages 可选。确实如此，如果管理员可以管理频道的直接消息并拒绝建议的帖子；仅适用于频道
	CanManageDirectMessages bool `json:"can_manage_direct_messages,omitempty"`
	// CanManageTags 可选。确实，如果管理员可以编辑普通会员的标签；仅适用于团体和超团体。如果省略，则默认为 can_pin_messages 的值
	CanManageTags bool `json:"can_manage_tags,omitempty"`
	// CanSendWelcomeMessages 当管理员可以管理聊天欢迎消息，或者对于机器人而言可以直接发送欢迎消息
	CanSendWelcomeMessages bool `json:"can_send_welcome_messages,omitempty"`
}

// ChatMember 表示聊天中的一名成员信息
type ChatMember struct {
	// 有关用户的用户信息
	User *User `json:"user"`
	// Status 聊天成员的状态。可以是
	// “creator”、“administrator”、“member”、“restricted”、“left” 或 “kicked”
	Status string `json:"status"`
	// CustomTitle 管理员的新自定义头衔； 0-16 个字符，不允许使用表情符号
	CustomTitle string `json:"custom_title,omitempty"`
	// IsAnonymous True，如果民意调查需要匿名，则默认为True
	IsAnonymous bool `json:"is_anonymous,omitempty"`
	// UntilDate 用户被解除封禁的日期； Unix 时间。如果用户被禁止的时间超过 366 天或距离当前时间少于 30 秒，则将被视为永久禁止。
	// 仅适用于超级群和频道
	UntilDate int64 `json:"until_date,omitempty"`
	// 仅限 CanBeEdited 管理员。
	// 是的，如果允许机器人编辑该用户的管理员权限。
	//
	// 可选
	CanBeEdited bool `json:"can_be_edited,omitempty"`
	// CanManageChat 如果管理员可以访问聊天事件日志、获取增强列表、查看隐藏的超级群和频道成员、报告垃圾邮件、忽略慢速模式以及向聊天发送消息而无需支付
	// Telegram Stars，则传递 True。由任何其他管理员权限暗示
	CanManageChat bool `json:"can_manage_chat,omitempty"`
	// CanPostMessages 如果管理员可以在频道中发布消息、批准建议的帖子或访问频道统计数据，则为 True；仅适用于频道
	CanPostMessages bool `json:"can_post_messages,omitempty"`
	// CanEditMessages 如果管理员可以编辑其他用户的消息并且可以固定消息，则传递 True；仅适用于频道
	CanEditMessages bool `json:"can_edit_messages,omitempty"`
	// CanDeleteMessages 如果管理员可以删除其他用户的消息，则传递 True
	CanDeleteMessages bool `json:"can_delete_messages,omitempty"`
	// CanManageVideoChats 如果管理员可以管理视频聊天，则传递 True
	CanManageVideoChats bool `json:"can_manage_video_chats,omitempty"`
	// CanRestrictMembers 如果管理员可以限制、禁止或取消禁止聊天成员，或者访问超级群统计信息，则传递 True。为了向后兼容，渠道管理员的晋升默认为
	// True
	CanRestrictMembers bool `json:"can_restrict_members,omitempty"`
	// CanManageTags 如果管理员可以编辑普通会员的标签，则为 True；仅适用于团体和超团体
	CanManageTags bool `json:"can_manage_tags,omitempty"`
	// CanSendWelcomeMessages 可选。管理员。当管理员可以管理聊天欢迎消息，或者对于机器人而言可以直接发送欢迎消息
	CanSendWelcomeMessages bool `json:"can_send_welcome_messages,omitempty"`
	// CanPromoteMembers 如果管理员可以添加具有其自身权限子集的新管理员或直接或间接降级他们已提升的管理员（由他指定的管理员提升），则传递 True
	CanPromoteMembers bool `json:"can_promote_members,omitempty"`
	// CanChangeInfo 如果管理员可以更改聊天标题、照片和其他设置，则传递 True
	CanChangeInfo bool `json:"can_change_info,omitempty"`
	// CanInviteUsers 如果管理员可以邀请新用户加入聊天，则传递 True
	CanInviteUsers bool `json:"can_invite_users,omitempty"`
	// CanPostStories 如果管理员可以将故事发布到聊天中，则传递 True
	CanPostStories bool `json:"can_post_stories,omitempty"`
	// CanEditStories 如果管理员可以编辑其他用户发布的故事、将故事发布到聊天页面、固定聊天故事以及访问聊天的故事存档，则传递 True
	CanEditStories bool `json:"can_edit_stories,omitempty"`
	// CanDeleteStories 如果管理员可以删除其他用户发布的故事，则传递 True
	CanDeleteStories bool `json:"can_delete_stories,omitempty"`
	// CanPinMessages 如果管理员可以固定消息，则传递 True；仅适用于超级群
	CanPinMessages bool `json:"can_pin_messages,omitempty"`
	// CanManageTopics 如果允许用户创建、重命名、关闭和重新打开论坛主题，则传递 True；仅适用于超级群
	CanManageTopics bool `json:"can_manage_topics,omitempty"`
	// CanManageDirectMessages 如果管理员可以管理频道内的直接消息并拒绝建议的帖子，则传递 True；仅适用于频道
	CanManageDirectMessages bool `json:"can_manage_direct_messages,omitempty"`
	// IsMember 为 true，如果用户此时是聊天的成员
	// 请求
	IsMember bool `json:"is_member"`
	// 可以发送消息
	//
	// 可选的
	CanSendMessages bool `json:"can_send_messages,omitempty"`
	// Tag 可选。成员在聊天中的标签或自定义标题；仅适用于超级群
	Tag string `json:"tag,omitempty"`
	// CanSendAudios 仅受限成员。当允许用户发送音频
	CanSendAudios bool `json:"can_send_audios,omitempty"`
	// CanSendDocuments 仅受限成员。当允许用户发送文档
	CanSendDocuments bool `json:"can_send_documents,omitempty"`
	// CanSendPhotos 仅受限成员。当允许用户发送照片
	CanSendPhotos bool `json:"can_send_photos,omitempty"`
	// CanSendVideos 仅受限成员。当允许用户发送视频
	CanSendVideos bool `json:"can_send_videos,omitempty"`
	// CanSendVideoNotes 仅受限成员。当允许用户发送视频笔记
	CanSendVideoNotes bool `json:"can_send_video_notes,omitempty"`
	// CanSendVoiceNotes 仅受限成员。当允许用户发送语音留言
	CanSendVoiceNotes bool `json:"can_send_voice_notes,omitempty"`
	// CanReactToMessages 仅受限成员。如果允许用户对消息做出反应，则属实。如果省略，则默认为 can_send_messages 的值
	CanReactToMessages bool `json:"can_react_to_messages,omitempty"`
	// 仅 CanSendMediaMessages 受到限制。
	// 正确，如果允许用户发送短信、联系人、位置和场所
	//
	// 可选的
	CanSendMediaMessages bool `json:"can_send_media_messages,omitempty"`
	// 仅 CanSendPolls 受到限制。
	// 正确，如果允许用户发送民意调查
	//
	// 可选的
	CanSendPolls bool `json:"can_send_polls,omitempty"`
	// 仅 CanSendOtherMessages 受到限制。
	// 确实，如果允许用户发送音频、文档、
	// 照片、视频、视频笔记和语音笔记。
	//
	// 可选
	CanSendOtherMessages bool `json:"can_send_other_messages,omitempty"`
	// 仅 CanAddWebPagePreviews 受限制。
	// 确实如此，如果允许用户将网页预览添加到其消息中。
	//
	// 可选
	CanAddWebPagePreviews bool `json:"can_add_web_page_previews,omitempty"`
	// 仅 CanEditTags 受限制。
	// 确实如此，如果允许用户编辑自己的标签。
	// 可选
	CanEditTags bool `json:"can_edit_tag,omitempty"`
}

// 如果 ChatMember 是聊天的创建者，则 IsCreator 返回。
func (chat ChatMember) IsCreator() bool { return chat.Status == "creator" }

// 如果 ChatMember 是聊天管理员，则 IsAdministrator 返回。
func (chat ChatMember) IsAdministrator() bool { return chat.Status == "administrator" }

// 如果 ChatMember 离开聊天，则 HasLeft 返回。
func (chat ChatMember) HasLeft() bool { return chat.Status == "left" }

// 如果 ChatMember 被踢出聊天，则 WasKicked 返回。
func (chat ChatMember) WasKicked() bool { return chat.Status == "kicked" }

// ChatMemberUpdated 该对象表示聊天成员状态的变化
type ChatMemberUpdated struct {
	// Chat 该用户所属的聊天
	Chat Chat `json:"chat"`
	// From 导致变化的操作的执行者
	From User `json:"from"`
	// Date 更改完成的日期（以 Unix 时间表示）
	Date int64 `json:"date"`
	// OldChatMember 有关聊天成员的先前信息
	OldChatMember ChatMember `json:"old_chat_member"`
	// NewChatMember 有关聊天成员的新信息
	NewChatMember ChatMember `json:"new_chat_member"`
	// InviteLink 可选。聊天邀请链接，用户用来加入聊天的；仅适用于通过邀请链接活动加入
	InviteLink *ChatInviteLink `json:"invite_link,omitempty"`
	// ViaJoinRequest 可选。当用户在发送直接加入请求（未使用邀请链接）并得到管理员批准后加入聊天
	ViaJoinRequest bool `json:"via_join_request,omitempty"`
	// ViaChatFolderInviteLink 可选。当用户通过聊天文件夹邀请链接加入聊天
	ViaChatFolderInviteLink bool `json:"via_chat_folder_invite_link,omitempty"`
}

// ChatJoinRequest 表示发送到聊天的加入请求
type ChatJoinRequest struct {
	// Chat 请求发送到的聊天
	Chat Chat `json:"chat"`
	// From 发送加入请求的用户
	From User `json:"from"`
	// Date 以 Unix 时间发送请求的日期
	Date int64 `json:"date"`
	// UserChatID 与发送加入请求的用户进行私人聊天的标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此 64 位整数或双精度浮点类型可以安全地存储该标识符
	UserChatID int64 `json:"user_chat_id"`
	// Bio 可选。用户简介
	Bio string `json:"bio,omitempty"`
	// InviteLink 可选。用户用于发送加入请求的聊天邀请链接
	InviteLink *ChatInviteLink `json:"invite_link,omitempty"`
	// QueryID 可选。加入请求查询的标识符；仅适用于分配给处理加入请求的机器人。如果存在，则机器人必须在 10 秒内调用 sendChatJoinRequestWebApp 或直接调用 answerChatJoinRequestQuery
	QueryID string `json:"query_id,omitempty"`
}

// ChatPermissions 描述允许非管理员用户在聊天中执行的操作
type ChatPermissions struct {
	// CanSendMessages 可选。如果允许用户发送文本消息、丰富消息、联系人、抽奖、抽奖获奖者、发票、位置和场所，则为 true
	CanSendMessages bool `json:"can_send_messages,omitempty"`
	// CanSendMediaMessages 为 true，如果允许用户发送音频，
	// 文档、照片、视频、视频笔记和语音笔记，暗示
	// 可以发送消息
	//
	// 可选的
	CanSendMediaMessages bool `json:"can_send_media_messages,omitempty"`
	// CanSendAudios 可选。当允许用户发送音频
	CanSendAudios bool `json:"can_send_audios,omitempty"`
	// CanSendDocuments 可选。当允许用户发送文档
	CanSendDocuments bool `json:"can_send_documents,omitempty"`
	// CanSendPhotos 可选。当允许用户发送照片
	CanSendPhotos bool `json:"can_send_photos,omitempty"`
	// CanSendVideos 可选。当允许用户发送视频
	CanSendVideos bool `json:"can_send_videos,omitempty"`
	// CanSendVideoNotes 可选。当允许用户发送视频笔记
	CanSendVideoNotes bool `json:"can_send_video_notes,omitempty"`
	// CanSendVoiceNotes 可选。当允许用户发送语音留言
	CanSendVoiceNotes bool `json:"can_send_voice_notes,omitempty"`
	// CanSendPolls 可选。当允许用户发送民意调查和清单
	CanSendPolls bool `json:"can_send_polls,omitempty"`
	// CanSendOtherMessages 可选。确实如此，如果用户被允许发送动画、游戏、贴纸并使用内联机器人
	CanSendOtherMessages bool `json:"can_send_other_messages,omitempty"`
	// CanAddWebPagePreviews 可选。当允许用户将网页预览添加到其消息中
	CanAddWebPagePreviews bool `json:"can_add_web_page_previews,omitempty"`
	// CanReactToMessages 可选。如果允许用户对消息做出反应，则属实。如果省略，则默认为 can_send_messages 的值
	CanReactToMessages bool `json:"can_react_to_messages,omitempty"`
	// CanChangeInfo 可选。确实如此，如果用户被允许更改聊天标题、照片和其他设置。在公共超级群体中被忽视
	CanChangeInfo bool `json:"can_change_info,omitempty"`
	// CanInviteUsers 可选。当允许用户邀请新用户加入聊天
	CanInviteUsers bool `json:"can_invite_users,omitempty"`
	// CanPinMessages 可选。如果允许用户固定消息，则属实。在公共超级群体中被忽视
	CanPinMessages bool `json:"can_pin_messages,omitempty"`
	// CanEditTag 可选。确实如此，如果允许用户编辑自己的标签。如果省略，则默认为 can_pin_messages 的值
	CanEditTag bool `json:"can_edit_tag,omitempty"`
	// CanManageTopics 可选。确实如此，如果允许用户创建论坛主题。如果省略，则默认为 can_pin_messages 的值
	CanManageTopics bool `json:"can_manage_topics,omitempty"`
}

// ChatLocation 表示聊天连接到的位置
type ChatLocation struct {
	// Location 超级群连接到的位置。不可能是现场位置
	Location Location `json:"location"`
	// Address 地点地址； 1-64 个字符，由聊天所有者定义
	Address string `json:"address"`
}

// BotCommand 该对象代表机器人命令
type BotCommand struct {
	// Command 命令的文本； 1-32 个字符。只能包含小写英文字母、数字和下划线
	Command string `json:"command"`
	// Description 命令的描述； 1-256 个字符
	Description string `json:"description"`
	// IsEphemeral 可选。当该命令发送的是临时消息，只有消息发送者和机器人可以看到
	IsEphemeral bool `json:"is_ephemeral,omitempty"`
}

// BotCommandScope 表示应用机器人命令的范围。
//
// 兼容性说明：Bot API 10.2 将该类型建模为带 type 判别字段的联合类型。为保持
// 现有 API 兼容，本类型继续使用扁平字段表示全部 scope 变体；新的 BotCommandScope*
// 结构位于 types_extra.go 中，用于生成代码和精确联合编解码。
type BotCommandScope struct {
	// Type 背景填充的类型，始终为“freeform_gradient”
	Type string `json:"type"`
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID int64 `json:"chat_id,omitempty"`
	// UserID 目标用户的唯一标识符
	UserID int64 `json:"user_id,omitempty"`
}

// MenuButton 表示私聊中机器人的菜单按钮。
//
// 兼容性说明：Bot API 10.2 将该类型建模为带 type 判别字段的联合类型。为保持
// 现有 API 兼容，本类型继续使用扁平字段表示全部菜单按钮变体；新的
// MenuButton* 结构位于 types_extra.go 中，用于生成代码和精确联合编解码。
type MenuButton struct {
	// Type 投票类型，“测验”或“常规”，默认为“常规”；对应 JSON 协议字面量依次为 `quiz`、`regular`
	Type string `json:"type"`
	// Text 待发送的消息文本，实体解析后1-4096个字符
	Text string `json:"text,omitempty"`
	// WebApp 是对将在以下情况下启动的 Web App 的描述：
	// 用户按下 `web_app` 类型的按钮。
	WebApp *WebAppInfo `json:"web_app,omitempty"`
}

// ResponseParameters 描述请求失败的原因
type ResponseParameters struct {
	// MigrateToChatID 可选。该组已迁移到具有指定标识符的超级群。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。
	// 但它最多有 52 个有效位，因此有符号 64 位整数或双精度浮点类型可以安全地存储此标识符
	MigrateToChatID int64 `json:"migrate_to_chat_id,omitempty"`
	// RetryAfter 可选。在超出洪水控制的情况下，在可以重复请求之前剩余等待的秒数
	RetryAfter int `json:"retry_after,omitempty"`
}

// BaseInputMedia 是 InputMedia 类型的基本类型。
type BaseInputMedia struct {
	// Type 投票类型，“测验”或“常规”，默认为“常规”；对应 JSON 协议字面量依次为 `quiz`、`regular`
	Type string `json:"type"`
	// Media 描述要发送的媒体的 JSON 序列化数组；最多 10 项
	Media RequestFileData `json:"media"`
	// 拇指故意缺失，因为它当前不兼容

	// Caption 新的媒体标题，实体解析后为 0-1024 个字符。如果未指定，则保留原始标题
	Caption string `json:"caption,omitempty"`
	// ParseMode 解析消息文本中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 新标题中出现的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
}

// InputMediaPhoto 代表要发送的照片
type InputMediaPhoto struct {
	// BaseInputMedia 嵌入基础配置。
	BaseInputMedia
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// HasSpoiler 可选。如果媒体需要用剧透动画覆盖，则传递 True
	HasSpoiler bool `json:"has_spoiler,omitempty"`
}

// InputMediaVideo 代表要发送的视频
type InputMediaVideo struct {
	// BaseInputMedia 嵌入基础配置。
	BaseInputMedia
	// 发送的文件的缩略图；如果缩略图生成可以忽略
	// 该文件受服务器端支持。
	//
	// 可选
	Thumb RequestFileData `json:"thumbnail,omitempty"`
	// Cover 可选。消息中视频的封面。传递 file_id 以发送 Telegram 服务器上存在的文件，或传递 HTTP URL 以从互联网获取文件
	Cover RequestFileData `json:"cover,omitempty"`
	// StartTimestamp 可选。消息中视频的开始时间戳
	StartTimestamp int `json:"start_timestamp,omitempty"`
	// Width 可选。视频宽度
	Width int `json:"width,omitempty"`
	// Height 可选。视频高度
	Height int `json:"height,omitempty"`
	// Duration 可选。视频时长（以秒为单位）
	Duration int `json:"duration,omitempty"`
	// SupportsStreaming 可选。如果上传的视频适合流式传输，则传递 True
	SupportsStreaming bool `json:"supports_streaming,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// HasSpoiler 可选。如果媒体需要用剧透动画覆盖，则传递 True
	HasSpoiler bool `json:"has_spoiler,omitempty"`
}

// InputMediaAnimation 表示要发送的动画文件（GIF 或 H.264/MPEG-4 AVC 无声视频）
type InputMediaAnimation struct {
	// BaseInputMedia 嵌入基础配置。
	BaseInputMedia
	// 发送的文件的缩略图；如果缩略图生成可以忽略
	// 该文件受服务器端支持。
	//
	// 可选
	Thumb RequestFileData `json:"thumbnail,omitempty"`
	// Width 可选。动画宽度
	Width int `json:"width,omitempty"`
	// Height 可选。动画高度
	Height int `json:"height,omitempty"`
	// Duration 可选。动画持续时间（以秒为单位）
	Duration int `json:"duration,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// HasSpoiler 可选。如果媒体需要用剧透动画覆盖，则传递 True
	HasSpoiler bool `json:"has_spoiler,omitempty"`
}

// InputMediaAudio 表示将被视为要发送的音乐的音频文件
type InputMediaAudio struct {
	// BaseInputMedia 嵌入基础配置。
	BaseInputMedia
	// 发送的文件的缩略图；如果缩略图生成可以忽略
	// 该文件受服务器端支持。
	//
	// 可选
	Thumb RequestFileData `json:"thumbnail,omitempty"`
	// Duration 可选。音频持续时间（以秒为单位）
	Duration int `json:"duration,omitempty"`
	// Performer 可选。音频表演者
	Performer string `json:"performer,omitempty"`
	// Title 可选。音频标题
	Title string `json:"title,omitempty"`
}

// InputMediaDocument 代表要发送的一般文件
type InputMediaDocument struct {
	// BaseInputMedia 嵌入基础配置。
	BaseInputMedia
	// 发送的文件的缩略图；如果缩略图生成可以忽略
	// 该文件受服务器端支持。
	//
	// 可选
	Thumb RequestFileData `json:"thumbnail,omitempty"`
	// DisableContentTypeDetection 可选。对使用 multipart/form-data 上传的文件禁用自动服务器端内容类型检测。
	// 如果文档作为相册的一部分发送，则始终为 True
	DisableContentTypeDetection bool `json:"disable_content_type_detection,omitempty"`
}

// Sticker 该对象代表一个贴纸
type Sticker struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// Width 贴纸宽度
	Width int `json:"width"`
	// Height 贴纸高度
	Height int `json:"height"`
	// Type 贴纸类型，目前为“regular”、“mask”、“custom_emoji”之一。贴纸类型与其格式无关
	Type string `json:"type"`
	// IsAnimated 是的，如果贴纸是动画的
	IsAnimated bool `json:"is_animated,omitempty"`
	// IsVideo 确实，如果贴纸是视频贴纸
	IsVideo bool `json:"is_video,omitempty"`
	// Thumbnail 可选。 .WEBP 或 .JPG 格式的贴纸缩略图
	Thumbnail *PhotoSize `json:"thumbnail,omitempty"`
	// Emoji 可选。与贴纸相关的表情符号
	Emoji string `json:"emoji,omitempty"`
	// SetName 可选。贴纸所属的贴纸集名称
	SetName string `json:"set_name,omitempty"`
	// PremiumAnimation 可选。对于高级常规贴纸，贴纸的高级动画
	PremiumAnimation *File `json:"premium_animation,omitempty"`
	// MaskPosition 可选。对于口罩贴纸，应放置口罩的位置
	MaskPosition *MaskPosition `json:"mask_position,omitempty"`
	// CustomEmojiID 可选。对于自定义表情符号贴纸，自定义表情符号的唯一标识符
	CustomEmojiID string `json:"custom_emoji_id,omitempty"`
	// NeedsRepainting 可选。当贴纸在消息中必须重新着色为文本颜色、在表情状态中重新着色为 Telegram Premium 徽章颜色、在聊天照片上重新着色为白色，或在其他位置重新着色为强调色
	NeedsRepainting bool `json:"needs_repainting,omitempty"`
	// FileSize 可选。文件大小（以字节为单位）
	FileSize int `json:"file_size,omitempty"`
}

// StickerSet 该对象代表一个贴纸集
type StickerSet struct {
	// Name 贴纸组名称
	Name string `json:"name"`
	// Title 贴纸集标题
	Title string `json:"title"`
	// StickerType 集合中贴纸的类型，目前为“常规”、“面具”、“自定义表情符号”之一；对应 JSON 协议字面量依次为 `regular`、`mask`、`custom_emoji`
	StickerType string `json:"sticker_type"`
	// IsAnimated true，如果贴纸集包含动画贴纸
	IsAnimated bool `json:"is_animated"`
	// IsVideo true，如果贴纸集包含视频贴纸
	IsVideo bool `json:"is_video"`
	// ContainsMasks true，如果贴纸集包含蒙版
	ContainsMasks bool `json:"contains_masks"`
	// Stickers 所有套装贴纸列表
	Stickers []Sticker `json:"stickers"`
	// Thumbnail 可选。 .WEBP、.TGS 或 .WEBM 格式的贴纸集缩略图
	Thumbnail *PhotoSize `json:"thumbnail"`
}

// MaskPosition 该对象描述了默认情况下应放置遮罩的面部位置
type MaskPosition struct {
	// Point 面罩应相对放置的面部部分。 “额头”、“眼睛”、“嘴”或“下巴”之一；对应 JSON 协议字面量依次为 `forehead`、`eyes`、`mouth`、`chin`
	Point string `json:"point"`
	// XShift 按 X 轴移动，以根据面部尺寸缩放的面罩宽度（从左到右）进行测量。例如，选择 -1.0 会将蒙版放置在默认蒙版位置的左侧
	XShift float64 `json:"x_shift"`
	// YShift 按 Y 轴移动，以根据面部尺寸缩放的面罩高度（从上到下）进行测量。例如，1.0 会将蒙版放置在默认蒙版位置的正下方
	YShift float64 `json:"y_shift"`
	// Scale 掩模缩放系数。例如，2.0 表示双倍尺寸
	Scale float64 `json:"scale"`
}

// Game 这个对象代表一个游戏。使用 BotFather（https://t.me/botfather）创建和编辑游戏，它们的简称将作为唯一标识符
type Game struct {
	// Title 游戏名称
	Title string `json:"title"`
	// Description 游戏描述
	Description string `json:"description"`
	// Photo 将在聊天中的游戏消息中显示的照片
	Photo []PhotoSize `json:"photo"`
	// Text 可选。游戏消息中包含的游戏简短描述或高分。当机器人调用 setGameScore 时，可以自动编辑以包含游戏的当前高分，或者使用
	// editMessageText 手动编辑。 0-4096 个字符
	Text string `json:"text,omitempty"`
	// TextEntities 可选。文本中出现的特殊实体，例如用户名、URL、机器人命令等
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
	// Animation 可选。将在聊天的游戏消息中显示的动画。通过 BotFather（https://t.me/botfather）上传
	Animation Animation `json:"animation,omitempty"`
}

// GameHighScore 该对象代表游戏高分表的一行
type GameHighScore struct {
	// Position 在比赛高分表中的位置
	Position int `json:"position"`
	// User 用户
	User User `json:"user"`
	// Score 分数
	Score int `json:"score"`
}

// CallbackGame 表示回调游戏占位对象
type CallbackGame struct{}

// WebhookInfo 描述 Webhook 的当前状态
type WebhookInfo struct {
	// URL Webhook URL，如果未设置 webhook，可能为空
	URL string `json:"url"`
	// HasCustomCertificate 当为 Webhook 证书检查提供了自定义证书
	HasCustomCertificate bool `json:"has_custom_certificate"`
	// PendingUpdateCount 等待交付的更新数量
	PendingUpdateCount int `json:"pending_update_count"`
	// IPAddress 可选。当前使用的 webhook IP 地址
	IPAddress string `json:"ip_address,omitempty"`
	// LastErrorDate 可选。尝试通过 webhook 提供更新时发生的最近错误的 Unix 时间
	LastErrorDate int `json:"last_error_date,omitempty"`
	// LastErrorMessage 可选。尝试通过 Webhook 提供更新时发生的最新错误，采用人类可读格式的错误消息
	LastErrorMessage string `json:"last_error_message,omitempty"`
	// LastSynchronizationErrorDate 可选。尝试与 Telegram 数据中心同步可用更新时发生的最近错误的 Unix 时间
	LastSynchronizationErrorDate int `json:"last_synchronization_error_date,omitempty"`
	// MaxConnections 可选。用于更新传送的 Webhook 允许的最大并发 HTTPS 连接数
	MaxConnections int `json:"max_connections,omitempty"`
	// AllowedUpdates 可选。机器人订阅的更新类型列表。默认为除 chat_member、message_reaction 和
	// message_reaction_count 之外的所有更新类型
	AllowedUpdates []string `json:"allowed_updates,omitempty"`
}

// 如果当前设置了 Webhook，则 IsSet 返回 true。
func (info WebhookInfo) IsSet() bool {
	return info.URL != ""
}

// InlineQuery 该对象表示传入的内联查询。当用户发送空查询时，您的机器人可能会返回一些默认或趋势结果
type InlineQuery struct {
	// ID 此查询的唯一标识符
	ID string `json:"id"`
	// From 发件人
	From *User `json:"from"`
	// Query 查询文本（最多 256 个字符）
	Query string `json:"query"`
	// Offset 返回结果的偏移量，可以由机器人控制
	Offset string `json:"offset"`
	// ChatType 可选。发送内联查询的聊天类型。可以是与内联查询发送者进行私人聊天的“发送者”、“私人”、“组”、“超级群”或“频道”。对于从官方客户端和大多数第三方客户端发送的请求，聊天类型应始终已知，除非请求是从秘密聊天发送的；对应 JSON 协议字面量依次为 `sender`、`private`、`group`、`supergroup`、`channel`
	ChatType string `json:"chat_type,omitempty"`
	// Location 可选。发件人位置，仅适用于请求用户位置的机器人
	Location *Location `json:"location,omitempty"`
}

// InlineQueryResultCachedAudio 表示存储在 Telegram 服务器上的 MP3 音频文件的链接。默认情况下，该音频文件将由用户发送。
// 或者，您可以使用 input_message_content 发送包含指定内容而不是音频的消息
type InlineQueryResultCachedAudio struct {
	// Type 结果类型，必须是音频
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// AudioFileID 音频文件的有效文件标识符
	AudioID string `json:"audio_file_id"`
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string `json:"caption,omitempty"`
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是音频
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultCachedDocument 表示存储在 Telegram 服务器上的文件的链接。默认情况下，用户将发送带有可选标题的该文件。
// 或者，您可以使用 input_message_content 发送包含指定内容而不是文件的消息
type InlineQueryResultCachedDocument struct {
	// Type 结果类型，必须是文档
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// DocumentFileID 文件的有效文件标识符
	DocumentID string `json:"document_file_id"`
	// Title 结果的标题
	Title string `json:"title,omitempty"`
	// Caption 可选。待发送文档的标题，实体解析后0-1024个字符
	Caption string `json:"caption,omitempty"`
	// Description 可选。结果的简短描述
	Description string `json:"description,omitempty"`
	// ParseMode 可选。解析文档标题中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是文件
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultCachedGIF 是带有缓存 gif 的内联查询响应。
type InlineQueryResultCachedGIF struct {
	// Type 投票类型，“测验”或“常规”，默认为“常规”；对应 JSON 协议字面量依次为 `quiz`、`regular`
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节。
	ID string `json:"id"`
	// GifID GIF 文件的有效文件标识符。
	GIFID string `json:"gif_file_id"`
	// Title 曲目名称
	Title string `json:"title,omitempty"`
	// Caption 新的媒体标题，实体解析后为 0-1024 个字符。如果未指定，则保留原始标题
	Caption string `json:"caption,omitempty"`
	// ParseMode 解析消息文本中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 新标题中出现的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ReplyMarkup 附加接口选项。用于内联键盘、自定义回复键盘、删除回复键盘或强制用户回复的说明的 JSON 序列化对象
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 要发送的消息内容，而不是 GIF 动画。
	//
	// 可选
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultCachedMPEG4GIF 是带有缓存的内联查询响应
// H.264/MPEG-4 AVC 视频，无声音 gif。
type InlineQueryResultCachedMPEG4GIF struct {
	// Type 投票类型，“测验”或“常规”，默认为“常规”；对应 JSON 协议字面量依次为 `quiz`、`regular`
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64字节
	ID string `json:"id"`
	// MPEG4FileID MP4 文件的有效文件标识符
	MPEG4FileID string `json:"mpeg4_file_id"`
	// Title 曲目名称
	Title string `json:"title,omitempty"`
	// Caption 新的媒体标题，实体解析后为 0-1024 个字符。如果未指定，则保留原始标题
	Caption string `json:"caption,omitempty"`
	// ParseMode 解析消息文本中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// ParseMode 解析消息文本中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ReplyMarkup 附加接口选项。用于内联键盘、自定义回复键盘、删除回复键盘或强制用户回复的说明的 JSON 序列化对象
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 要发送的消息内容而不是视频动画。
	//
	// 可选
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultCachedPhoto 表示存储在 Telegram 服务器上的照片的链接。默认情况下，用户将发送带有可选标题的照片。或者，
// 您可以使用 input_message_content 发送包含指定内容而不是照片的消息
type InlineQueryResultCachedPhoto struct {
	// Type 结果类型，必须是照片
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// PhotoFileID 照片的有效文件标识符
	PhotoID string `json:"photo_file_id"`
	// Title 可选。结果的标题
	Title string `json:"title,omitempty"`
	// Description 可选。结果的简短描述
	Description string `json:"description,omitempty"`
	// Caption 可选。待发送照片的标题，实体解析后0-1024个字符
	Caption string `json:"caption,omitempty"`
	// ParseMode 可选。解析照片标题中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是照片
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultCachedSticker 代表存储在 Telegram 服务器上的贴纸的链接。默认情况下，此贴纸将由用户发送。或者，您可以使用
// input_message_content 发送包含指定内容而不是贴纸的消息
type InlineQueryResultCachedSticker struct {
	// Type 结果类型，必须是贴纸
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// StickerFileID 贴纸的有效文件标识符
	StickerID string `json:"sticker_file_id"`
	// Title 曲目名称
	Title string `json:"title"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是贴纸
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultCachedVideo 表示存储在 Telegram 服务器上的视频文件的链接。默认情况下，用户将发送带有可选标题的视频文件。
// 或者，您可以使用 input_message_content 发送包含指定内容而不是视频的消息
type InlineQueryResultCachedVideo struct {
	// Type 结果类型，必须是视频
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// VideoFileID 视频文件的有效文件标识符
	VideoID string `json:"video_file_id"`
	// Title 结果的标题
	Title string `json:"title"`
	// Description 可选。结果的简短描述
	Description string `json:"description,omitempty"`
	// Caption 可选。待发送视频的标题，实体解析后0-1024个字符
	Caption string `json:"caption,omitempty"`
	// ParseMode 可选。解析视频字幕中实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是视频
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultCachedVoice 表示存储在 Telegram 服务器上的语音消息的链接。默认情况下，该语音消息将由用户发送。或者，
// 您可以使用 input_message_content 发送具有指定内容的消息而不是语音消息
type InlineQueryResultCachedVoice struct {
	// Type 结果类型，必须是语音
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// VoiceFileID 语音消息的有效文件标识符
	VoiceID string `json:"voice_file_id"`
	// Title 语音消息标题
	Title string `json:"title"`
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string `json:"caption,omitempty"`
	// ParseMode 可选。解析语音消息标题中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是语音消息
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultArticle 表示文章或网页的链接
type InlineQueryResultArticle struct {
	// Type 结果类型，必须是文章
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// Title 结果标题
	Title string `json:"title"`
	// InputMessageContent 要发送的消息内容
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// URL 可选。结果的网址
	URL string `json:"url,omitempty"`
	// 如果您不想在消息中显示 URL，则 HideURL 传递 True。
	//
	// 可选
	HideURL bool `json:"hide_url,omitempty"`
	// Description 可选。结果的简短描述
	Description string `json:"description,omitempty"`
	// ThumbURL 结果缩略图的 URL
	//
	// 可选的
	ThumbURL string `json:"thumbnail_url,omitempty"`
	// ThumbWidth 缩略图宽度
	//
	// 可选的
	ThumbWidth int `json:"thumbnail_width,omitempty"`
	// ThumbHeight 缩略图高度
	//
	// 可选的
	ThumbHeight int `json:"thumbnail_height,omitempty"`
}

// InlineQueryResultAudio 表示 MP3 音频文件的链接。默认情况下，该音频文件将由用户发送。或者，您可以使用
// input_message_content 发送包含指定内容而不是音频的消息
type InlineQueryResultAudio struct {
	// Type 结果类型，必须是音频
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// AudioURL 音频文件的有效 URL
	URL string `json:"audio_url"`
	// Title 标题
	Title string `json:"title"`
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string `json:"caption,omitempty"`
	// ParseMode 可选。解析音频字幕中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// Performer 可选。表演者
	Performer string `json:"performer,omitempty"`
	// AudioDuration 可选。音频持续时间（以秒为单位）
	Duration int `json:"audio_duration,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是音频
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultContact 代表具有电话号码的联系人。默认情况下，此联系人将由用户发送。或者，您可以使用
// input_message_content 发送包含指定内容而不是联系人的消息
type InlineQueryResultContact struct {
	Type        string `json:"type"`         // Type 结果类型，必须联系
	ID          string `json:"id"`           // ID 该结果的唯一标识符，1-64 字节
	PhoneNumber string `json:"phone_number"` // PhoneNumber 联系人电话号码
	FirstName   string `json:"first_name"`   // FirstName 联系人的名字
	// LastName 可选。联系人的姓氏
	LastName string `json:"last_name"`
	// VCard 字段说明待补充。
	VCard string `json:"vcard"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是联系人
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
	// ThumbURL 字段说明待补充。
	ThumbURL string `json:"thumbnail_url"`
	// ThumbWidth 字段说明待补充。
	ThumbWidth int `json:"thumbnail_width"`
	// ThumbHeight 字段说明待补充。
	ThumbHeight int `json:"thumbnail_height"`
}

// InlineQueryResultGame 代表一个游戏
type InlineQueryResultGame struct {
	// Type 结果类型，必须是游戏
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// GameShortName 游戏简称
	GameShortName string `json:"game_short_name"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// InlineQueryResultDocument 表示文件的链接。默认情况下，用户将发送带有可选标题的该文件。或者，您可以使用
// input_message_content 发送包含指定内容而不是文件的消息。目前，只能使用此方法发送 .PDF 和 .ZIP 文件
type InlineQueryResultDocument struct {
	// Type 结果类型，必须是文档
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// Title 结果的标题
	Title string `json:"title"`
	// Caption 可选。待发送文档的标题，实体解析后0-1024个字符
	Caption string `json:"caption,omitempty"`
	// ParseMode 可选。解析文档标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替 parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// DocumentURL 文件的有效 URL
	URL string `json:"document_url"`
	// MimeType 文件内容的 MIME 类型，“application/pdf”或“application/zip”
	MimeType string `json:"mime_type"`
	// Description 可选。结果的简短描述
	Description string `json:"description,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是文件
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
	// ThumbURL 文件缩略图的 URL（仅限 jpeg）
	//
	// 可选的
	ThumbURL string `json:"thumbnail_url,omitempty"`
	// ThumbWidth 缩略图宽度
	//
	// 可选的
	ThumbWidth int `json:"thumbnail_width,omitempty"`
	// ThumbHeight 缩略图高度
	//
	// 可选的
	ThumbHeight int `json:"thumbnail_height,omitempty"`
}

// InlineQueryResultGIF 是内联查询响应 GIF。
type InlineQueryResultGIF struct {
	// Type 投票类型，“测验”或“常规”，默认为“常规”；对应 JSON 协议字面量依次为 `quiz`、`regular`
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节。
	ID string `json:"id"`
	// URL 用于发送更新的 HTTPS URL。使用空字符串删除 Webhook 集成
	URL string `json:"gif_url"`
	// ThumbURL 结果的静态（JPEG 或 GIF）或动画（MPEG4）缩略图的 URL。
	ThumbURL string `json:"thumbnail_url"`
	// Width 视频宽度
	Width int `json:"gif_width,omitempty"`
	// Height 视频高度
	Height int `json:"gif_height,omitempty"`
	// Duration 音频持续时间（以秒为单位）
	Duration int `json:"gif_duration,omitempty"`
	// Title 曲目名称
	Title string `json:"title,omitempty"`
	// Caption 新的媒体标题，实体解析后为 0-1024 个字符。如果未指定，则保留原始标题
	Caption string `json:"caption,omitempty"`
	// ParseMode 解析消息文本中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 新标题中出现的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ReplyMarkup 附加接口选项。用于内联键盘、自定义回复键盘、删除回复键盘或强制用户回复的说明的 JSON 序列化对象
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 要发送的消息内容，而不是 GIF 动画。
	//
	// 可选
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultLocation 表示地图上的位置。默认情况下，位置将由用户发送。或者，您可以使用 input_message_content
// 发送包含指定内容而不是位置的消息
type InlineQueryResultLocation struct {
	// Type 结果类型，必须是位置
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// Latitude 位置纬度（以度为单位）
	Latitude float64 `json:"latitude"`
	// Longitude 位置经度（以度为单位）
	Longitude float64 `json:"longitude"`
	// Title 地点名称
	Title string `json:"title"`
	// HorizontalAccuracy 可选。位置的不确定半径，以米为单位； 0-1500
	HorizontalAccuracy float64 `json:"horizontal_accuracy,omitempty"`
	// LivePeriod 可选。可以更新位置的时间段（以秒为单位），必须介于 60 到 86400 之间，对于可以无限编辑的实时位置，则为 0x7FFFFFFF
	LivePeriod int `json:"live_period,omitempty"`
	// Heading 可选。对于实时位置，用户移动的方向（以度为单位）。如果指定，则必须介于 1 到 360 之间
	Heading int `json:"heading,omitempty"`
	// ProximityAlertRadius 可选。对于实时位置，有关接近另一个聊天成员的接近警报的最大距离（以米为单位）。如果指定，则必须介于 1 和 100000
	// 之间
	ProximityAlertRadius int `json:"proximity_alert_radius,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是位置
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
	// ThumbURL 结果缩略图的 URL
	//
	// 可选的
	ThumbURL string `json:"thumbnail_url,omitempty"`
	// ThumbWidth 缩略图宽度
	//
	// 可选的
	ThumbWidth int `json:"thumbnail_width,omitempty"`
	// ThumbHeight 缩略图高度
	//
	// 可选的
	ThumbHeight int `json:"thumbnail_height,omitempty"`
}

// InlineQueryResultMPEG4GIF 是内联查询响应 MPEG4 GIF。
type InlineQueryResultMPEG4GIF struct {
	// Type 投票类型，“测验”或“常规”，默认为“常规”；对应 JSON 协议字面量依次为 `quiz`、`regular`
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64字节
	ID string `json:"id"`
	// URL 用于发送更新的 HTTPS URL。使用空字符串删除 Webhook 集成
	URL string `json:"mpeg4_url"`
	// Width 视频宽度
	Width int `json:"mpeg4_width,omitempty"`
	// Height 视频高度
	Height int `json:"mpeg4_height,omitempty"`
	// Duration 音频持续时间（以秒为单位）
	Duration int `json:"mpeg4_duration,omitempty"`
	// ThumbURL 结果的静态（JPEG 或 GIF）或动画（MPEG4）缩略图的 URL。
	ThumbURL string `json:"thumbnail_url"`
	// Title 曲目名称
	Title string `json:"title,omitempty"`
	// Caption 新的媒体标题，实体解析后为 0-1024 个字符。如果未指定，则保留原始标题
	Caption string `json:"caption,omitempty"`
	// ParseMode 解析消息文本中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 新标题中出现的特殊实体的 JSON 序列化列表，可以指定它而不是 parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ReplyMarkup 附加接口选项。用于内联键盘、自定义回复键盘、删除回复键盘或强制用户回复的说明的 JSON 序列化对象
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 要发送的消息内容而不是视频动画
	//
	// 可选的
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultPhoto 代表照片的链接。默认情况下，用户将发送带有可选标题的照片。或者，您可以使用 input_message_content
// 发送包含指定内容而不是照片的消息
type InlineQueryResultPhoto struct {
	// Type 结果类型，必须是照片
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// PhotoURL 照片的有效 URL。照片必须为 JPEG 格式。照片大小不得超过 5MB
	URL string `json:"photo_url"`
	// Mime类型
	MimeType string `json:"mime_type"`
	// PhotoWidth 可选。照片的宽度
	Width int `json:"photo_width,omitempty"`
	// PhotoHeight 可选。照片高度
	Height int `json:"photo_height,omitempty"`
	// ThumbURL 照片缩略图的 URL。
	//
	// 可选
	ThumbURL string `json:"thumbnail_url,omitempty"`
	// Title 可选。结果的标题
	Title string `json:"title,omitempty"`
	// Description 可选。结果的简短描述
	Description string `json:"description,omitempty"`
	// Caption 可选。待发送照片的标题，实体解析后0-1024个字符
	Caption string `json:"caption,omitempty"`
	// ParseMode 可选。解析照片标题中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是照片
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultVenue 代表一个场地。默认情况下，地点将由用户发送。或者，您可以使用 input_message_content
// 发送具有指定内容而不是地点的消息
type InlineQueryResultVenue struct {
	// Type 结果类型，必须是场地
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// Latitude 场地位置的纬度（以度为单位）
	Latitude float64 `json:"latitude"`
	// Longitude 场地位置的经度（以度为单位）
	Longitude float64 `json:"longitude"`
	// Title 场地名称
	Title string `json:"title"`
	// Address 场地地址
	Address string `json:"address"`
	// FoursquareID 可选。场地的 Foursquare 标识符（如果已知）
	FoursquareID string `json:"foursquare_id,omitempty"`
	// FoursquareType 可选。场地的 Foursquare 类型（如果已知）。 （例如，“arts_entertainment/default”、
	// “arts_entertainment/aquarium”或“food/icecream”。）
	FoursquareType string `json:"foursquare_type,omitempty"`
	// GooglePlaceID 可选。地点的 Google 地方信息标识符
	GooglePlaceID string `json:"google_place_id,omitempty"`
	// GooglePlaceType 可选。 Google 地方信息的场地类型。 （请参阅支持的类型。）
	GooglePlaceType string `json:"google_place_type,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。发送消息的内容而不是发送地点
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
	// ThumbURL 结果缩略图的 URL
	//
	// 可选的
	ThumbURL string `json:"thumbnail_url,omitempty"`
	// ThumbWidth 缩略图宽度
	//
	// 可选的
	ThumbWidth int `json:"thumbnail_width,omitempty"`
	// ThumbHeight 缩略图高度
	//
	// 可选的
	ThumbHeight int `json:"thumbnail_height,omitempty"`
}

// InlineQueryResultVideo 表示指向包含嵌入式视频播放器或视频文件的页面的链接。默认情况下，用户将发送带有可选标题的视频文件。或者，您可以使用
// input_message_content 发送包含指定内容而不是视频的消息
type InlineQueryResultVideo struct {
	// Type 结果类型，必须是视频
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// VideoURL 嵌入式视频播放器或视频文件的有效 URL
	URL string `json:"video_url"`
	// MimeType 视频 URL 内容的 MIME 类型，“text/html”或“video/mp4”
	MimeType string `json:"mime_type"`
	//ThumbURL 视频缩略图的 URL（仅限 jpeg）
	//可选的
	ThumbURL string `json:"thumbnail_url,omitempty"`
	// Title 结果的标题
	Title string `json:"title"`
	// Caption 可选。待发送视频的标题，实体解析后0-1024个字符
	Caption string `json:"caption,omitempty"`
	// ParseMode 可选。解析视频标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替 parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// VideoWidth 可选。视频宽度
	Width int `json:"video_width,omitempty"`
	// VideoHeight 可选。视频高度
	Height int `json:"video_height,omitempty"`
	// VideoDuration 可选。视频时长（以秒为单位）
	Duration int `json:"video_duration,omitempty"`
	// Description 可选。结果的简短描述
	Description string `json:"description,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是视频。如果使用 InlineQueryResultVideo 发送 HTML
	// 页面作为结果（例如 YouTube 视频），则需要此字段
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// InlineQueryResultVoice 表示指向使用 OPUS 编码的 .OGG 容器中的录音的链接。默认情况下，此录音将由用户发送。或者，您可以使用
// input_message_content 发送具有指定内容的消息而不是语音消息
type InlineQueryResultVoice struct {
	// Type 结果类型，必须是语音
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// VoiceURL 录音的有效 URL
	URL string `json:"voice_url"`
	// Title 录音标题
	Title string `json:"title"`
	// Caption 可选。标题，实体解析后0-1024个字符
	Caption string `json:"caption,omitempty"`
	// ParseMode 可选。解析语音消息标题中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// VoiceDuration 可选。录音时长（以秒为单位）
	Duration int `json:"voice_duration,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是录音
	InputMessageContent interface{} `json:"input_message_content,omitempty"`
}

// ChosenInlineResult 表示由用户选择并发送给其聊天伙伴的内联查询的结果
type ChosenInlineResult struct {
	// ResultID 所选结果的唯一标识符
	ResultID string `json:"result_id"`
	// From 选择结果的用户
	From *User `json:"from"`
	// Location 可选。发件人位置，仅适用于需要用户位置的机器人
	Location *Location `json:"location,omitempty"`
	// InlineMessageID 可选。发送的内联消息的标识符。仅当消息附加内联键盘时才可用。也将在回调查询中收到，并可用于编辑消息
	InlineMessageID string `json:"inline_message_id,omitempty"`
	// Query 用于获取结果的查询
	Query string `json:"query"`
}

// SentWebAppMessage 描述由 Web 应用程序代表用户发送的内联消息
type SentWebAppMessage struct {
	// InlineMessageID 可选。发送的内联消息的标识符。仅当消息附加内联键盘时才可用
	InlineMessageID string `json:"inline_message_id,omitempty"`
}

// SentGuestMessage 描述由访客机器人发送的内联消息
type SentGuestMessage struct {
	// InlineMessageID 发送的内联消息的标识符
	InlineMessageID string `json:"inline_message_id,omitempty"`
}

// InputTextMessageContent 表示作为内联查询结果发送的文本消息的内容
type InputTextMessageContent struct {
	// MessageText 要发送的消息文本，1-4096 个字符
	Text string `json:"message_text"`
	// ParseMode 可选。解析消息文本中的实体的模式。有关更多详细信息，请参阅格式选项：https://core.telegram.org/bots/api#formatting-options
	ParseMode string `json:"parse_mode,omitempty"`
	// Entities 可选。消息文本中出现的特殊实体列表，可以指定它来代替 parse_mode
	Entities []MessageEntity `json:"entities,omitempty"`
	// LinkPreviewOptions 可选。消息的链接预览生成选项
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
	// DisableWebPagePreview 禁用已发送消息中链接的链接预览
	//
	// 可选的
	DisableWebPagePreview bool `json:"disable_web_page_preview,omitempty"`
}

// InputLocationMessageContent 表示作为内联查询结果发送的位置消息的内容
type InputLocationMessageContent struct {
	// Latitude 位置的纬度（以度为单位）
	Latitude float64 `json:"latitude"`
	// Longitude 位置的经度（以度为单位）
	Longitude float64 `json:"longitude"`
	// HorizontalAccuracy 可选。位置的不确定半径，以米为单位； 0-1500
	HorizontalAccuracy float64 `json:"horizontal_accuracy,omitempty"`
	// LivePeriod 可选。可以更新位置的时间段（以秒为单位），必须介于 60 到 86400 之间，对于可以无限编辑的实时位置，则为 0x7FFFFFFF
	LivePeriod int `json:"live_period,omitempty"`
	// Heading 可选。对于实时位置，用户移动的方向（以度为单位）。如果指定，则必须介于 1 到 360 之间
	Heading int `json:"heading,omitempty"`
	// ProximityAlertRadius 可选。对于实时位置，有关接近另一个聊天成员的接近警报的最大距离（以米为单位）。如果指定，则必须介于 1 和 100000
	// 之间
	ProximityAlertRadius int `json:"proximity_alert_radius,omitempty"`
}

// InputVenueMessageContent 表示作为内联查询结果发送的场所消息的内容
type InputVenueMessageContent struct {
	// Latitude 地点的纬度（以度为单位）
	Latitude float64 `json:"latitude"`
	// Longitude 地点的经度（以度为单位）
	Longitude float64 `json:"longitude"`
	// Title 场地名称
	Title string `json:"title"`
	// Address 场地地址
	Address string `json:"address"`
	// FoursquareID 可选。场地的 Foursquare 标识符（如果已知）
	FoursquareID string `json:"foursquare_id,omitempty"`
	// FoursquareType 可选。场地的 Foursquare 类型（如果已知）。 （例如，“arts_entertainment/default”、
	// “arts_entertainment/aquarium”或“food/icecream”。）
	FoursquareType string `json:"foursquare_type,omitempty"`
	// GooglePlaceID 可选。地点的 Google 地方信息标识符
	GooglePlaceID string `json:"google_place_id,omitempty"`
	// GooglePlaceType 可选。 Google 地方信息的场地类型。 （请参阅支持的类型。）
	GooglePlaceType string `json:"google_place_type,omitempty"`
}

// InputContactMessageContent 表示作为内联查询结果发送的联系消息的内容
type InputContactMessageContent struct {
	// PhoneNumber 联系人电话号码
	PhoneNumber string `json:"phone_number"`
	// FirstName 联系人的名字
	FirstName string `json:"first_name"`
	// LastName 可选。联系人的姓氏
	LastName string `json:"last_name,omitempty"`
	// Vcard 可选。 vCard 形式的有关联系人的附加数据，0-2048 字节
	VCard string `json:"vcard,omitempty"`
}

// InputInvoiceMessageContent 表示作为内联查询结果发送的发票消息的内容
type InputInvoiceMessageContent struct {
	// Title 产品名称，1-32个字符
	Title string `json:"title"`
	// Description 产品描述，1-255 个字符
	Description string `json:"description"`
	// Payload 机器人定义的发票有效负载，1-128 字节。这不会向用户显示，请将其用于您的内部流程
	Payload string `json:"payload"`
	// ProviderToken 可选。支付提供商令牌，通过 @BotFather（https://t.me/botfather）获得。在 Telegram Stars 中传递一个空字符串用于付款
	ProviderToken string `json:"provider_token"`
	// Currency 三字母 ISO 4217 货币代码；请参阅 https://core.telegram.org/bots/payments#supported-currencies 了解受支持的货币。通过“XTR”在 Telegram Stars 中付款
	Currency string `json:"currency"`
	// Prices 价格细分，JSON 序列化的组件列表（例如产品价格、税费、折扣、送货成本、送货税、奖金等）。必须仅包含一项用于 Telegram Stars
	// 付款的项目
	Prices []LabeledPrice `json:"prices"`
	// MaxTipAmount 可选。以货币最小单位（整数，非浮点/双精度）表示的小费的最大接受金额。例如，对于 1.45 美元的最大小费，请通过 max_tip_amount = 145。请参阅currency.json（https://core.telegram.org/bots/payments#supported-currencies） 中的 exp 参数，它显示每种货币小数点后的位数（大多数货币为 2）。默认为 0。不支持 Telegram Stars 中的付款
	MaxTipAmount int `json:"max_tip_amount,omitempty"`
	// SuggestedTipAmounts 可选。一个 JSON 序列化的数组，其中包含以货币最小单位表示的建议小费金额（整数，而不是浮点/双精度）。最多可以指定 4
	// 个建议小费金额。建议的小费金额必须为正数，按严格递增的顺序传递，并且不得超过 max_tip_amount
	SuggestedTipAmounts []int `json:"suggested_tip_amounts,omitempty"`
	// ProviderData 可选。发票数据的 JSON 序列化对象，将与支付提供商共享。支付提供商应提供必填字段的详细说明
	ProviderData string `json:"provider_data,omitempty"`
	// PhotoURL 可选。发票的产品照片的 URL。可以是商品照片或服务的营销图像
	PhotoURL string `json:"photo_url,omitempty"`
	// PhotoSize 可选。照片大小（以字节为单位）
	PhotoSize int `json:"photo_size,omitempty"`
	// PhotoWidth 可选。照片宽度
	PhotoWidth int `json:"photo_width,omitempty"`
	// PhotoHeight 可选。照片高度
	PhotoHeight int `json:"photo_height,omitempty"`
	// NeedName 可选。如果您需要用户的全名才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedName bool `json:"need_name,omitempty"`
	// NeedPhoneNumber 可选。如果您需要用户的电话号码才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedPhoneNumber bool `json:"need_phone_number,omitempty"`
	// NeedEmail 可选。如果您需要用户的电子邮件地址才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedEmail bool `json:"need_email,omitempty"`
	// NeedShippingAddress 可选。如果您需要用户的送货地址才能完成订单，请传递 True。 Telegram Stars 中的付款被忽略
	NeedShippingAddress bool `json:"need_shipping_address,omitempty"`
	// SendPhoneNumberToProvider 可选。如果应将用户的电话号码发送给提供商，则传递 True。 Telegram Stars 中的付款被忽略
	SendPhoneNumberToProvider bool `json:"send_phone_number_to_provider,omitempty"`
	// SendEmailToProvider 可选。如果应将用户的电子邮件地址发送给提供商，则传递 True。 Telegram Stars 中的付款被忽略
	SendEmailToProvider bool `json:"send_email_to_provider,omitempty"`
	// IsFlexible 可选。如果最终价格取决于运输方式，则为 True。 Telegram Stars 中的付款被忽略
	IsFlexible bool `json:"is_flexible,omitempty"`
}

// LabeledPrice 该对象代表商品或服务价格的一部分
type LabeledPrice struct {
	// Label 部分标签
	Label string `json:"label"`
	// Amount 以货币的最小单位表示的产品价格（整数，而不是浮点/双精度）。例如，价格为 1.45 美元，通行证金额 = 145。请参阅currency.json（https://core.telegram.org/bots/payments#supported-currencies） 中的 exp 参数，它显示每种货币小数点后的位数（大多数货币为 2）
	Amount int `json:"amount"`
}

// Invoice 该对象包含有关发票的基本信息
type Invoice struct {
	// Title 产品名称
	Title string `json:"title"`
	// Description 产品描述
	Description string `json:"description"`
	// StartParameter 可用于生成此发票的独特机器人深度链接参数
	StartParameter string `json:"start_parameter"`
	// Currency 三字母 ISO 4217 货币代码，或用于 Telegram Stars 付款的“XTR”
	Currency string `json:"currency"`
	// TotalAmount 以货币最小单位表示的总价（整数，非浮点/双精度）。例如，价格为 1.45 美元，通行证金额 = 145。请参阅currency.json（https://core.telegram.org/bots/payments#supported-currencies） 中的 exp 参数，它显示每种货币小数点后的位数（大多数货币为 2）
	TotalAmount int `json:"total_amount"`
}

// ShippingAddress 该对象代表一个送货地址
type ShippingAddress struct {
	// CountryCode 两个字母的 ISO 3166-1 alpha-2 国家/地区代码
	CountryCode string `json:"country_code"`
	// State 注明（如果适用）
	State string `json:"state"`
	// City 城市
	City string `json:"city"`
	// StreetLine1 第一行为地址
	StreetLine1 string `json:"street_line1"`
	// StreetLine2 第二行为地址
	StreetLine2 string `json:"street_line2"`
	// PostCode 地址 邮政编码
	PostCode string `json:"post_code"`
}

// OrderInfo 该对象表示有关订单的信息
type OrderInfo struct {
	// Name 可选。用户名
	Name string `json:"name,omitempty"`
	// PhoneNumber 可选。用户的电话号码
	PhoneNumber string `json:"phone_number,omitempty"`
	// Email 可选。用户邮箱
	Email string `json:"email,omitempty"`
	// ShippingAddress 可选。用户送货地址
	ShippingAddress *ShippingAddress `json:"shipping_address,omitempty"`
}

// ShippingOption 该对象代表一种运输选项
type ShippingOption struct {
	// ID 运输选项标识符
	ID string `json:"id"`
	// Title 选项标题
	Title string `json:"title"`
	// Prices 价格部分清单
	Prices []LabeledPrice `json:"prices"`
}

// SuccessfulPayment 该对象包含成功支付的基本信息。请注意，如果买家在此交易后向相关支付提供商发起退款，则资金可能会从您的余额中扣除。这超出了
// Telegram 的控制范围
type SuccessfulPayment struct {
	// Currency 三字母 ISO 4217 货币代码，或用于 Telegram Stars 付款的“XTR”
	Currency string `json:"currency"`
	// TotalAmount 以货币最小单位表示的总价（整数，非浮点/双精度）。例如，价格为 1.45 美元，通行证金额 = 145。请参阅currency.json（https://core.telegram.org/bots/payments#supported-currencies） 中的 exp 参数，它显示每种货币小数点后的位数（大多数货币为 2）
	TotalAmount int `json:"total_amount"`
	// InvoicePayload 机器人指定的发票有效负载
	InvoicePayload string `json:"invoice_payload"`
	// SubscriptionExpirationDate 可选。订阅的到期日期（Unix 时间）；仅适用于定期付款
	SubscriptionExpirationDate int64 `json:"subscription_expiration_date,omitempty"`
	// IsRecurring 可选。当付款是订阅的定期付款
	IsRecurring bool `json:"is_recurring,omitempty"`
	// IsFirstRecurring 可选。当付款是订阅的第一次付款
	IsFirstRecurring bool `json:"is_first_recurring,omitempty"`
	// ShippingOptionID 可选。用户选择的运输选项的标识符
	ShippingOptionID string `json:"shipping_option_id,omitempty"`
	// OrderInfo 可选。用户提供的订单信息
	OrderInfo *OrderInfo `json:"order_info,omitempty"`
	// TelegramPaymentChargeID 电报付款标识符
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	// ProviderPaymentChargeID 提供商付款标识符
	ProviderPaymentChargeID string `json:"provider_payment_charge_id"`
}

// ShippingQuery 该对象包含有关传入运输查询的信息
type ShippingQuery struct {
	// ID 唯一查询标识符
	ID string `json:"id"`
	// From 发送查询的用户
	From *User `json:"from"`
	// InvoicePayload 机器人指定的发票有效负载
	InvoicePayload string `json:"invoice_payload"`
	// ShippingAddress 用户指定的送货地址
	ShippingAddress *ShippingAddress `json:"shipping_address"`
}

// PreCheckoutQuery 该对象包含有关传入预结帐查询的信息
type PreCheckoutQuery struct {
	// ID 唯一查询标识符
	ID string `json:"id"`
	// From 发送查询的用户
	From *User `json:"from"`
	// Currency 三字母 ISO 4217 货币代码，或用于 Telegram Stars 付款的“XTR”
	Currency string `json:"currency"`
	// TotalAmount 以货币最小单位表示的总价（整数，非浮点/双精度）。例如，价格为 1.45 美元，通行证金额 = 145。请参阅currency.json（https://core.telegram.org/bots/payments#supported-currencies） 中的 exp 参数，它显示每种货币小数点后的位数（大多数货币为 2）
	TotalAmount int `json:"total_amount"`
	// InvoicePayload 机器人指定的发票有效负载
	InvoicePayload string `json:"invoice_payload"`
	// ShippingOptionID 可选。用户选择的运输选项的标识符
	ShippingOptionID string `json:"shipping_option_id,omitempty"`
	// OrderInfo 可选。用户提供的订单信息
	OrderInfo *OrderInfo `json:"order_info,omitempty"`
}

// ChatID 表示数字聊天 ID 或 @username。
// Value 联合类型的实际值。
type ChatID struct{ Value any }

// MarshalJSON 只允许输出 int64 或 string。
func (id ChatID) MarshalJSON() ([]byte, error) {
	switch value := id.Value.(type) {
	case int64, string:
		return json.Marshal(value)
	default:
		return nil, fmt.Errorf("tgbotapi: ChatID 必须是 int64 或 string，当前为 %T", id.Value)
	}
}

// UnmarshalJSON 兼容数字和字符串聊天 ID。
func (id *ChatID) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		id.Value = s
		return nil
	}
	var n json.Number
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&n); err != nil {
		return err
	}
	i, err := n.Int64()
	if err != nil {
		return err
	}
	id.Value = i
	return nil
}

// ChatFullInfo 该对象包含有关聊天的完整信息
type ChatFullInfo struct {
	// ID 此聊天的唯一标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号 64 位整数或双精度浮点类型可以安全地存储此标识符
	ID int64 `json:"id"`
	// Type 聊天类型，可以是“私人”、“群组”、“超级群组”或“频道”；对应 JSON 协议字面量依次为 `private`、`group`、`supergroup`、`channel`
	Type string `json:"type"`
	// Title 可选。标题，适用于超级群组、频道和群聊
	Title *string `json:"title,omitempty"`
	// Username 可选。用户名，用于私人聊天、超级群和频道（如果有）
	Username *string `json:"username,omitempty"`
	// FirstName 可选。私人聊天中对方的名字
	FirstName *string `json:"first_name,omitempty"`
	// LastName 可选。私人聊天中对方的姓氏
	LastName *string `json:"last_name,omitempty"`
	// IsForum 可选。当超级群聊天是论坛（已启用主题）
	IsForum *bool `json:"is_forum,omitempty"`
	// IsDirectMessages 可选。当聊天是某个频道的私信聊天
	IsDirectMessages *bool `json:"is_direct_messages,omitempty"`
	// AccentColorID 聊天名称的强调色标识符以及聊天照片、回复标题和链接预览的背景。有关更多详细信息，请参阅强调色
	AccentColorID int64 `json:"accent_color_id"`
	// MaxReactionCount 聊天中一条消息可以设置的最大反应次数
	MaxReactionCount int64 `json:"max_reaction_count"`
	// Photo 可选。聊天照片
	Photo *ChatPhoto `json:"photo,omitempty"`
	// ActiveUsernames 可选。如果非空，则所有活动聊天用户名的列表；用于私人聊天、超级群组和频道
	ActiveUsernames *[]string `json:"active_usernames,omitempty"`
	// Birthdate 可选。对于私人聊天，用户的出生日期
	Birthdate *Birthdate `json:"birthdate,omitempty"`
	// BusinessIntro 可选。对于与企业帐户的私人聊天，企业的介绍
	BusinessIntro *BusinessIntro `json:"business_intro,omitempty"`
	// BusinessLocation 可选。对于与企业帐户的私人聊天，企业的位置
	BusinessLocation *BusinessLocation `json:"business_location,omitempty"`
	// BusinessOpeningHours 可选。对于与企业帐户的私人聊天，企业的营业时间
	BusinessOpeningHours *BusinessOpeningHours `json:"business_opening_hours,omitempty"`
	// PersonalChat 可选。对于私人聊天，用户的个人频道
	PersonalChat *Chat `json:"personal_chat,omitempty"`
	// ParentChat 可选。对应频道聊天信息；仅适用于直接消息聊天
	ParentChat *Chat `json:"parent_chat,omitempty"`
	// AvailableReactions 可选。聊天中允许的可用反应列表。如果省略，则允许所有表情符号反应
	AvailableReactions *[]ReactionType `json:"available_reactions,omitempty"`
	// BackgroundCustomEmojiID 可选。聊天为回复标题和链接预览背景选择的表情符号的自定义表情符号标识符
	BackgroundCustomEmojiID *string `json:"background_custom_emoji_id,omitempty"`
	// ProfileAccentColorID 可选。聊天配置文件背景的强调色标识符。有关更多详细信息，请参阅配置文件强调色
	ProfileAccentColorID *int64 `json:"profile_accent_color_id,omitempty"`
	// ProfileBackgroundCustomEmojiID 可选。聊天为其个人资料背景选择的表情符号的自定义表情符号标识符
	ProfileBackgroundCustomEmojiID *string `json:"profile_background_custom_emoji_id,omitempty"`
	// EmojiStatusCustomEmojiID 可选。聊天或私人聊天中对方的表情符号状态的自定义表情符号标识符
	EmojiStatusCustomEmojiID *string `json:"emoji_status_custom_emoji_id,omitempty"`
	// EmojiStatusExpirationDate 可选。聊天或私人聊天中对方的表情符号状态的到期日期（Unix 时间）（如果有）
	EmojiStatusExpirationDate *int64 `json:"emoji_status_expiration_date,omitempty"`
	// Bio 可选。私人聊天中对方的简介
	Bio *string `json:"bio,omitempty"`
	// HasPrivateForwards 可选。当私人聊天中另一方的隐私设置允许仅在与用户聊天时使用 tg://user?id=<user_id> 链接
	HasPrivateForwards *bool `json:"has_private_forwards,omitempty"`
	// HasRestrictedVoiceAndVideoMessages 可选。是的，如果对方的隐私设置限制在私人聊天中发送语音和视频留言消息
	HasRestrictedVoiceAndVideoMessages *bool `json:"has_restricted_voice_and_video_messages,omitempty"`
	// JoinToSendMessages 可选。确实如此，如果用户需要加入超级群才能发送消息
	JoinToSendMessages *bool `json:"join_to_send_messages,omitempty"`
	// JoinByRequest 可选。确实如此，如果所有不使用邀请链接直接加入超级群的用户都需要得到超级群管理员的批准
	JoinByRequest *bool `json:"join_by_request,omitempty"`
	// Description 可选。描述，适用于群组、超级群组和频道聊天
	Description *string `json:"description,omitempty"`
	// InviteLink 可选。主要邀请链接，用于群组、超级群组和频道聊天
	InviteLink *string `json:"invite_link,omitempty"`
	// PinnedMessage 可选。最近固定的消息（按发送日期）
	PinnedMessage *Message `json:"pinned_message,omitempty"`
	// Permissions 可选。组和超级群的默认聊天成员权限
	Permissions *ChatPermissions `json:"permissions,omitempty"`
	// AcceptedGiftTypes 有关聊天或私人聊天的相应用户接受的礼物类型的信息
	AcceptedGiftTypes AcceptedGiftTypes `json:"accepted_gift_types"`
	// CanSendPaidMedia 可选。确实如此，如果付费媒体消息可以发送或转发到聊天频道。该字段仅适用于频道聊天
	CanSendPaidMedia *bool `json:"can_send_paid_media,omitempty"`
	// SlowModeDelay 可选。对于超级群，每个非特权用户发送的连续消息之间允许的最小延迟；几秒钟内
	SlowModeDelay *int64 `json:"slow_mode_delay,omitempty"`
	// UnrestrictBoostCount 可选。对于超级群，非管理员用户需要添加的最小提升次数，以忽略慢速模式和聊天权限
	UnrestrictBoostCount *int64 `json:"unrestrict_boost_count,omitempty"`
	// MessageAutoDeleteTime 可选。过了该时间，发送到聊天室的所有消息将被自动删除；几秒钟内
	MessageAutoDeleteTime *int64 `json:"message_auto_delete_time,omitempty"`
	// HasAggressiveAntiSpamEnabled 可选。确实如此，如果在超级群中启用了积极的反垃圾邮件检查。该字段仅适用于聊天管理员
	HasAggressiveAntiSpamEnabled *bool `json:"has_aggressive_anti_spam_enabled,omitempty"`
	// HasHiddenMembers 可选。是的，如果非管理员只能获取聊天中的机器人和管理员列表
	HasHiddenMembers *bool `json:"has_hidden_members,omitempty"`
	// HasProtectedContent 可选。是的，如果来自聊天的消息无法转发到其他聊天
	HasProtectedContent *bool `json:"has_protected_content,omitempty"`
	// HasVisibleHistory 可选。确实，如果新的聊天成员可以访问旧消息；仅聊天管理员可用
	HasVisibleHistory *bool `json:"has_visible_history,omitempty"`
	// StickerSetName 可选。对于超级群组，群组贴纸集的名称
	StickerSetName *string `json:"sticker_set_name,omitempty"`
	// CanSetStickerSet 可选。是的，如果机器人可以更改群组贴纸集
	CanSetStickerSet *bool `json:"can_set_sticker_set,omitempty"`
	// CustomEmojiStickerSetName 可选。对于超级群，该组的自定义表情符号贴纸集的名称。该组中的自定义表情符号可供组中的所有用户和机器人使用
	CustomEmojiStickerSetName *string `json:"custom_emoji_sticker_set_name,omitempty"`
	// LinkedChatID 可选。链接聊天的唯一标识符，即频道的讨论组标识符，反之亦然；用于超级群组和频道聊天。该标识符可能大于 32 位，并且某些编程语言在解释它时可能存在困难/静默错误。但它小于 52 位，因此有符号 64 位整数或双精度浮点类型可以安全地存储此标识符
	LinkedChatID *int64 `json:"linked_chat_id,omitempty"`
	// Location 可选。对于超级群，超级群连接到的位置
	Location *ChatLocation `json:"location,omitempty"`
	// Rating 可选。对于私人聊天，用户的评级（如果有）
	Rating *UserRating `json:"rating,omitempty"`
	// FirstProfileAudio 可选。对于私人聊天，第一个音频添加到用户的个人资料中
	FirstProfileAudio *Audio `json:"first_profile_audio,omitempty"`
	// UniqueGiftColors 可选。基于独特礼物的配色方案，必须用于聊天名称、消息回复和链接预览
	UniqueGiftColors *UniqueGiftColors `json:"unique_gift_colors,omitempty"`
	// PaidMessageStarCount 可选。一般用户向聊天室发送消息所需支付的 Telegram Stars 数量
	PaidMessageStarCount *int64 `json:"paid_message_star_count,omitempty"`
	// GuardBot 可选。处理聊天中的加入请求查询的机器人。该字段仅适用于聊天管理员
	GuardBot *User `json:"guard_bot,omitempty"`
	// Community 可选。聊天所属的社区
	Community *Community `json:"community,omitempty"`
	// TonWalletCard 可选。对于私人聊天，用户的 TON 钱包卡片，显示在其个人资料页面上
	TonWalletCard *TonWalletCard `json:"ton_wallet_card,omitempty"`
	// ShareTheme 可选。对于私人聊天、超级群和频道，分享用户或聊天链接的界面主题；如果使用默认主题则省略
	ShareTheme *ChatShareTheme `json:"share_theme,omitempty"`
}

// InaccessibleMessage 该对象描述已删除或机器人无法访问的消息
type InaccessibleMessage struct {
	// Chat 聊天消息所属
	Chat Chat `json:"chat"`
	// MessageID 聊天内的唯一消息标识符
	MessageID int64 `json:"message_id"`
	// Date 始终为 0。该字段可用于区分常规消息和不可访问消息
	Date int64 `json:"date"`
}

// TextQuote 该对象包含有关给定消息回复的消息的引用部分的信息
type TextQuote struct {
	// Text 由给定消息回复的消息引用部分的文本；如果引用选自富消息则可能为空
	Text string `json:"text"`
	// Entities 可选。报价中出现的特殊实体。目前，只有粗体、斜体、下划线、删除线、剧透、custom_emoji 和 date_time 实体保留在引号中
	Entities *[]MessageEntity `json:"entities,omitempty"`
	// RichTexts 可选。如果引用选自富消息，则为引用的富文本。只能包含纯文本、RichTextBold、RichTextItalic、RichTextUnderline、RichTextStrikethrough、RichTextSpoiler、RichTextSubscript、RichTextSuperscript、RichTextDateTime、RichTextCustomEmoji、RichTextMathematicalExpression 及它们组成的数组
	RichTexts *[]RichText `json:"rich_texts,omitempty"`
	// Position 原始消息中的近似引用位置（以发件人指定的 UTF-16 代码单元表示）
	Position int64 `json:"position"`
	// IsManual 可选。当报价是由消息发送者手动选择的。否则，报价将由服务器自动添加
	IsManual *bool `json:"is_manual,omitempty"`
}

// ExternalReplyInfo 此对象包含有关正在回复的消息的信息，该消息可能来自另一个聊天或论坛主题
type ExternalReplyInfo struct {
	// Origin 给定消息回复的消息来源
	Origin MessageOrigin `json:"origin"`
	// Chat 可选。原始消息所属的聊天室。仅当聊天是超级群或频道时才可用
	Chat *Chat `json:"chat,omitempty"`
	// MessageID 可选。原始聊天中的唯一消息标识符。仅当原始聊天是超级群或频道时才可用
	MessageID *int64 `json:"message_id,omitempty"`
	// LinkPreviewOptions 可选。用于原始消息链接预览生成的选项（如果是文本消息）
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
	// Animation 可选。消息是一个动画，关于动画的信息
	Animation *Animation `json:"animation,omitempty"`
	// Audio 可选。消息是一个音频文件，有关该文件的信息
	Audio *Audio `json:"audio,omitempty"`
	// Document 可选。 Message是一个通用文件，有关该文件的信息
	Document *Document `json:"document,omitempty"`
	// LivePhoto 可选。消息是实时照片，有关实时照片的信息
	LivePhoto *LivePhoto `json:"live_photo,omitempty"`
	// PaidMedia 可选。消息包含付费媒体；有关付费媒体的信息
	PaidMedia *PaidMediaInfo `json:"paid_media,omitempty"`
	// Photo 可选。消息是一张照片，照片可用尺寸
	Photo *[]PhotoSize `json:"photo,omitempty"`
	// Sticker 可选。消息是贴纸，关于贴纸的信息
	Sticker *Sticker `json:"sticker,omitempty"`
	// Story 可选。消息是转发的故事
	Story *Story `json:"story,omitempty"`
	// Video 可选。消息是视频，有关视频的信息
	Video *Video `json:"video,omitempty"`
	// VideoNote 可选。消息是视频笔记，有关视频消息的信息
	VideoNote *VideoNote `json:"video_note,omitempty"`
	// Voice 可选。 Message是语音消息，有关文件的信息
	Voice *Voice `json:"voice,omitempty"`
	// Widget 可选。消息是 HTML 小组件，有关小组件的信息
	Widget *Widget `json:"widget,omitempty"`
	// HasMediaSpoiler 可选。确实，如果消息媒体被扰流动画覆盖
	HasMediaSpoiler *bool `json:"has_media_spoiler,omitempty"`
	// Checklist 可选。消息是一个清单
	Checklist *Checklist `json:"checklist,omitempty"`
	// Contact 可选。消息是共享联系人，有关该联系人的信息
	Contact *Contact `json:"contact,omitempty"`
	// Dice 可选。消息是一个具有随机值的骰子
	Dice *Dice `json:"dice,omitempty"`
	// Game 可选。消息是一个游戏，关于游戏的信息。更多关于游戏的信息 »
	Game *Game `json:"game,omitempty"`
	// Giveaway 可选。消息是预定的赠品，有关赠品的信息
	Giveaway *Giveaway `json:"giveaway,omitempty"`
	// GiveawayWinners 可选。公开获奖者的赠品活动已完成
	GiveawayWinners *GiveawayWinners `json:"giveaway_winners,omitempty"`
	// Invoice 可选。消息是付款的发票，有关发票的信息。有关付款的更多信息 »
	Invoice *Invoice `json:"invoice,omitempty"`
	// Location 可选。消息是共享位置，有关该位置的信息
	Location *Location `json:"location,omitempty"`
	// Poll 可选。 Message是原生民意调查，有关民意调查的信息
	Poll *Poll `json:"poll,omitempty"`
	// Venue 可选。消息是一个场地，有关场地的信息
	Venue *Venue `json:"venue,omitempty"`
}

// ReplyParameters 描述正在发送的消息的回复参数
type ReplyParameters struct {
	// MessageID 可选。将在当前聊天中回复的消息的标识符，或者在聊天 chat_id 中（如果已指定）。如果未指定 ephemeral_message_id，则为必需
	MessageID *int64 `json:"message_id,omitempty"`
	// ChatID 可选。如果要回复的消息来自不同的聊天，则聊天的唯一标识符或机器人、超级群或频道的用户名，格式为@用户名。不支持代表企业帐户发送的消息、来自频道直接消息聊天的消息和临时消息
	ChatID *ChatID `json:"chat_id,omitempty"`
	// EphemeralMessageID 可选。将在当前聊天中回复的传入临时消息的标识符。对临时消息的回复本身必须是临时消息。临时消息只能在发送后 15 秒内回复。如果未指定 message_id，则为必需
	EphemeralMessageID *int64 `json:"ephemeral_message_id,omitempty"`
	// AllowSendingWithoutReply 可选。如果即使未找到要回复的指定消息也应发送消息，则传递 True。对于另一个聊天或论坛主题中的回复以及发送的临时消息，始终为 False。对于代表企业帐户发送的消息始终为 True
	AllowSendingWithoutReply *bool `json:"allow_sending_without_reply,omitempty"`
	// Quote 可选。引用待回复邮件的部分内容；实体解析后的 0-1024 个字符。引用必须是要回复的消息的精确子字符串，包括粗体、斜体、下划线、删除线、剧透、custom_emoji 和 date_time 实体。如果原始消息中未找到引用，则消息将无法发送。忽略短暂的消息
	Quote *string `json:"quote,omitempty"`
	// QuoteParseMode 可选。解析引用中的实体的模式。有关更多详细信息，请参阅格式选项
	QuoteParseMode *string `json:"quote_parse_mode,omitempty"`
	// QuoteEntities 可选。报价中出现的特殊实体的 JSON 序列化列表。可以指定它来代替 quote_parse_mode
	QuoteEntities *[]MessageEntity `json:"quote_entities,omitempty"`
	// QuoteRichTexts 可选。要回复的富消息中被引用部分的 JSON 序列化列表。消息中的每段被引用文本都必须按出现顺序对应一个元素。段落、标题、预格式化块、页脚或数学表达式的文本，块引用或醒目引用的文本和署名，详情块的摘要，表格的标题和每个单元格，媒体块、拼贴、幻灯片或地图标题的文本和署名，各自都是独立的被引用文本
	QuoteRichTexts *[]RichText `json:"quote_rich_texts,omitempty"`
	// QuotePosition 可选。原始消息中引用的位置（以 UTF-16 代码单元表示）
	QuotePosition *int64 `json:"quote_position,omitempty"`
	// ChecklistTaskID 可选。要回复的特定清单任务的标识符
	ChecklistTaskID *int64 `json:"checklist_task_id,omitempty"`
	// PollOptionID 可选。要回复的特定轮询选项的持久标识符
	PollOptionID *string `json:"poll_option_id,omitempty"`
}

// EphemeralMessageParameters 描述要发送的临时消息的参数
type EphemeralMessageParameters struct {
	// ReceiverUserID 可选。将接收消息的用户的标识符；除非消息作为对回调查询的临时回复发送，否则必填。如果省略，则忽略方法的 chat_id 参数。如果与 callback_query_id 一起指定，则必须是按下按钮的用户的标识符。在不支持该参数的聊天中发送消息时必须省略
	ReceiverUserID *int64 `json:"receiver_user_id,omitempty"`
	// CallbackQueryID 可选。触发该消息的回调查询的标识符（如果有）。如果指定且省略 receiver_user_id，则消息将作为对回调查询的临时回复发送，并且只显示给按下按钮的用户。无法对来自频道私信聊天中消息的回调查询发送临时回复
	CallbackQueryID *string `json:"callback_query_id,omitempty"`
	// ReplaceCallbackQueryMessage 可选。如果临时消息必须显示在原始消息的位置，则传递 True。对于来自临时消息的回调查询必须为 False，此类消息必须使用常规的 editEphemeralMessage… 方法编辑
	ReplaceCallbackQueryMessage *bool `json:"replace_callback_query_message,omitempty"`
}

// MessageOriginUser 该消息最初是由一位已知用户发送的
type MessageOriginUser struct {
	// Type 消息来源的类型，始终为“用户”；对应 JSON 协议字面量依次为 `user`
	Type string `json:"type"`
	// Date 消息最初发送的日期（Unix 时间）
	Date int64 `json:"date"`
	// SenderUser 最初发送消息的用户
	SenderUser User `json:"sender_user"`
}

// MessageOriginHiddenUser 该消息最初是由未知用户发送的
type MessageOriginHiddenUser struct {
	// Type 消息来源的类型，始终为“hidden_user”
	Type string `json:"type"`
	// Date 消息最初发送的日期（Unix 时间）
	Date int64 `json:"date"`
	// SenderUserName 最初发送消息的用户的名称
	SenderUserName string `json:"sender_user_name"`
}

// MessageOriginChat 该消息最初是代表聊天发送到群聊的
type MessageOriginChat struct {
	// Type 消息来源的类型，始终为“聊天”；对应 JSON 协议字面量依次为 `chat`
	Type string `json:"type"`
	// Date 消息最初发送的日期（Unix 时间）
	Date int64 `json:"date"`
	// SenderChat 最初发送消息的聊天
	SenderChat Chat `json:"sender_chat"`
	// AuthorSignature 可选。对于最初由匿名聊天管理员发送的消息，原始消息作者签名
	AuthorSignature *string `json:"author_signature,omitempty"`
}

// MessageOriginChannel 该消息最初发送到聊天频道
type MessageOriginChannel struct {
	// Type 消息来源的类型，始终为“通道”；对应 JSON 协议字面量依次为 `channel`
	Type string `json:"type"`
	// Date 消息最初发送的日期（Unix 时间）
	Date int64 `json:"date"`
	// Chat 消息最初发送到的频道聊天
	Chat Chat `json:"chat"`
	// MessageID 聊天内的唯一消息标识符
	MessageID int64 `json:"message_id"`
	// AuthorSignature 可选。原帖作者签名
	AuthorSignature *string `json:"author_signature,omitempty"`
}

// LivePhoto 该对象代表一张实时照片
type LivePhoto struct {
	// Photo 可选。对应静态照片的可用尺寸
	Photo *[]PhotoSize `json:"photo,omitempty"`
	// FileID 视频文件的标识符，可用于下载或重复使用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 视频文件的唯一标识符，随着时间的推移和不同的机器人，该标识符应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// Width 视频宽度由发送者定义
	Width int64 `json:"width"`
	// Height 发送者定义的视频高度
	Height int64 `json:"height"`
	// Duration 发送者定义的视频持续时间（以秒为单位）
	Duration int64 `json:"duration"`
	// MimeType 可选。发送者定义的文件的 MIME 类型
	MimeType *string `json:"mime_type,omitempty"`
	// FileSize 可选。文件大小（以字节为单位）。它可以大于 2^31，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号 64 位整数或双精度浮点类型可以安全地存储该值
	FileSize *int64 `json:"file_size,omitempty"`
}

// Story 这个物体代表了一个故事
type Story struct {
	// Chat 发布故事的聊天
	Chat Chat `json:"chat"`
	// ID 聊天中故事的唯一标识符
	ID int64 `json:"id"`
}

// VideoQuality 该对象代表特定质量的视频文件
type VideoQuality struct {
	// FileID 该文件的标识符，可用于下载或重用该文件
	FileID string `json:"file_id"`
	// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
	FileUniqueID string `json:"file_unique_id"`
	// Width 视频宽度
	Width int64 `json:"width"`
	// Height 视频高度
	Height int64 `json:"height"`
	// Codec 用于对视频进行编码的编解码器，例如“h264”、“h265”或“av01”
	Codec string `json:"codec"`
	// FileSize 可选。文件大小（以字节为单位）。它可以大于 2^31，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号 64 位整数或双精度浮点类型可以安全地存储该值
	FileSize *int64 `json:"file_size,omitempty"`
}

// PaidMediaInfo 描述添加到消息中的付费媒体
type PaidMediaInfo struct {
	// StarCount 购买媒体访问权必须支付的 Telegram Star 数量
	StarCount int64 `json:"star_count"`
	// PaidMedia 有关付费媒体的信息
	PaidMedia []PaidMedia `json:"paid_media"`
}

// PaidMediaLivePhoto 付费媒体是现场照片
type PaidMediaLivePhoto struct {
	// Type 付费媒体类型，始终为“live_photo”
	Type string `json:"type"`
	// LivePhoto 照片
	LivePhoto LivePhoto `json:"live_photo"`
}

// PaidMediaPhoto 付费媒体是照片
type PaidMediaPhoto struct {
	// Type 付费媒体类型，始终为“照片”；对应 JSON 协议字面量依次为 `photo`
	Type string `json:"type"`
	// Photo 照片
	Photo []PhotoSize `json:"photo"`
}

// PaidMediaPreview 付费前无法使用付费媒体
type PaidMediaPreview struct {
	// Type 付费媒体类型，始终“预览”；对应 JSON 协议字面量依次为 `preview`
	Type string `json:"type"`
	// Width 可选。发送者定义的媒体宽度
	Width *int64 `json:"width,omitempty"`
	// Height 可选。发送者定义的媒体高度
	Height *int64 `json:"height,omitempty"`
	// Duration 可选。发送者定义的媒体持续时间（以秒为单位）
	Duration *int64 `json:"duration,omitempty"`
}

// PaidMediaVideo 付费媒体是视频
type PaidMediaVideo struct {
	// Type 付费媒体类型，始终为“视频”；对应 JSON 协议字面量依次为 `video`
	Type string `json:"type"`
	// Video 视频
	Video Video `json:"video"`
}

// Link 代表一个 HTTP 链接
type Link struct {
	// URL 链接的网址
	URL string `json:"url"`
}

// PollMedia 任何给定对象中最多可以出现一个可选字段
type PollMedia struct {
	// Animation 可选。媒体是动画，关于动画的信息
	Animation *Animation `json:"animation,omitempty"`
	// Audio 可选。 Media是音频文件，有关文件的信息；目前，无法在投票选项中收到
	Audio *Audio `json:"audio,omitempty"`
	// Document 可选。 Media是一般文件，有关文件的信息；目前，无法在投票选项中收到
	Document *Document `json:"document,omitempty"`
	// Link 可选。附加到轮询选项的 HTTP 链接
	Link *Link `json:"link,omitempty"`
	// LivePhoto 可选。媒体是实时照片，有关实时照片的信息
	LivePhoto *LivePhoto `json:"live_photo,omitempty"`
	// Location 可选。媒体是共享位置，有关位置的信息
	Location *Location `json:"location,omitempty"`
	// Photo 可选。媒体是照片，照片的可用尺寸
	Photo *[]PhotoSize `json:"photo,omitempty"`
	// Sticker 可选。 Media是一个贴纸，关于贴纸的信息；目前，仅适用于民意调查选项
	Sticker *Sticker `json:"sticker,omitempty"`
	// Venue 可选。媒体是一个场地，有关场地的信息
	Venue *Venue `json:"venue,omitempty"`
	// Video 可选。媒体是视频，有关视频的信息
	Video *Video `json:"video,omitempty"`
}

// InputPollOption 该对象包含有关要发送的轮询中的一个答案选项的信息
type InputPollOption struct {
	// Text 选项文本，1-100 个字符
	Text string `json:"text"`
	// TextParseMode 可选。解析文本中实体的模式。有关更多详细信息，请参阅格式选项。目前，仅允许自定义表情符号实体
	TextParseMode *string `json:"text_parse_mode,omitempty"`
	// TextEntities 可选。出现在轮询选项文本中的特殊实体的 JSON 序列化列表。可以指定它来代替text_parse_mode
	TextEntities *[]MessageEntity `json:"text_entities,omitempty"`
	// Media 可选。添加到投票选项的媒体
	Media *InputPollOptionMedia `json:"media,omitempty"`
}

// ChecklistTask 描述清单中的任务
type ChecklistTask struct {
	// ID 任务的唯一标识符
	ID int64 `json:"id"`
	// Text 任务文本
	Text string `json:"text"`
	// TextEntities 可选。任务文本中出现的特殊实体
	TextEntities *[]MessageEntity `json:"text_entities,omitempty"`
	// CompletedByUser 可选。完成任务的用户；如果用户未完成任务则省略
	CompletedByUser *User `json:"completed_by_user,omitempty"`
	// CompletedByChat 可选。完成任务的聊天；如果任务未通过聊天完成，则省略
	CompletedByChat *Chat `json:"completed_by_chat,omitempty"`
	// CompletionDate 可选。任务完成的时间点（Unix时间戳）； 0 如果任务未完成
	CompletionDate *int64 `json:"completion_date,omitempty"`
}

// Checklist 描述清单
type Checklist struct {
	// Title 检查表的标题
	Title string `json:"title"`
	// TitleEntities 可选。清单标题中出现的特殊实体
	TitleEntities *[]MessageEntity `json:"title_entities,omitempty"`
	// Tasks 清单中的任务列表
	Tasks []ChecklistTask `json:"tasks"`
	// OthersCanAddTasks 可选。当列表创建者以外的用户可以将任务添加到列表中
	OthersCanAddTasks *bool `json:"others_can_add_tasks,omitempty"`
	// OthersCanMarkTasksAsDone 可选。是的，如果列表创建者以外的用户可以将任务标记为已完成或未完成
	OthersCanMarkTasksAsDone *bool `json:"others_can_mark_tasks_as_done,omitempty"`
}

// InputChecklistTask 描述要添加到清单中的任务
type InputChecklistTask struct {
	// ID 任务的唯一标识符；在清单中当前存在的所有任务标识符中必须是正数且唯一的
	ID int64 `json:"id"`
	// Text 任务文本；实体解析后1-100个字符
	Text string `json:"text"`
	// ParseMode 可选。解析文本中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string `json:"parse_mode,omitempty"`
	// TextEntities 可选。文本中出现的特殊实体列表，可以指定它来代替parse_mode。目前，仅允许粗体、斜体、下划线、删除线、剧透、custom_emoji 和 date_time 实体
	TextEntities *[]MessageEntity `json:"text_entities,omitempty"`
}

// InputChecklist 描述要创建的清单
type InputChecklist struct {
	// Title 检查表的标题；实体解析后1-255个字符
	Title string `json:"title"`
	// ParseMode 可选。解析标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string `json:"parse_mode,omitempty"`
	// TitleEntities 可选。标题中出现的特殊实体列表，可以指定它来代替 parse_mode。目前，仅允许粗体、斜体、下划线、删除线、剧透、custom_emoji 和 date_time 实体
	TitleEntities *[]MessageEntity `json:"title_entities,omitempty"`
	// Tasks 清单中 1-30 项任务的列表
	Tasks []InputChecklistTask `json:"tasks"`
	// OthersCanAddTasks 可选。如果其他用户可以将任务添加到清单中，则传递 True
	OthersCanAddTasks *bool `json:"others_can_add_tasks,omitempty"`
	// OthersCanMarkTasksAsDone 可选。如果其他用户可以在清单中将任务标记为已完成或未完成，则传递 True
	OthersCanMarkTasksAsDone *bool `json:"others_can_mark_tasks_as_done,omitempty"`
}

// ManagedBotCreated 此对象包含有关创建为由当前机器人管理的机器人的信息
type ManagedBotCreated struct {
	// Bot 有关机器人的信息。可以使用 getManagedBotToken 方法获取机器人的令牌
	Bot User `json:"bot"`
}

// ManagedBotUpdated 此对象包含有关当前机器人管理的机器人的创建、令牌更新或所有者更新的信息
type ManagedBotUpdated struct {
	// User 创建机器人的用户
	User User `json:"user"`
	// Bot 有关机器人的信息。可以使用 getManagedBotToken 方法获取机器人的令牌
	Bot User `json:"bot"`
}

// BotSubscriptionUpdated 该对象包含有关当前机器人的用户付款订阅更改的信息
type BotSubscriptionUpdated struct {
	// User 向机器人订阅付款的用户
	User User `json:"user"`
	// InvoicePayload 机器人指定的发票有效负载
	InvoicePayload string `json:"invoice_payload"`
	// State 订阅的新状态。目前，如果用户取消订阅，则可以是“已取消”；如果用户重新启用之前取消的订阅，则可以是“活动”；如果订阅付款失败，则可以是“失败”；对应 JSON 协议字面量依次为 `canceled`、`active`、`failed`
	State string `json:"state"`
}

// PollOptionAdded 描述有关添加到轮询的选项的服务消息
type PollOptionAdded struct {
	// PollMessage 可选。包含添加了选项的轮询的消息（如果已知）。请注意，该字段中的 Message 对象不会包含reply_to_message 字段，即使它本身是回复
	PollMessage *MaybeInaccessibleMessage `json:"poll_message,omitempty"`
	// OptionPersistentID 添加选项的唯一标识符
	OptionPersistentID string `json:"option_persistent_id"`
	// OptionText 选项文本
	OptionText string `json:"option_text"`
	// OptionTextEntities 可选。 option_text 中出现的特殊实体
	OptionTextEntities *[]MessageEntity `json:"option_text_entities,omitempty"`
}

// PollOptionDeleted 描述有关从轮询中删除的选项的服务消息
type PollOptionDeleted struct {
	// PollMessage 可选。包含已删除选项的轮询的消息（如果已知）。请注意，该字段中的 Message 对象不会包含reply_to_message 字段，即使它本身是回复
	PollMessage *MaybeInaccessibleMessage `json:"poll_message,omitempty"`
	// OptionPersistentID 已删除选项的唯一标识符
	OptionPersistentID string `json:"option_persistent_id"`
	// OptionText 选项文本
	OptionText string `json:"option_text"`
	// OptionTextEntities 可选。 option_text 中出现的特殊实体
	OptionTextEntities *[]MessageEntity `json:"option_text_entities,omitempty"`
}

// ChatBoostAdded 该对象表示有关用户促进聊天的服务消息
type ChatBoostAdded struct {
	// BoostCount 用户添加的提升数量
	BoostCount int64 `json:"boost_count"`
}

// BackgroundFillSolid 使用选定的颜色填充背景
type BackgroundFillSolid struct {
	// Type 背景填充的类型，始终为“实心”；对应 JSON 协议字面量依次为 `solid`
	Type string `json:"type"`
	// Color 背景颜色填充RGB24格式
	Color int64 `json:"color"`
}

// BackgroundFillGradient 背景是渐变填充
type BackgroundFillGradient struct {
	// Type 背景填充的类型，始终为“渐变”；对应 JSON 协议字面量依次为 `gradient`
	Type string `json:"type"`
	// TopColor RGB24 格式的渐变顶部颜色
	TopColor int64 `json:"top_color"`
	// BottomColor RGB24 格式的渐变底部颜色
	BottomColor int64 `json:"bottom_color"`
	// RotationAngle 背景填充的顺时针旋转角度以度为单位； 0-359
	RotationAngle int64 `json:"rotation_angle"`
}

// BackgroundFillFreeformGradient 背景是自由渐变，在聊天中的每条消息后都会旋转
type BackgroundFillFreeformGradient struct {
	// Type 背景填充的类型，始终为“freeform_gradient”
	Type string `json:"type"`
	// Colors 用于生成 RGB24 格式的自由渐变的 3 或 4 种基色的列表
	Colors []int64 `json:"colors"`
}

// BackgroundTypeFill 背景会根据所选颜色自动填充
type BackgroundTypeFill struct {
	// Type 背景类型，始终“填充”；对应 JSON 协议字面量依次为 `fill`
	Type string `json:"type"`
	// Fill 背景填充
	Fill BackgroundFill `json:"fill"`
	// DarkThemeDimming 深色主题中的背景变暗，以百分比表示； 0-100
	DarkThemeDimming int64 `json:"dark_theme_dimming"`
}

// BackgroundTypeWallpaper 背景是JPEG格式的壁纸
type BackgroundTypeWallpaper struct {
	// Type 背景类型，始终为“壁纸”；对应 JSON 协议字面量依次为 `wallpaper`
	Type string `json:"type"`
	// Document 带有壁纸的文档
	Document Document `json:"document"`
	// DarkThemeDimming 深色主题中的背景变暗，以百分比表示； 0-100
	DarkThemeDimming int64 `json:"dark_theme_dimming"`
	// IsBlurred 可选。确实如此，如果壁纸缩小到适合 450x450 的正方形，然后以半径 12 进行框模糊
	IsBlurred *bool `json:"is_blurred,omitempty"`
	// IsMoving 可选。确实，如果设备倾斜时背景轻微移动
	IsMoving *bool `json:"is_moving,omitempty"`
}

// BackgroundTypePattern 背景是 .PNG 或 .TGV（MIME 类型为“application/x-tgwallpattern”的 SVG 压缩子集）模式，与用户选择的背景填充相结合
type BackgroundTypePattern struct {
	// Type 背景类型，始终为“图案”；对应 JSON 协议字面量依次为 `pattern`
	Type string `json:"type"`
	// Document 带有图案的文档
	Document Document `json:"document"`
	// Fill 与图案结合的背景填充
	Fill BackgroundFill `json:"fill"`
	// Intensity 当图案显示在填充背景上方时的强度； 0-100
	Intensity int64 `json:"intensity"`
	// IsInverted 可选。确实如此，如果背景填充必须仅应用于图案本身。在这种情况下，所有其他像素都是黑色的。仅适用于深色主题
	IsInverted *bool `json:"is_inverted,omitempty"`
	// IsMoving 可选。确实，如果设备倾斜时背景轻微移动
	IsMoving *bool `json:"is_moving,omitempty"`
}

// BackgroundTypeChatTheme 背景直接取自内置聊天主题
type BackgroundTypeChatTheme struct {
	// Type 背景类型，始终为“chat_theme”
	Type string `json:"type"`
	// ThemeName 聊天主题的名称，通常是表情符号
	ThemeName string `json:"theme_name"`
}

// ChatBackground 该对象代表聊天背景
type ChatBackground struct {
	// Type 背景类型
	Type BackgroundType `json:"type"`
}

// ChecklistTasksDone 描述有关标记为已完成或未完成的清单任务的服务消息
type ChecklistTasksDone struct {
	// ChecklistMessage 可选。包含任务标记为已完成或未完成的清单的消息。请注意，该字段中的 Message 对象不会包含reply_to_message 字段，即使它本身是回复
	ChecklistMessage *Message `json:"checklist_message,omitempty"`
	// MarkedAsDoneTaskIds 可选。标记为已完成的任务的标识符
	MarkedAsDoneTaskIds *[]int64 `json:"marked_as_done_task_ids,omitempty"`
	// MarkedAsNotDoneTaskIds 可选。标记为未完成的任务的标识符
	MarkedAsNotDoneTaskIds *[]int64 `json:"marked_as_not_done_task_ids,omitempty"`
}

// ChecklistTasksAdded 描述有关添加到清单中的任务的服务消息
type ChecklistTasksAdded struct {
	// ChecklistMessage 可选。包含已添加任务的清单的消息。请注意，该字段中的 Message 对象不会包含reply_to_message 字段，即使它本身是回复
	ChecklistMessage *Message `json:"checklist_message,omitempty"`
	// Tasks 添加到清单的任务列表
	Tasks []ChecklistTask `json:"tasks"`
}

// CommunityChatAdded 描述有关将聊天添加到社区的服务消息
type CommunityChatAdded struct {
	// Community 聊天所属的新社区
	Community Community `json:"community"`
}

// CommunityChatJoined 描述社区中的用户加入聊天的服务消息
type CommunityChatJoined struct {
	// Community 用户加入聊天时所来自的社区
	Community Community `json:"community"`
}

// ForumTopicCreated 该对象表示有关在聊天中创建的新论坛主题的服务消息
type ForumTopicCreated struct {
	// Name 主题名称
	Name string `json:"name"`
	// IconColor RGB 格式的主题图标颜色
	IconColor int64 `json:"icon_color"`
	// IconCustomEmojiID 可选。显示为主题图标的自定义表情符号的唯一标识符
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
	// IsNameImplicit 可选。是的，如果主题的名称未由其创建者明确指定，并且可能需要由机器人更改
	IsNameImplicit *bool `json:"is_name_implicit,omitempty"`
}

// ForumTopicEdited 该对象表示有关已编辑的论坛主题的服务消息
type ForumTopicEdited struct {
	// Name 可选。主题的新名称（如果已编辑）
	Name *string `json:"name,omitempty"`
	// IconCustomEmojiID 可选。显示为主题图标的自定义表情符号的新标识符（如果已编辑）；如果图标被删除，则为空字符串
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
}

// SharedUser 此对象包含有关使用 KeyboardButtonRequestUsers 按钮与机器人共享的用户的信息
type SharedUser struct {
	// UserID 共享用户的标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此 64 位整数或双精度浮点类型可以安全地存储这些标识符。机器人可能无权访问用户，并且可能无法使用此标识符，除非机器人已经通过某种其他方式知道用户
	UserID int64 `json:"user_id"`
	// FirstName 可选。用户的名字（如果机器人请求该名称）
	FirstName *string `json:"first_name,omitempty"`
	// LastName 可选。用户的姓氏（如果机器人请求该名称）
	LastName *string `json:"last_name,omitempty"`
	// Username 可选。用户的用户名（如果机器人请求该用户名）
	Username *string `json:"username,omitempty"`
	// Photo 可选。聊天照片的可用尺寸（如果机器人请求照片）
	Photo *[]PhotoSize `json:"photo,omitempty"`
}

// UsersShared 此对象包含有关使用 KeyboardButtonRequestUsers 按钮与机器人共享标识符的用户的信息
type UsersShared struct {
	// RequestID 请求的标识符
	RequestID int64 `json:"request_id"`
	// Users 与机器人共享的用户信息
	Users []SharedUser `json:"users"`
}

// ChatShared 此对象包含有关使用 KeyboardButtonRequestChat 按钮与机器人共享的聊天的信息
type ChatShared struct {
	// RequestID 请求的标识符
	RequestID int64 `json:"request_id"`
	// ChatID 共享聊天的标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此 64 位整数或双精度浮点类型可以安全地存储该标识符。机器人可能无权访问聊天，并且可能无法使用此标识符，除非机器人已经通过某种其他方式知道该聊天
	ChatID int64 `json:"chat_id"`
	// Title 可选。聊天的标题（如果机器人请求标题）
	Title *string `json:"title,omitempty"`
	// Username 可选。聊天的用户名（如果机器人请求该用户名且可用）
	Username *string `json:"username,omitempty"`
	// Photo 可选。聊天照片的可用尺寸（如果机器人请求照片）
	Photo *[]PhotoSize `json:"photo,omitempty"`
}

// WriteAccessAllowed 该对象表示有关用户允许机器人在将其添加到附件菜单、从链接启动 Web 应用程序或接受由 requestWriteAccess 方法发送的 Web 应用程序的显式请求后写入消息的服务消息
type WriteAccessAllowed struct {
	// FromRequest 可选。 True，如果在用户接受由 requestWriteAccess 方法发送的 Web 应用程序的显式请求后授予访问权限
	FromRequest *bool `json:"from_request,omitempty"`
	// WebAppName 可选。 Web 应用程序的名称（如果从链接启动 Web 应用程序时授予访问权限）
	WebAppName *string `json:"web_app_name,omitempty"`
	// FromAttachmentMenu 可选。当在将机器人添加到附件或侧面菜单时授予访问权限
	FromAttachmentMenu *bool `json:"from_attachment_menu,omitempty"`
	// Inviter 可选。机器人所有者，如果访问权限是在所有者邀请用户进入与机器人的私人聊天时授予的。机器人所有者可以通过链接 https://t.me/botinvite/<bot_username> 一次邀请最多 10 个用户
	Inviter *User `json:"inviter,omitempty"`
}

// PaidMessagePriceChanged 描述有关聊天中付费消息价格变化的服务消息
type PaidMessagePriceChanged struct {
	// PaidMessageStarCount 超级群聊天的非管理员用户必须为每条发送的消息支付的新 Telegram Stars 数量
	PaidMessageStarCount int64 `json:"paid_message_star_count"`
}

// PaidMessagesWaived 描述消息发送者使用了对方用户的链接，该链接允许向该用户发送消息而无需支付 Telegram Stars 的服务消息。目前不包含任何信息
type PaidMessagesWaived struct {
}

// TonWalletTransfer 描述通过 TON 钱包进行转账的服务消息
type TonWalletTransfer struct {
	// TransactionID 交易的唯一标识符；如果转账尚未发送则可能为空
	TransactionID string `json:"transaction_id"`
	// PeerAddress 转账对方在 TON 区块链中的地址
	PeerAddress string `json:"peer_address"`
	// Amount 转账的加密货币数量，以该加密货币的最小单位表示的十进制数；转出时为负数
	Amount string `json:"amount"`
	// Comment 可选。转账附带的备注；如果备注已加密则省略
	Comment *string `json:"comment,omitempty"`
}

// DirectMessagePriceChanged 描述有关发送到频道聊天的直接消息的价格变化的服务消息
type DirectMessagePriceChanged struct {
	// AreDirectMessagesEnabled 如果频道聊天启用了直接消息，则为 True；否则为假
	AreDirectMessagesEnabled bool `json:"are_direct_messages_enabled"`
	// DirectMessageStarCount 可选。用户必须为发送到频道的每条直接消息支付的新 Telegram Star 数量。不适用于已被管理员豁免的用户。默认为 0
	DirectMessageStarCount *int64 `json:"direct_message_star_count,omitempty"`
}

// SuggestedPostApproved 描述有关批准建议帖子的服务消息
type SuggestedPostApproved struct {
	// SuggestedPostMessage 可选。包含建议帖子的消息。请注意，该字段中的 Message 对象不会包含reply_to_message 字段，即使它本身是回复
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	// Price 可选。为该职位支付的金额
	Price *SuggestedPostPrice `json:"price,omitempty"`
	// SendDate 帖子发布日期
	SendDate int64 `json:"send_date"`
}

// SuggestedPostApprovalFailed 描述有关建议帖子批准失败的服务消息。目前仅因审批时用户资金不足造成
type SuggestedPostApprovalFailed struct {
	// SuggestedPostMessage 可选。包含批准失败的建议帖子的消息。请注意，该字段中的 Message 对象不会包含reply_to_message 字段，即使它本身是回复
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	// Price 帖子的预期价格
	Price SuggestedPostPrice `json:"price"`
}

// SuggestedPostDeclined 描述有关拒绝建议帖子的服务消息
type SuggestedPostDeclined struct {
	// SuggestedPostMessage 可选。包含建议帖子的消息。请注意，该字段中的 Message 对象不会包含reply_to_message 字段，即使它本身是回复
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	// Comment 可选。该帖子被拒绝的评论
	Comment *string `json:"comment,omitempty"`
}

// SuggestedPostPaid 描述有关建议帖子成功付款的服务消息
type SuggestedPostPaid struct {
	// SuggestedPostMessage 可选。包含建议帖子的消息。请注意，该字段中的 Message 对象不会包含reply_to_message 字段，即使它本身是回复
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	// Currency 付款所用的货币。目前，“XTR”（代表 Telegram Stars）或“TON”（代表 TON 克）之一
	Currency string `json:"currency"`
	// Amount 可选。通道收到的货币量（以纳克为单位）；仅适用于 TON 克付款
	Amount *int64 `json:"amount,omitempty"`
	// StarAmount 可选。该频道收到的 Telegram Stars 数量；仅适用于 Telegram Stars 付款
	StarAmount *StarAmount `json:"star_amount,omitempty"`
}

// SuggestedPostRefunded 描述有关建议帖子的付款退款的服务消息
type SuggestedPostRefunded struct {
	// SuggestedPostMessage 可选。包含建议帖子的消息。请注意，该字段中的 Message 对象不会包含reply_to_message 字段，即使它本身是回复
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	// Reason 退款原因。目前，如果帖子在发布后 24 小时内被删除或在未发布的情况下从预定消息中删除，则为“post_deleted”之一，如果付款人退款，则为“ payment_refunded”之一
	Reason string `json:"reason"`
}

// GiveawayCreated 该对象表示有关创建计划赠品的服务消息
type GiveawayCreated struct {
	// PrizeStarCount 可选。赠品获胜者之间分配的 Telegram Star 数量；仅限 Telegram Star 赠品
	PrizeStarCount *int64 `json:"prize_star_count,omitempty"`
}

// Giveaway 该对象表示有关预定赠品的消息
type Giveaway struct {
	// Chats 用户必须加入才能参与赠品的聊天列表
	Chats []Chat `json:"chats"`
	// WinnersSelectionDate 选择赠品获奖者的时间点（Unix 时间戳）
	WinnersSelectionDate int64 `json:"winners_selection_date"`
	// WinnerCount 应被选为赠品获胜者的用户数量
	WinnerCount int64 `json:"winner_count"`
	// OnlyNewMembers 可选。是的，如果只有在赠品开始后加入聊天的用户才有资格获胜
	OnlyNewMembers *bool `json:"only_new_members,omitempty"`
	// HasPublicWinners 可选。是的，如果所有人都可以看到赠品获奖者名单
	HasPublicWinners *bool `json:"has_public_winners,omitempty"`
	// PrizeDescription 可选。额外赠品奖品说明
	PrizeDescription *string `json:"prize_description,omitempty"`
	// CountryCodes 可选。两个字母的 ISO 3166-1 alpha-2 国家/地区代码列表，指示符合赠品资格的用户必须来自的国家/地区。如果为空，则所有用户都可以参与赠品。拥有在 Fragment 上购买的电话号码的用户可以随时参与赠品活动
	CountryCodes *[]string `json:"country_codes,omitempty"`
	// PrizeStarCount 可选。赠品获胜者之间分配的 Telegram Star 数量；仅限 Telegram Star 赠品
	PrizeStarCount *int64 `json:"prize_star_count,omitempty"`
	// PremiumSubscriptionMonthCount 可选。通过赠品赢得的 Telegram Premium 订阅的有效月数；仅限 Telegram Premium 赠品
	PremiumSubscriptionMonthCount *int64 `json:"premium_subscription_month_count,omitempty"`
}

// GiveawayWinners 该对象表示有关与公共获奖者完成赠品的消息
type GiveawayWinners struct {
	// Chat 创建赠品的聊天
	Chat Chat `json:"chat"`
	// GiveawayMessageID 聊天中包含赠品的消息的标识符
	GiveawayMessageID int64 `json:"giveaway_message_id"`
	// WinnersSelectionDate 选择赠品获奖者的时间点（Unix 时间戳）
	WinnersSelectionDate int64 `json:"winners_selection_date"`
	// WinnerCount 赠品中奖者总数
	WinnerCount int64 `json:"winner_count"`
	// Winners 最多 100 名赠品获奖者名单
	Winners []User `json:"winners"`
	// AdditionalChatCount 可选。用户必须加入才有资格获得赠品的其他聊天的数量
	AdditionalChatCount *int64 `json:"additional_chat_count,omitempty"`
	// PrizeStarCount 可选。赠品获胜者之间分配的 Telegram Star 数量；仅限 Telegram Star 赠品
	PrizeStarCount *int64 `json:"prize_star_count,omitempty"`
	// PremiumSubscriptionMonthCount 可选。通过赠品赢得的 Telegram Premium 订阅的有效月数；仅限 Telegram Premium 赠品
	PremiumSubscriptionMonthCount *int64 `json:"premium_subscription_month_count,omitempty"`
	// UnclaimedPrizeCount 可选。未发放奖品数量
	UnclaimedPrizeCount *int64 `json:"unclaimed_prize_count,omitempty"`
	// OnlyNewMembers 可选。确实如此，如果只有在赠品开始后加入聊天的用户才有资格获胜
	OnlyNewMembers *bool `json:"only_new_members,omitempty"`
	// WasRefunded 可选。是的，如果赠品因为付款被退还而被取消
	WasRefunded *bool `json:"was_refunded,omitempty"`
	// PrizeDescription 可选。额外赠品奖品说明
	PrizeDescription *string `json:"prize_description,omitempty"`
}

// GiveawayCompleted 该对象表示有关在没有公开获奖者的情况下完成赠品的服务消息
type GiveawayCompleted struct {
	// WinnerCount 赠品中奖者人数
	WinnerCount int64 `json:"winner_count"`
	// UnclaimedPrizeCount 可选。未发放奖品数量
	UnclaimedPrizeCount *int64 `json:"unclaimed_prize_count,omitempty"`
	// GiveawayMessage 可选。已完成赠品的消息（如果未删除）
	GiveawayMessage *Message `json:"giveaway_message,omitempty"`
	// IsStarGiveaway 可选。确实，如果赠品是 Telegram Star 赠品。除此之外，目前的赠品是 Telegram Premium 赠品
	IsStarGiveaway *bool `json:"is_star_giveaway,omitempty"`
}

// LinkPreviewOptions 描述用于链接预览生成的选项
type LinkPreviewOptions struct {
	// IsDisabled 可选。当链接预览被禁用
	IsDisabled *bool `json:"is_disabled,omitempty"`
	// URL 可选。用于链接预览的 URL。如果为空，则将使用消息文本中找到的第一个 URL
	URL *string `json:"url,omitempty"`
	// PreferSmallMedia 可选。确实，如果链接预览中的媒体应该缩小；如果未明确指定 URL 或预览不支持媒体尺寸更改，则忽略
	PreferSmallMedia *bool `json:"prefer_small_media,omitempty"`
	// PreferLargeMedia 可选。确实，如果链接预览中的媒体应该被放大；如果未明确指定 URL 或预览不支持媒体尺寸更改，则忽略
	PreferLargeMedia *bool `json:"prefer_large_media,omitempty"`
	// ShowAboveText 可选。如果链接预览必须显示在消息文本上方，则为 True；否则，链接预览将显示在消息文本下方
	ShowAboveText *bool `json:"show_above_text,omitempty"`
}

// SuggestedPostPrice 描述建议帖子的价格
type SuggestedPostPrice struct {
	// Currency 支付邮资的货币。目前，必须是“XTR”（对于 Telegram Stars）或“TON”（对于 TON 克）之一
	Currency string `json:"currency"`
	// Amount 为帖子支付的货币金额，以货币的最小单位表示，即 Telegram Stars 或纳克。目前，Telegram Stars 的价格必须在 5 到 100000 之间，纳克的价格必须在 10000000 到 10000000000000 之间
	Amount int64 `json:"amount"`
}

// SuggestedPostInfo 包含有关建议帖子的信息
type SuggestedPostInfo struct {
	// State 建议帖子的状态。目前，它可以是“待定”、“已批准”、“已拒绝”之一；对应 JSON 协议字面量依次为 `pending`、`approved`、`declined`
	State string `json:"state"`
	// Price 可选。帖子的建议价格。如果省略该字段，则该帖子未付款
	Price *SuggestedPostPrice `json:"price,omitempty"`
	// SendDate 可选。建议的帖子发送日期。如果省略该字段，则该帖子可以在 30 天内随时发布，由批准该帖子的用户或管理员自行决定
	SendDate *int64 `json:"send_date,omitempty"`
}

// SuggestedPostParameters 包含机器人建议的帖子的参数
type SuggestedPostParameters struct {
	// Price 可选。该职位的建议价格。如果省略该字段，则该帖子未付款
	Price *SuggestedPostPrice `json:"price,omitempty"`
	// SendDate 可选。建议的帖子发送日期。如果指定，则日期必须介于未来 300 秒和 2678400 秒（30 天）之间。如果省略该字段，则该帖子可以在 30 天内随时发布，由批准该帖子的用户自行决定
	SendDate *int64 `json:"send_date,omitempty"`
}

// DirectMessagesTopic 描述直接消息聊天的主题
type DirectMessagesTopic struct {
	// TopicID 主题的唯一标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此 64 位整数或双精度浮点类型可以安全地存储该标识符
	TopicID int64 `json:"topic_id"`
	// User 可选。有关创建主题的用户的信息。目前，它始终存在
	User *User `json:"user,omitempty"`
}

// UserProfileAudios 该对象表示用户个人资料上显示的音频
type UserProfileAudios struct {
	// TotalCount 目标用户的个人资料音频总数
	TotalCount int64 `json:"total_count"`
	// Audios 请求的个人资料音频
	Audios []Audio `json:"audios"`
}

// KeyboardButtonRequestUsers 该对象定义用于请求合适用户的标准。当按下相应的按钮时，有关所选用户的信息将与机器人共享。有关请求用户的更多信息 »
type KeyboardButtonRequestUsers struct {
	// RequestID 将在 UsersShared 对象中接收回的请求的签名 32 位标识符。在消息中必须是唯一的
	RequestID int64 `json:"request_id"`
	// UserIsBot 可选。传递 True 来请求机器人，传递 False 来请求普通用户。如果未指定，则不应用任何附加限制
	UserIsBot *bool `json:"user_is_bot,omitempty"`
	// UserIsPremium 可选。传递 True 来请求高级用户，传递 False 来请求非高级用户。如果未指定，则不应用任何附加限制
	UserIsPremium *bool `json:"user_is_premium,omitempty"`
	// MaxQuantity 可选。可选择的最大用户数； 1-10。默认为 1
	MaxQuantity *int64 `json:"max_quantity,omitempty"`
	// RequestName 可选。传递 True 以请求用户的名字和姓氏
	RequestName *bool `json:"request_name,omitempty"`
	// RequestUsername 可选。传递 True 来请求用户的用户名
	RequestUsername *bool `json:"request_username,omitempty"`
	// RequestPhoto 可选。通过 True 来请求用户的照片
	RequestPhoto *bool `json:"request_photo,omitempty"`
}

// KeyboardButtonRequestChat 该对象定义用于请求合适聊天的标准。当按下相应的按钮时，有关所选聊天的信息将与机器人共享。如果合适，机器人将被授予聊天中请求的权限。有关请求聊天的更多信息 »
type KeyboardButtonRequestChat struct {
	// RequestID 请求的签名 32 位标识符，将在 ChatShared 对象中接收回来。在消息中必须是唯一的
	RequestID int64 `json:"request_id"`
	// ChatIsChannel 传递 True 请求频道聊天，传递 False 请求群组或超级群聊天
	ChatIsChannel bool `json:"chat_is_channel"`
	// ChatIsForum 可选。传递 True 请求论坛超级群，传递 False 请求非论坛聊天。如果未指定，则不应用任何附加限制
	ChatIsForum *bool `json:"chat_is_forum,omitempty"`
	// ChatHasUsername 可选。传递 True 来请求带有用户名的超级群或频道，传递 False 来请求没有用户名的聊天。如果未指定，则不应用任何附加限制
	ChatHasUsername *bool `json:"chat_has_username,omitempty"`
	// ChatIsCreated 可选。传递 True 以请求用户拥有的聊天。否则，不适用任何附加限制
	ChatIsCreated *bool `json:"chat_is_created,omitempty"`
	// UserAdministratorRights 可选。一个 JSON 序列化对象，列出聊天中用户所需的管理员权限。该权限必须是 bot_administrator_rights 的超集。如果未指定，则不应用任何附加限制
	UserAdministratorRights *ChatAdministratorRights `json:"user_administrator_rights,omitempty"`
	// BotAdministratorRights 可选。一个 JSON 序列化对象，列出聊天中机器人所需的管理员权限。该权限必须是 user_administrator_rights 的子集。如果未指定，则不应用任何附加限制
	BotAdministratorRights *ChatAdministratorRights `json:"bot_administrator_rights,omitempty"`
	// BotIsMember 可选。传递 True 以请求以成员身份与机器人聊天。否则，不适用任何附加限制
	BotIsMember *bool `json:"bot_is_member,omitempty"`
	// RequestTitle 可选。传递 True 来请求聊天标题
	RequestTitle *bool `json:"request_title,omitempty"`
	// RequestUsername 可选。传递 True 来请求聊天的用户名
	RequestUsername *bool `json:"request_username,omitempty"`
	// RequestPhoto 可选。通过 True 请求聊天照片
	RequestPhoto *bool `json:"request_photo,omitempty"`
}

// KeyboardButtonRequestManagedBot 该对象定义用于创建托管机器人的参数。有关已创建机器人的信息将使用更新的 Managed_bot 和带有 Managed_bot_created 字段的消息与机器人共享
type KeyboardButtonRequestManagedBot struct {
	// RequestID 请求的签名 32 位标识符。在消息中必须是唯一的
	RequestID int64 `json:"request_id"`
	// SuggestedName 可选。机器人的建议名称
	SuggestedName *string `json:"suggested_name,omitempty"`
	// SuggestedUsername 可选。机器人的建议用户名
	SuggestedUsername *string `json:"suggested_username,omitempty"`
}

// LoginUrl 该对象表示用于自动授权用户的内联键盘按钮的参数。当用户来自 Telegram 时，可作为 Telegram 登录小部件的绝佳替代品。用户需要做的就是点击/单击按钮并确认他们想要登录：
type LoginUrl struct {
	// URL 按下按钮时，将打开一个 HTTPS URL，并将用户授权数据添加到查询字符串中。如果用户拒绝提供授权数据，则将打开没有用户信息的原始URL。添加的数据与接收授权数据中描述的相同。注意：您必须始终检查接收到的数据的哈希值，以验证数据的身份验证和完整性，如检查授权中所述
	URL string `json:"url"`
	// ForwardText 可选。转发消息中按钮的新文本
	ForwardText *string `json:"forward_text,omitempty"`
	// BotUsername 可选。机器人的用户名，用于用户授权。有关更多详细信息，请参阅设置机器人。如果未指定，则将假定当前机器人的用户名。 url 的域必须与机器人链接的域相同。有关更多详细信息，请参阅将您的域链接到机器人
	BotUsername *string `json:"bot_username,omitempty"`
	// RequestWriteAccess 可选。传递 True 以请求您的机器人向用户发送消息的权限
	RequestWriteAccess *bool `json:"request_write_access,omitempty"`
}

// SwitchInlineQueryChosenChat 该对象表示一个内联按钮，可将当前用户切换到所选聊天中的内联模式，并带有可选的默认内联查询
type SwitchInlineQueryChosenChat struct {
	// Query 可选。要插入到输入字段中的默认内联查询。如果留空，则仅插入机器人的用户名
	Query *string `json:"query,omitempty"`
	// AllowUserChats 可选。确实，如果可以选择与用户进行私人聊天
	AllowUserChats *bool `json:"allow_user_chats,omitempty"`
	// AllowBotChats 可选。确实，如果可以选择与机器人进行私人聊天
	AllowBotChats *bool `json:"allow_bot_chats,omitempty"`
	// AllowGroupChats 可选。确实，如果可以选择群聊和超级群聊
	AllowGroupChats *bool `json:"allow_group_chats,omitempty"`
	// AllowChannelChats 可选。是的，如果可以选择频道聊天
	AllowChannelChats *bool `json:"allow_channel_chats,omitempty"`
}

// CopyTextButton 该对象表示一个内联键盘按钮，它将指定的文本复制到剪贴板
type CopyTextButton struct {
	// Text 要复制到剪贴板的文本； 1-256 个字符
	Text string `json:"text"`
}

// DisabledButton 该对象表示一个被禁用、不执行任何操作的按钮。目前不包含任何信息
type DisabledButton struct {
}

// Community 代表一个社区（一组聊天）
type Community struct {
	// ID 该社区的唯一标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此有符号 64 位整数或双精度浮点类型可以安全地存储此标识符
	ID int64 `json:"id"`
	// Name 社区名称
	Name string `json:"name"`
}

// TonNft 该对象表示 TON 区块链中的一个 NFT
type TonNft struct {
	// Address NFT 的地址
	Address string `json:"address"`
	// CollectionAddress 可选。NFT 所属合集的地址；未知时省略
	CollectionAddress *string `json:"collection_address,omitempty"`
	// Index NFT 在合集所有 NFT 中的索引，十进制数字
	Index string `json:"index"`
	// Name NFT 的名称
	Name string `json:"name"`
	// Description NFT 的描述
	Description string `json:"description"`
	// Attributes 可选。NFT 的属性
	Attributes *[]TonNftAttribute `json:"attributes,omitempty"`
	// Gift 可选。与该 NFT 对应的独特礼物
	Gift *UniqueGift `json:"gift,omitempty"`
}

// TonNftAttribute 该对象表示 TON 区块链中 NFT 的一个属性
type TonNftAttribute struct {
	// TraitType 属性的特征类型
	TraitType string `json:"trait_type"`
	// Value 属性的值
	Value string `json:"value"`
}

// TonWalletCardSticker 该对象描述 TON 钱包卡片上的一个贴纸
type TonWalletCardSticker struct {
	// Position 贴纸在卡片上的位置
	Position AreaPosition `json:"position"`
	// Nft 作为贴纸显示的 NFT
	Nft TonNft `json:"nft"`
}

// TonWalletCard 该对象描述一张 TON 钱包卡片，它显示在用户的个人资料页面上，所有人可见
type TonWalletCard struct {
	// Address 钱包地址
	Address string `json:"address"`
	// Amount 钱包余额，以该加密货币的最小单位表示的十进制数
	Amount string `json:"amount"`
	// Stickers 放置在卡片上的贴纸
	Stickers []TonWalletCardSticker `json:"stickers"`
	// BackgroundNftAddress 可选。其中一个贴纸的 NFT 地址，卡片背景必须使用其颜色；如果必须使用默认背景则省略
	BackgroundNftAddress *string `json:"background_nft_address,omitempty"`
}

// EmojiTypeEmoji 普通表情符号
type EmojiTypeEmoji struct {
	// Type 表情符号类型，始终为“emoji”
	Type string `json:"type"`
	// Emoji 表情符号
	Emoji string `json:"emoji"`
}

// EmojiTypeCustomEmoji 自定义表情符号
type EmojiTypeCustomEmoji struct {
	// Type 表情符号类型，始终为“custom_emoji”
	Type string `json:"type"`
	// CustomEmojiID 自定义表情符号的标识符。使用 getCustomEmojiStickers 获取有关贴纸的完整信息
	CustomEmojiID string `json:"custom_emoji_id"`
}

// ChatShareThemeEmoji 背景上放置表情符号的主题
type ChatShareThemeEmoji struct {
	// Type 主题类型，始终为“emoji”
	Type string `json:"type"`
	// Emojis 表情符号；0-6 个普通或自定义表情符号
	Emojis []EmojiType `json:"emojis"`
	// BackgroundBackdropID 可选。用作背景的背景图案标识符；如果使用默认背景则省略。使用 getChatShareThemeBackdrops 获取背景图案的详细信息
	BackgroundBackdropID *int64 `json:"background_backdrop_id,omitempty"`
}

// ChatShareThemeUniqueGift 基于用户或聊天拥有的独特礼物的主题
type ChatShareThemeUniqueGift struct {
	// Type 主题类型，始终为“unique_gift”
	Type string `json:"type"`
	// Gift 礼物
	Gift UniqueGift `json:"gift"`
}

// ChatShareThemeBackdrops 该对象包含背景图案列表，可用作分享用户或聊天链接界面主题的背景
type ChatShareThemeBackdrops struct {
	// Backdrops 背景图案列表
	Backdrops []ChatShareThemeBackdrop `json:"backdrops"`
}

// ChatShareThemeBackdrop 该对象描述一个背景图案，可用作分享用户或聊天链接界面主题的背景
type ChatShareThemeBackdrop struct {
	// ID 背景图案的唯一标识符
	ID int64 `json:"id"`
	// Name 背景图案的名称
	Name string `json:"name"`
	// Colors 背景图案的颜色
	Colors UniqueGiftBackdropColors `json:"colors"`
}

// ChatMemberOwner 代表拥有聊天并拥有所有管理员权限的聊天成员
type ChatMemberOwner struct {
	// Status 成员在聊天中的状态，始终为“创建者”；对应 JSON 协议字面量依次为 `creator`
	Status string `json:"status"`
	// User 有关用户的信息
	User User `json:"user"`
	// IsAnonymous 当用户在聊天中的存在被隐藏
	IsAnonymous bool `json:"is_anonymous"`
	// CustomTitle 可选。该用户的自定义标题
	CustomTitle *string `json:"custom_title,omitempty"`
}

// ChatMemberAdministrator 代表具有一些附加权限的聊天成员
type ChatMemberAdministrator struct {
	// Status 成员在聊天中的状态始终为“管理员”；对应 JSON 协议字面量依次为 `administrator`
	Status string `json:"status"`
	// User 有关用户的信息
	User User `json:"user"`
	// CanBeEdited 当允许机器人编辑该用户的管理员权限
	CanBeEdited bool `json:"can_be_edited"`
	// IsAnonymous 当用户在聊天中的存在被隐藏
	IsAnonymous bool `json:"is_anonymous"`
	// CanManageChat 确实如此，如果管理员可以访问聊天事件日志、获取增强列表、查看隐藏的超级群和频道成员、报告垃圾邮件、忽略慢速模式以及将消息发送到聊天而无需支付 Telegram Stars。由任何其他管理员权限暗示
	CanManageChat bool `json:"can_manage_chat"`
	// CanDeleteMessages 当管理员可以删除其他用户的消息
	CanDeleteMessages bool `json:"can_delete_messages"`
	// CanManageVideoChats 确实如此，如果管理员可以管理视频聊天
	CanManageVideoChats bool `json:"can_manage_video_chats"`
	// CanRestrictMembers 当管理员可以限制、禁止或取消禁止聊天成员，或者访问超级群统计信息
	CanRestrictMembers bool `json:"can_restrict_members"`
	// CanPromoteMembers 当管理员可以添加具有其自身权限子集的新管理员或直接或间接降级他们已提升的管理员（由用户指定的管理员提升）
	CanPromoteMembers bool `json:"can_promote_members"`
	// CanChangeInfo 当允许用户更改聊天标题、照片和其他设置
	CanChangeInfo bool `json:"can_change_info"`
	// CanInviteUsers 当允许用户邀请新用户加入聊天
	CanInviteUsers bool `json:"can_invite_users"`
	// CanPostStories 确实如此，如果管理员可以在聊天中发布故事
	CanPostStories bool `json:"can_post_stories"`
	// CanEditStories 确实如此，如果管理员可以编辑其他用户发布的故事、将故事发布到聊天页面、固定聊天故事以及访问聊天的故事存档
	CanEditStories bool `json:"can_edit_stories"`
	// CanDeleteStories 当管理员可以删除其他用户发布的故事
	CanDeleteStories bool `json:"can_delete_stories"`
	// CanPostMessages 可选。确实如此，如果管理员可以在频道中发布消息、批准建议的帖子或访问频道统计数据；仅适用于频道
	CanPostMessages *bool `json:"can_post_messages,omitempty"`
	// CanEditMessages 可选。确实如此，如果管理员可以编辑其他用户的消息并且可以固定消息；仅适用于频道
	CanEditMessages *bool `json:"can_edit_messages,omitempty"`
	// CanPinMessages 可选。如果允许用户固定消息，则为 true；仅适用于团体和超团体
	CanPinMessages *bool `json:"can_pin_messages,omitempty"`
	// CanManageTopics 可选。当允许用户创建、重命名、关闭和重新打开论坛主题；仅适用于超级群
	CanManageTopics *bool `json:"can_manage_topics,omitempty"`
	// CanManageDirectMessages 可选。确实如此，如果管理员可以管理频道的直接消息并拒绝建议的帖子；仅适用于频道
	CanManageDirectMessages *bool `json:"can_manage_direct_messages,omitempty"`
	// CanManageTags 可选。确实，如果管理员可以编辑普通会员的标签；仅适用于团体和超团体。如果省略，则默认为 can_pin_messages 的值
	CanManageTags *bool `json:"can_manage_tags,omitempty"`
	// CanSendWelcomeMessages 当管理员可以管理聊天欢迎消息，或者对于机器人而言可以直接发送欢迎消息
	CanSendWelcomeMessages bool `json:"can_send_welcome_messages"`
	// CustomTitle 可选。该用户的自定义标题
	CustomTitle *string `json:"custom_title,omitempty"`
}

// ChatMemberMember 代表没有附加权限或限制的聊天成员
type ChatMemberMember struct {
	// Status 聊天中会员状态始终为“会员”；对应 JSON 协议字面量依次为 `member`
	Status string `json:"status"`
	// Tag 可选。会员标签
	Tag *string `json:"tag,omitempty"`
	// User 有关用户的信息
	User User `json:"user"`
	// UntilDate 可选。用户订阅到期的日期； Unix时间
	UntilDate *int64 `json:"until_date,omitempty"`
}

// ChatMemberRestricted 代表在聊天中受到某些限制的聊天成员。仅限超级团体
type ChatMemberRestricted struct {
	// Status 成员在聊天中的状态，始终“受限”；对应 JSON 协议字面量依次为 `restricted`
	Status string `json:"status"`
	// Tag 可选。会员标签
	Tag *string `json:"tag,omitempty"`
	// User 有关用户的信息
	User User `json:"user"`
	// IsMember 当用户在发出请求时是聊天的成员
	IsMember bool `json:"is_member"`
	// CanSendMessages 如果允许用户发送文本消息、丰富消息、联系人、抽奖、抽奖获奖者、发票、位置和场所，则为 true
	CanSendMessages bool `json:"can_send_messages"`
	// CanSendAudios 当允许用户发送音频
	CanSendAudios bool `json:"can_send_audios"`
	// CanSendDocuments 当允许用户发送文档
	CanSendDocuments bool `json:"can_send_documents"`
	// CanSendPhotos 当允许用户发送照片
	CanSendPhotos bool `json:"can_send_photos"`
	// CanSendVideos 当允许用户发送视频
	CanSendVideos bool `json:"can_send_videos"`
	// CanSendVideoNotes 当允许用户发送视频笔记
	CanSendVideoNotes bool `json:"can_send_video_notes"`
	// CanSendVoiceNotes 当允许用户发送语音留言
	CanSendVoiceNotes bool `json:"can_send_voice_notes"`
	// CanSendPolls 当允许用户发送民意调查和清单
	CanSendPolls bool `json:"can_send_polls"`
	// CanSendOtherMessages 确实如此，如果用户被允许发送动画、游戏、贴纸并使用内联机器人
	CanSendOtherMessages bool `json:"can_send_other_messages"`
	// CanAddWebPagePreviews 当允许用户将网页预览添加到其消息中
	CanAddWebPagePreviews bool `json:"can_add_web_page_previews"`
	// CanReactToMessages 当允许用户对消息做出反应
	CanReactToMessages bool `json:"can_react_to_messages"`
	// CanEditTag 当允许用户编辑自己的标签
	CanEditTag bool `json:"can_edit_tag"`
	// CanChangeInfo 当允许用户更改聊天标题、照片和其他设置
	CanChangeInfo bool `json:"can_change_info"`
	// CanInviteUsers 当允许用户邀请新用户加入聊天
	CanInviteUsers bool `json:"can_invite_users"`
	// CanPinMessages 当允许用户固定消息
	CanPinMessages bool `json:"can_pin_messages"`
	// CanManageTopics 当允许用户创建论坛主题
	CanManageTopics bool `json:"can_manage_topics"`
	// UntilDate 对该用户解除限制的日期； Unix 时间。如果为 0，则用户将永远受到限制
	UntilDate int64 `json:"until_date"`
}

// ChatMemberLeft 代表当前不是聊天成员但可能自己加入的聊天成员
type ChatMemberLeft struct {
	// Status 成员在聊天中的状态始终为“离开”；对应 JSON 协议字面量依次为 `left`
	Status string `json:"status"`
	// User 有关用户的信息
	User User `json:"user"`
}

// ChatMemberBanned 代表在聊天中被禁止的聊天成员，无法返回聊天或查看聊天消息
type ChatMemberBanned struct {
	// Status 会员在聊天中的状态，总是被“踢”；对应 JSON 协议字面量依次为 `kicked`
	Status string `json:"status"`
	// User 有关用户的信息
	User User `json:"user"`
	// UntilDate 对该用户解除限制的日期； Unix 时间。如果为 0，则该用户将被永久禁止
	UntilDate int64 `json:"until_date"`
}

// Birthdate 描述用户的出生日期
type Birthdate struct {
	// Day 用户的出生日期； 1-31
	Day int64 `json:"day"`
	// Month 用户出生月份； 1-12
	Month int64 `json:"month"`
	// Year 可选。用户出生年份
	Year *int64 `json:"year,omitempty"`
}

// BusinessIntro 包含有关 Telegram Business 帐户的起始页设置的信息
type BusinessIntro struct {
	// Title 可选。业务介绍的标题文本
	Title *string `json:"title,omitempty"`
	// Message 可选。业务介绍的消息文本
	Message *string `json:"message,omitempty"`
	// Sticker 可选。业务介绍贴纸
	Sticker *Sticker `json:"sticker,omitempty"`
}

// BusinessLocation 包含有关 Telegram Business 帐户位置的信息
type BusinessLocation struct {
	// Address 企业地址
	Address string `json:"address"`
	// Location 可选。企业所在地
	Location *Location `json:"location,omitempty"`
}

// BusinessOpeningHoursInterval 描述企业营业的时间间隔
type BusinessOpeningHoursInterval struct {
	// OpeningMinute 一周中分钟的序号，从星期一开始，标志着营业时间间隔的开始； 0-7*24*60
	OpeningMinute int64 `json:"opening_minute"`
	// ClosingMinute 一周中分钟的序号，从星期一开始，标志着营业时间间隔的结束； 0-8*24*60
	ClosingMinute int64 `json:"closing_minute"`
}

// BusinessOpeningHours 描述企业的营业时间
type BusinessOpeningHours struct {
	// TimeZoneName 定义开放时间的时区的唯一名称
	TimeZoneName string `json:"time_zone_name"`
	// OpeningHours 描述营业时间的时间间隔列表
	OpeningHours []BusinessOpeningHoursInterval `json:"opening_hours"`
}

// UserRating 该对象描述了基于 Telegram Star 支出的用户评级
type UserRating struct {
	// Level 用户的当前级别，表明他们在购买数字商品和服务时的可靠性。级别越高，表明客户越值得信赖；负值可能是令人担忧的原因
	Level int64 `json:"level"`
	// Rating 用户评分的数值；评级越高越好
	Rating int64 `json:"rating"`
	// CurrentLevelRating 达到当前等级所需的等级值
	CurrentLevelRating int64 `json:"current_level_rating"`
	// NextLevelRating 可选。达到下一等级所需的等级值；如果达到最大级别则省略
	NextLevelRating *int64 `json:"next_level_rating,omitempty"`
}

// AreaPosition 描述故事媒体或 TON 钱包卡片上矩形区域的位置
type AreaPosition struct {
	// XPercentage 区域中心的横坐标，以介质宽度的百分比表示
	XPercentage float64 `json:"x_percentage"`
	// YPercentage 区域中心的纵坐标，以介质高度的百分比表示
	YPercentage float64 `json:"y_percentage"`
	// WidthPercentage 区域矩形的宽度，以介质宽度的百分比表示
	WidthPercentage float64 `json:"width_percentage"`
	// HeightPercentage 区域矩形的高度，以媒体高度的百分比表示
	HeightPercentage float64 `json:"height_percentage"`
	// RotationAngle 矩形顺时针旋转角度，单位为度； 0-360
	RotationAngle float64 `json:"rotation_angle"`
	// CornerRadiusPercentage 矩形圆角的半径，以介质宽度的百分比表示
	CornerRadiusPercentage float64 `json:"corner_radius_percentage"`
}

// StoryAreaPosition 是 AreaPosition 的旧名称。
//
// Deprecated: Bot API 10.4 将 StoryAreaPosition 重命名为 AreaPosition，请改用 AreaPosition。
type StoryAreaPosition = AreaPosition

// LocationAddress 描述位置的物理地址
type LocationAddress struct {
	// CountryCode 位置所在国家/地区的两个字母的 ISO 3166-1 alpha-2 国家/地区代码
	CountryCode string `json:"country_code"`
	// State 可选。所在地状态
	State *string `json:"state,omitempty"`
	// City 可选。所在地城市
	City *string `json:"city,omitempty"`
	// Street 可选。该地点的街道地址
	Street *string `json:"street,omitempty"`
}

// StoryAreaTypeLocation 描述指向某个位置的故事区域。目前，一个故事最多可以有 10 个地点区域
type StoryAreaTypeLocation struct {
	// Type 区域类型，始终为“位置”；对应 JSON 协议字面量依次为 `location`
	Type string `json:"type"`
	// Latitude 位置纬度（以度为单位）
	Latitude float64 `json:"latitude"`
	// Longitude 位置经度（以度为单位）
	Longitude float64 `json:"longitude"`
	// Address 可选。地点地址
	Address *LocationAddress `json:"address,omitempty"`
}

// StoryAreaTypeSuggestedReaction 描述指向建议反应的故事区域。目前，一个故事最多可以有 5 个建议反应区域
type StoryAreaTypeSuggestedReaction struct {
	// Type 区域类型，始终为“suggested_reaction”
	Type string `json:"type"`
	// ReactionType 反应类型
	ReactionType ReactionType `json:"reaction_type"`
	// IsDark 可选。如果反应区域有深色背景，则通过 True
	IsDark *bool `json:"is_dark,omitempty"`
	// IsFlipped 可选。如果反应区域角翻转则传递 True
	IsFlipped *bool `json:"is_flipped,omitempty"`
}

// StoryAreaTypeLink 描述指向 HTTP 或 tg:// 链接的故事区域。目前，一个故事最多可以有 3 个链接区域
type StoryAreaTypeLink struct {
	// Type 区域类型，始终为“链接”；对应 JSON 协议字面量依次为 `link`
	Type string `json:"type"`
	// URL 单击该区域时要打开的 HTTP 或 tg:// URL
	URL string `json:"url"`
}

// StoryAreaTypeWeather 描述包含天气信息的故事区域。目前，一个故事最多可以有 3 个天气区域
type StoryAreaTypeWeather struct {
	// Type 区域类型，始终为“天气”；对应 JSON 协议字面量依次为 `weather`
	Type string `json:"type"`
	// Temperature 温度，摄氏度
	Temperature float64 `json:"temperature"`
	// Emoji 代表天气的表情符号
	Emoji string `json:"emoji"`
	// BackgroundColor ARGB 格式的区域背景颜色
	BackgroundColor int64 `json:"background_color"`
}

// StoryAreaTypeUniqueGift 描述一个指向独特礼物的故事区域。目前，一个故事最多可以有 1 个独特的礼物区
type StoryAreaTypeUniqueGift struct {
	// Type 区域类型，始终为“unique_gift”
	Type string `json:"type"`
	// Name 礼物的独特名称
	Name string `json:"name"`
}

// StoryArea 描述故事媒体上的可点击区域
type StoryArea struct {
	// Position 区域位置
	Position AreaPosition `json:"position"`
	// Type 区域类型
	Type StoryAreaType `json:"type"`
}

// ReactionTypeEmoji 该反应基于表情符号
type ReactionTypeEmoji struct {
	// Type 反应类型，始终为“表情符号”；对应 JSON 协议字面量依次为 `emoji`
	Type string `json:"type"`
	// Emoji 反应表情符号。目前，它可以是 ""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、"" 之一， ""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""、""
	Emoji string `json:"emoji"`
}

// ReactionTypeCustomEmoji 该反应基于自定义表情符号
type ReactionTypeCustomEmoji struct {
	// Type 反应类型，始终为“custom_emoji”
	Type string `json:"type"`
	// CustomEmojiID 自定义表情符号标识符
	CustomEmojiID string `json:"custom_emoji_id"`
}

// ReactionTypePaid 反应是付费的
type ReactionTypePaid struct {
	// Type 反应类型，始终“付费”；对应 JSON 协议字面量依次为 `paid`
	Type string `json:"type"`
}

// ReactionCount 表示添加到消息的反应以及添加的次数
type ReactionCount struct {
	// Type 反应类型
	Type ReactionType `json:"type"`
	// TotalCount 添加反应次数
	TotalCount int64 `json:"total_count"`
}

// MessageReactionUpdated 该对象表示用户对消息执行的反应的变化
type MessageReactionUpdated struct {
	// Chat 包含用户回应消息的聊天
	Chat Chat `json:"chat"`
	// MessageID 聊天内消息的唯一标识符
	MessageID int64 `json:"message_id"`
	// User 可选。更改反应的用户（如果该用户不是匿名的）
	User *User `json:"user,omitempty"`
	// ActorChat 可选。如果用户是匿名的，则代表其反应已更改的聊天
	ActorChat *Chat `json:"actor_chat,omitempty"`
	// Date Unix 时间更改的日期
	Date int64 `json:"date"`
	// OldReaction 用户设置的先前反应类型列表
	OldReaction []ReactionType `json:"old_reaction"`
	// NewReaction 用户设置的新反应类型列表
	NewReaction []ReactionType `json:"new_reaction"`
}

// MessageReactionCountUpdated 该对象表示对具有匿名反应的消息的反应变化
type MessageReactionCountUpdated struct {
	// Chat 包含消息的聊天记录
	Chat Chat `json:"chat"`
	// MessageID 聊天内的唯一消息标识符
	MessageID int64 `json:"message_id"`
	// Date Unix 时间更改的日期
	Date int64 `json:"date"`
	// Reactions 消息中出现的反应列表
	Reactions []ReactionCount `json:"reactions"`
}

// ForumTopic 该对象代表论坛主题
type ForumTopic struct {
	// MessageThreadID 论坛主题的唯一标识符
	MessageThreadID int64 `json:"message_thread_id"`
	// Name 主题名称
	Name string `json:"name"`
	// IconColor RGB 格式的主题图标颜色
	IconColor int64 `json:"icon_color"`
	// IconCustomEmojiID 可选。显示为主题图标的自定义表情符号的唯一标识符
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
	// IsNameImplicit 可选。是的，如果主题的名称未由其创建者明确指定，并且可能需要由机器人更改
	IsNameImplicit *bool `json:"is_name_implicit,omitempty"`
}

// GiftBackground 该对象描述了礼物的背景
type GiftBackground struct {
	// CenterColor RGB 格式的背景中心颜色
	CenterColor int64 `json:"center_color"`
	// EdgeColor RGB 格式的背景边缘颜色
	EdgeColor int64 `json:"edge_color"`
	// TextColor RGB 格式的背景文本颜色
	TextColor int64 `json:"text_color"`
}

// Gift 该对象代表机器人可以发送的礼物
type Gift struct {
	// ID 礼物的唯一标识符
	ID string `json:"id"`
	// Sticker 代表礼物的贴纸
	Sticker Sticker `json:"sticker"`
	// StarCount 发送贴纸必须支付的 Telegram Stars 数量
	StarCount int64 `json:"star_count"`
	// UpgradeStarCount 可选。将礼物升级为独特礼物所需支付的 Telegram Star 数量
	UpgradeStarCount *int64 `json:"upgrade_star_count,omitempty"`
	// IsPremium 可选。确实如此，如果礼物只能由 Telegram Premium 订阅者购买
	IsPremium *bool `json:"is_premium,omitempty"`
	// HasColors 可选。确实如此，如果可以使用礼物（升级后）来定制用户的外观
	HasColors *bool `json:"has_colors,omitempty"`
	// TotalCount 可选。所有用户可送出的该类型礼物总数；仅限有限礼物
	TotalCount *int64 `json:"total_count,omitempty"`
	// RemainingCount 可选。所有用户可发送的该类型礼物的剩余数量；仅限有限礼物
	RemainingCount *int64 `json:"remaining_count,omitempty"`
	// PersonalTotalCount 可选。机器人可发送的该类型礼物总数；仅限有限礼物
	PersonalTotalCount *int64 `json:"personal_total_count,omitempty"`
	// PersonalRemainingCount 可选。机器人可发送的剩余该类型礼物数量；仅限有限礼物
	PersonalRemainingCount *int64 `json:"personal_remaining_count,omitempty"`
	// Background 可选。礼物的背景
	Background *GiftBackground `json:"background,omitempty"`
	// UniqueGiftVariantCount 可选。礼物升级可获得的不同独特礼物总数
	UniqueGiftVariantCount *int64 `json:"unique_gift_variant_count,omitempty"`
	// PublisherChat 可选。有关发布礼物的聊天信息
	PublisherChat *Chat `json:"publisher_chat,omitempty"`
}

// Gifts 该对象代表一份礼物列表
type Gifts struct {
	// Gifts 礼物清单
	Gifts []Gift `json:"gifts"`
}

// UniqueGiftModel 该物品描述了一份独特礼物的模型
type UniqueGiftModel struct {
	// Name 型号名称
	Name string `json:"name"`
	// Sticker 代表独特礼物的贴纸
	Sticker Sticker `json:"sticker"`
	// RarityPerMille 每 1000 次礼物升级可获得此模型的独特礼物数量。精心制作的礼物始终为 0
	RarityPerMille int64 `json:"rarity_per_mille"`
	// Rarity 可选。如果是精心制作的模型，则该模型的稀有度。目前，可以是“不常见”、“稀有”、“史诗”或“传奇”；对应 JSON 协议字面量依次为 `uncommon`、`rare`、`epic`、`legendary`
	Rarity *string `json:"rarity,omitempty"`
}

// UniqueGiftSymbol 该物品描述了独特礼物图案上显示的符号
type UniqueGiftSymbol struct {
	// Name 符号名称
	Name string `json:"name"`
	// Sticker 代表独特礼物的贴纸
	Sticker Sticker `json:"sticker"`
	// RarityPerMille 每升级 1000 件礼物，获得该模型的独特礼物数量
	RarityPerMille int64 `json:"rarity_per_mille"`
}

// UniqueGiftBackdropColors 该对象描述了独特礼物的背景颜色
type UniqueGiftBackdropColors struct {
	// CenterColor RGB 格式的背景中心颜色
	CenterColor int64 `json:"center_color"`
	// EdgeColor RGB 格式的背景边缘颜色
	EdgeColor int64 `json:"edge_color"`
	// SymbolColor 应用于 RGB 格式符号的颜色
	SymbolColor int64 `json:"symbol_color"`
	// TextColor 背景上文本的颜色（RGB 格式）
	TextColor int64 `json:"text_color"`
}

// UniqueGiftBackdrop 该物品描述了一份独特礼物的背景
type UniqueGiftBackdrop struct {
	// Name 背景名称
	Name string `json:"name"`
	// Colors 背景的颜色
	Colors UniqueGiftBackdropColors `json:"colors"`
	// RarityPerMille 每升级 1000 份礼物，获得此背景的独特礼物数量
	RarityPerMille int64 `json:"rarity_per_mille"`
}

// UniqueGiftColors 该对象包含有关用户姓名的配色方案、消息回复和基于独特礼物的链接预览的信息
type UniqueGiftColors struct {
	// ModelCustomEmojiID 独特礼物型号的自定义表情符号标识符
	ModelCustomEmojiID string `json:"model_custom_emoji_id"`
	// SymbolCustomEmojiID 独特礼物符号的自定义表情符号标识符
	SymbolCustomEmojiID string `json:"symbol_custom_emoji_id"`
	// LightThemeMainColor 浅色主题中使用的主色； RGB格式
	LightThemeMainColor int64 `json:"light_theme_main_color"`
	// LightThemeOtherColors 浅色主题中使用的 1-3 种附加颜色列表； RGB格式
	LightThemeOtherColors []int64 `json:"light_theme_other_colors"`
	// DarkThemeMainColor 深色主题中使用的主要颜色； RGB格式
	DarkThemeMainColor int64 `json:"dark_theme_main_color"`
	// DarkThemeOtherColors 深色主题中使用的 1-3 种附加颜色列表； RGB格式
	DarkThemeOtherColors []int64 `json:"dark_theme_other_colors"`
}

// UniqueGift 该物品描述了从普通礼物升级而来的独特礼物
type UniqueGift struct {
	// GiftID 升级礼物的常规礼物的标识符
	GiftID string `json:"gift_id"`
	// BaseName 此独特礼物升级后的常规礼物的人类可读名称
	BaseName string `json:"base_name"`
	// Name 礼物的独特名称。此名称可以在 https://t.me/nft/... 链接和故事区域中使用
	Name string `json:"name"`
	// Number 升级后的礼物在同一个普通礼物升级的礼物中唯一编号
	Number int64 `json:"number"`
	// Model 礼物型号
	Model UniqueGiftModel `json:"model"`
	// Symbol 礼物的象征
	Symbol UniqueGiftSymbol `json:"symbol"`
	// Backdrop 礼物的背景
	Backdrop UniqueGiftBackdrop `json:"backdrop"`
	// IsPremium 可选。确实如此，如果原来的常规礼物只能由 Telegram Premium 订阅者购买
	IsPremium *bool `json:"is_premium,omitempty"`
	// IsBurned 可选。是的，如果该礼物被用来制作另一件礼物并且不再可用
	IsBurned *bool `json:"is_burned,omitempty"`
	// IsFromBlockchain 可选。确实如此，如果礼物是从 TON 区块链分配的并且不能在 Telegram 中转售或转让
	IsFromBlockchain *bool `json:"is_from_blockchain,omitempty"`
	// Colors 可选。礼物所有者可以用于聊天名称、消息回复和链接预览的配色方案；适用于企业帐户礼品和目前仅打折的礼品
	Colors *UniqueGiftColors `json:"colors,omitempty"`
	// PublisherChat 可选。有关发布礼物的聊天信息
	PublisherChat *Chat `json:"publisher_chat,omitempty"`
}

// GiftInfo 描述有关发送或接收的常规礼物的服务消息
type GiftInfo struct {
	// Gift 有关礼物的信息
	Gift Gift `json:"gift"`
	// OwnedGiftID 可选。机器人收到的礼物的唯一标识符；仅适用于代表企业帐户收到的礼物
	OwnedGiftID *string `json:"owned_gift_id,omitempty"`
	// ConvertStarCount 可选。接收者可以通过兑换礼物获得的 Telegram Stars 数量；如果无法转换为 Telegram Stars，则省略
	ConvertStarCount *int64 `json:"convert_star_count,omitempty"`
	// PrepaidUpgradeStarCount 可选。为升级礼物而预付费用的 Telegram Star 数量
	PrepaidUpgradeStarCount *int64 `json:"prepaid_upgrade_star_count,omitempty"`
	// IsUpgradeSeparate 可选。是的，如果礼物的升级是在礼物发送后购买的
	IsUpgradeSeparate *bool `json:"is_upgrade_separate,omitempty"`
	// CanBeUpgraded 可选。确实，如果礼物可以升级为独特的礼物
	CanBeUpgraded *bool `json:"can_be_upgraded,omitempty"`
	// Text 可选。添加到礼物的消息文本
	Text *string `json:"text,omitempty"`
	// Entities 可选。文本中出现的特殊实体
	Entities *[]MessageEntity `json:"entities,omitempty"`
	// IsPrivate 可选。当发送者和礼物文本仅向礼物接收者显示；否则每个人都能看到它们
	IsPrivate *bool `json:"is_private,omitempty"`
	// UniqueGiftNumber 可选。升级时为该礼物保留唯一编号。请参阅 UniqueGift 中的数字字段
	UniqueGiftNumber *int64 `json:"unique_gift_number,omitempty"`
}

// UniqueGiftInfo 描述有关发送或接收的独特礼物的服务消息
type UniqueGiftInfo struct {
	// Gift 有关礼物的信息
	Gift UniqueGift `json:"gift"`
	// Origin 礼物的由来。目前，“升级”为普通礼品升级的礼品，“转让”为其他用户或渠道转让的礼品，“转售”为其他用户购买的礼品，“礼品升级”为礼品发送后购买的升级，“优惠”为通过礼品购买优惠购买或出售的礼品；对应 JSON 协议字面量依次为 `upgrade`、`transfer`、`resale`、`gifted_upgrade`、`offer`
	Origin string `json:"origin"`
	// Text 可选。添加到礼物中的消息文本
	Text *string `json:"text,omitempty"`
	// Entities 可选。文本中出现的特殊实体
	Entities *[]MessageEntity `json:"entities,omitempty"`
	// IsPrivate 可选。当发送者和礼物文本仅向礼物接收者显示；否则每个人都能看到它们
	IsPrivate *bool `json:"is_private,omitempty"`
	// LastResaleCurrency 可选。对于从其他用户处购买的礼物，是支付礼物时使用的货币。目前，“XTR”（代表 Telegram Stars）或“TON”（代表 TON 克）之一
	LastResaleCurrency *string `json:"last_resale_currency,omitempty"`
	// LastResaleAmount 可选。对于从其他用户处购买的礼物，以 Telegram Stars 或纳克为单位支付的礼物价格
	LastResaleAmount *int64 `json:"last_resale_amount,omitempty"`
	// OwnedGiftID 可选。机器人收到的礼物的唯一标识符；仅适用于代表企业帐户收到的礼物
	OwnedGiftID *string `json:"owned_gift_id,omitempty"`
	// TransferStarCount 可选。转让礼物必须支付的 Telegram Star 数量；如果机器人无法转移礼物则省略
	TransferStarCount *int64 `json:"transfer_star_count,omitempty"`
	// NextTransferDate 可选。可以转移礼物的时间点（Unix时间戳）。如果是过去的话，那么现在就可以转移礼物了
	NextTransferDate *int64 `json:"next_transfer_date,omitempty"`
}

// OwnedGiftRegular 描述用户或聊天拥有的常规礼物
type OwnedGiftRegular struct {
	// Type 礼物类型，始终为“常规”；对应 JSON 协议字面量依次为 `regular`
	Type string `json:"type"`
	// Gift 关于常规礼物的信息
	Gift Gift `json:"gift"`
	// OwnedGiftID 可选。机器人礼物的唯一标识符；仅适用于代表企业帐户收到的礼物
	OwnedGiftID *string `json:"owned_gift_id,omitempty"`
	// SenderUser 可选。礼物的发送者（如果是已知用户）
	SenderUser *User `json:"sender_user,omitempty"`
	// SendDate Unix 时间发送礼物的日期
	SendDate int64 `json:"send_date"`
	// Text 可选。添加到礼物的消息文本
	Text *string `json:"text,omitempty"`
	// Entities 可选。文本中出现的特殊实体
	Entities *[]MessageEntity `json:"entities,omitempty"`
	// IsPrivate 可选。当发送者和礼物文本仅向礼物接收者显示；否则每个人都能看到它们
	IsPrivate *bool `json:"is_private,omitempty"`
	// IsSaved 可选。确实，如果礼物显示在帐户的个人资料页面上；仅适用于代表企业帐户收到的礼物
	IsSaved *bool `json:"is_saved,omitempty"`
	// CanBeUpgraded 可选。确实，如果礼物可以升级为独特的礼物；仅适用于代表企业帐户收到的礼物
	CanBeUpgraded *bool `json:"can_be_upgraded,omitempty"`
	// WasRefunded 可选。是的，如果礼品已退款并且不再可用
	WasRefunded *bool `json:"was_refunded,omitempty"`
	// ConvertStarCount 可选。接收者可以代替礼物领取的 Telegram Stars 数量；如果礼物无法转换为 Telegram Stars，则省略；仅适用于代表企业帐户收到的礼物
	ConvertStarCount *int64 `json:"convert_star_count,omitempty"`
	// PrepaidUpgradeStarCount 可选。为升级礼物而支付的 Telegram 星星数量
	PrepaidUpgradeStarCount *int64 `json:"prepaid_upgrade_star_count,omitempty"`
	// IsUpgradeSeparate 可选。确实如此，如果礼物的升级是在礼物发送后购买的；仅适用于代表企业帐户收到的礼物
	IsUpgradeSeparate *bool `json:"is_upgrade_separate,omitempty"`
	// UniqueGiftNumber 可选。升级时为该礼物保留唯一编号。请参阅 UniqueGift 中的数字字段
	UniqueGiftNumber *int64 `json:"unique_gift_number,omitempty"`
}

// OwnedGiftUnique 描述用户或聊天收到并拥有的独特礼物
type OwnedGiftUnique struct {
	// Type 礼物的类型始终“独特”；对应 JSON 协议字面量依次为 `unique`
	Type string `json:"type"`
	// Gift 有关独特礼物的信息
	Gift UniqueGift `json:"gift"`
	// OwnedGiftID 可选。机器人收到的礼物的唯一标识符；仅适用于代表企业帐户收到的礼物
	OwnedGiftID *string `json:"owned_gift_id,omitempty"`
	// SenderUser 可选。礼物的发送者（如果是已知用户）
	SenderUser *User `json:"sender_user,omitempty"`
	// SendDate Unix 时间发送礼物的日期
	SendDate int64 `json:"send_date"`
	// IsSaved 可选。确实，如果礼物显示在帐户的个人资料页面上；仅适用于代表企业帐户收到的礼物
	IsSaved *bool `json:"is_saved,omitempty"`
	// CanBeTransferred 可选。确实，如果礼物可以转让给另一个所有者；仅适用于代表企业帐户收到的礼物
	CanBeTransferred *bool `json:"can_be_transferred,omitempty"`
	// TransferStarCount 可选。转让礼物必须支付的 Telegram Star 数量；如果机器人无法转移礼物则省略
	TransferStarCount *int64 `json:"transfer_star_count,omitempty"`
	// NextTransferDate 可选。可以转移礼物的时间点（Unix时间戳）。如果是过去的话，那么现在就可以转移礼物了
	NextTransferDate *int64 `json:"next_transfer_date,omitempty"`
}

// OwnedGifts 包含用户或聊天收到和拥有的礼物列表
type OwnedGifts struct {
	// TotalCount 用户或聊天拥有的礼物总数
	TotalCount int64 `json:"total_count"`
	// Gifts 礼物清单
	Gifts []OwnedGift `json:"gifts"`
	// NextOffset 可选。下一个请求的偏移量。如果为空，则没有更多结果
	NextOffset *string `json:"next_offset,omitempty"`
}

// BotAccessSettings 该对象描述机器人的访问设置
type BotAccessSettings struct {
	// IsAccessRestricted 确实如此，如果只有选定的用户可以访问机器人。机器人的所有者始终可以访问它
	IsAccessRestricted bool `json:"is_access_restricted"`
	// AddedUsers 可选。如果访问受到限制，则有权访问机器人的其他用户的列表
	AddedUsers *[]User `json:"added_users,omitempty"`
}

// AcceptedGiftTypes 该对象描述了可以赠送给用户或聊天的礼物类型
type AcceptedGiftTypes struct {
	// UnlimitedGifts 是的，如果接受无限量的常规礼物
	UnlimitedGifts bool `json:"unlimited_gifts"`
	// LimitedGifts 确实，如果接受有限的常规礼物
	LimitedGifts bool `json:"limited_gifts"`
	// UniqueGifts 确实，如果接受独特的礼物或可以免费升级为独特的礼物
	UniqueGifts bool `json:"unique_gifts"`
	// PremiumSubscription 当接受 Telegram Premium 订阅
	PremiumSubscription bool `json:"premium_subscription"`
	// GiftsFromChannels 是的，如果接受来自渠道的独特礼物的转让
	GiftsFromChannels bool `json:"gifts_from_channels"`
}

// StarAmount 描述 Telegram Stars 的数量
type StarAmount struct {
	// Amount Telegram Stars 的整数数量，四舍五入到 0；可以为负数
	Amount int64 `json:"amount"`
	// NanostarAmount 可选。 Telegram Stars 的 1/1000000000 股数量；从-999999999 到 999999999；当且仅当 amount 为非正数时才可以为负数
	NanostarAmount *int64 `json:"nanostar_amount,omitempty"`
}

// BotCommandScopeDefault 代表机器人命令的默认范围。如果没有为用户指定范围较窄的命令，则使用默认命令
type BotCommandScopeDefault struct {
	// Type 范围类型，必须是默认值
	Type string `json:"type"`
}

// BotCommandScopeAllPrivateChats 代表机器人命令的范围，涵盖所有私人聊天
type BotCommandScopeAllPrivateChats struct {
	// Type 范围类型，必须是 all_private_chats
	Type string `json:"type"`
}

// BotCommandScopeAllGroupChats 代表机器人命令的范围，涵盖所有群组和超级群组聊天
type BotCommandScopeAllGroupChats struct {
	// Type 范围类型，必须是 all_group_chats
	Type string `json:"type"`
}

// BotCommandScopeAllChatAdministrators 代表机器人命令的范围，涵盖所有群聊和超级群聊管理员
type BotCommandScopeAllChatAdministrators struct {
	// Type 范围类型，必须是 all_chat_administrators
	Type string `json:"type"`
}

// BotCommandScopeChat 代表机器人命令的范围，涵盖特定的聊天
type BotCommandScopeChat struct {
	// Type 范围类型，必须是聊天
	Type string `json:"type"`
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID ChatID `json:"chat_id"`
}

// BotCommandScopeChatAdministrators 代表机器人命令的范围，涵盖特定群组或超级群组聊天的所有管理员
type BotCommandScopeChatAdministrators struct {
	// Type 范围类型，必须是 chat_administrators
	Type string `json:"type"`
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID ChatID `json:"chat_id"`
}

// BotCommandScopeChatMember 代表机器人命令的范围，涵盖群组或超级群组聊天的特定成员
type BotCommandScopeChatMember struct {
	// Type 范围类型，必须是chat_member
	Type string `json:"type"`
	// ChatID 目标聊天的唯一标识符或目标超级群的用户名，格式为 @username。不支持频道私信聊天和频道聊天
	ChatID ChatID `json:"chat_id"`
	// UserID 目标用户的唯一标识符
	UserID int64 `json:"user_id"`
}

// BotName 该对象代表机器人的名称
type BotName struct {
	// Name 机器人的名字
	Name string `json:"name"`
}

// BotDescription 该对象代表机器人的描述
type BotDescription struct {
	// Description 机器人的描述
	Description string `json:"description"`
}

// BotShortDescription 该对象代表机器人的简短描述
type BotShortDescription struct {
	// ShortDescription 机器人的简短描述
	ShortDescription string `json:"short_description"`
}

// MenuButtonCommands 代表一个菜单按钮，用于打开机器人的命令列表
type MenuButtonCommands struct {
	// Type 按钮类型，必须是命令
	Type string `json:"type"`
}

// MenuButtonWebApp 代表一个菜单按钮，用于启动 Web 应用程序
type MenuButtonWebApp struct {
	// Type 按钮的类型，必须是 web_app
	Type string `json:"type"`
	// Text 按钮上的文字
	Text string `json:"text"`
	// WebApp 用户按下按钮时将启动的 Web 应用程序的描述。 Web 应用程序将能够使用answerWebAppQuery 方法代表用户发送任意消息。或者，可以在对象中指定指向机器人 Web 应用程序的 t.me 链接，而不是 Web 应用程序的 URL，在这种情况下，将打开 Web 应用程序，就像用户按下该链接一样
	WebApp WebAppInfo `json:"web_app"`
}

// MenuButtonDefault 描述未设置菜单按钮的特定值
type MenuButtonDefault struct {
	// Type 按钮类型，必须是默认值
	Type string `json:"type"`
}

// ChatBoostSourcePremium 奖励是通过订阅 Telegram Premium 或将 Telegram Premium 订阅赠送给其他用户来获得的
type ChatBoostSourcePremium struct {
	// Source 动力源泉，始终“优质”；对应 JSON 协议字面量依次为 `premium`
	Source string `json:"source"`
	// User 促进聊天的用户
	User User `json:"user"`
}

// ChatBoostSourceGiftCode 这种提升是通过创建 Telegram Premium 礼品代码来促进聊天而获得的。在相应的 Telegram Premium 订阅期间，每个此类代码都会使聊天速度提高 4 倍
type ChatBoostSourceGiftCode struct {
	// Source 提升来源，始终为“gift_code”
	Source string `json:"source"`
	// User 为其创建礼品代码的用户
	User User `json:"user"`
}

// ChatBoostSourceGiveaway 这一提升是通过创建 Telegram Premium 或 Telegram Star 赠品获得的。在 Telegram Premium 赠品的相应 Telegram Premium 订阅期间，聊天量将提高 4 倍，而 Telegram Star 赠品的一年内的prize_star_count / 500 次
type ChatBoostSourceGiveaway struct {
	// Source 提升的源泉，永远是“赠品”；对应 JSON 协议字面量依次为 `giveaway`
	Source string `json:"source"`
	// GiveawayMessageID 赠品聊天中消息的标识符；该消息可能已被删除。如果消息尚未发送，则可能为 0
	GiveawayMessageID int64 `json:"giveaway_message_id"`
	// User 可选。在赠品中获得奖品的用户（如果有）；仅限 Telegram Premium 赠品
	User *User `json:"user,omitempty"`
	// PrizeStarCount 可选。赠品获胜者之间分配的 Telegram Star 数量；仅限 Telegram Star 赠品
	PrizeStarCount *int64 `json:"prize_star_count,omitempty"`
	// IsUnclaimed 可选。确实，如果赠品已完成，但没有用户赢得奖品
	IsUnclaimed *bool `json:"is_unclaimed,omitempty"`
}

// ChatBoost 该对象包含有关聊天增强的信息
type ChatBoost struct {
	// BoostID 提升的唯一标识符
	BoostID string `json:"boost_id"`
	// AddDate 聊天增强的时间点（Unix 时间戳）
	AddDate int64 `json:"add_date"`
	// ExpirationDate 除非延长了助推器的 Telegram Premium 订阅，否则助推器将自动过期的时间点（Unix 时间戳）
	ExpirationDate int64 `json:"expiration_date"`
	// Source 额外提升的来源
	Source ChatBoostSource `json:"source"`
}

// ChatBoostUpdated 该对象表示添加到聊天或更改的增强
type ChatBoostUpdated struct {
	// Chat 聊天内容得到提升
	Chat Chat `json:"chat"`
	// Boost 有关聊天增强的信息
	Boost ChatBoost `json:"boost"`
}

// ChatBoostRemoved 该对象代表从聊天中删除的提升
type ChatBoostRemoved struct {
	// Chat 聊天内容得到提升
	Chat Chat `json:"chat"`
	// BoostID 提升的唯一标识符
	BoostID string `json:"boost_id"`
	// RemoveDate 取消提升的时间点（Unix 时间戳）
	RemoveDate int64 `json:"remove_date"`
	// Source 移除提升的来源
	Source ChatBoostSource `json:"source"`
}

// ChatOwnerLeft 描述有关聊天所有者离开聊天的服务消息
type ChatOwnerLeft struct {
	// NewOwner 可选。如果前任所有者没有返回聊天，则该用户将成为聊天的新所有者
	NewOwner *User `json:"new_owner,omitempty"`
}

// ChatOwnerChanged 描述有关聊天中所有权变更的服务消息
type ChatOwnerChanged struct {
	// NewOwner 聊天的新主人
	NewOwner User `json:"new_owner"`
}

// UserChatBoosts 该对象表示用户添加到聊天中的增强列表
type UserChatBoosts struct {
	// Boosts 用户添加到聊天中的提升列表
	Boosts []ChatBoost `json:"boosts"`
}

// BusinessBotRights 代表商业机器人的权利
type BusinessBotRights struct {
	// CanReply 可选。当机器人可以在过去 24 小时内收到消息的私人聊天中发送和编辑消息
	CanReply *bool `json:"can_reply,omitempty"`
	// CanReadMessages 可选。确实，如果机器人可以将传入的私人消息标记为已读
	CanReadMessages *bool `json:"can_read_messages,omitempty"`
	// CanDeleteSentMessages 可选。当机器人可以删除机器人发送的消息
	CanDeleteSentMessages *bool `json:"can_delete_sent_messages,omitempty"`
	// CanDeleteAllMessages 可选。确实，如果机器人可以删除托管聊天中的所有私人消息
	CanDeleteAllMessages *bool `json:"can_delete_all_messages,omitempty"`
	// CanEditName 可选。确实如此，如果机器人可以编辑企业帐户的名字和姓氏
	CanEditName *bool `json:"can_edit_name,omitempty"`
	// CanEditBio 可选。确实，如果机器人可以编辑企业帐户的简介
	CanEditBio *bool `json:"can_edit_bio,omitempty"`
	// CanEditProfilePhoto 可选。确实，如果机器人可以编辑企业帐户的个人资料照片
	CanEditProfilePhoto *bool `json:"can_edit_profile_photo,omitempty"`
	// CanEditUsername 可选。确实，如果机器人可以编辑企业帐户的用户名
	CanEditUsername *bool `json:"can_edit_username,omitempty"`
	// CanChangeGiftSettings 可选。确实如此，如果机器人可以更改与企业帐户的礼物有关的隐私设置
	CanChangeGiftSettings *bool `json:"can_change_gift_settings,omitempty"`
	// CanViewGiftsAndStars 可选。确实如此，如果机器人可以查看礼物以及企业帐户拥有的 Telegram Stars 数量
	CanViewGiftsAndStars *bool `json:"can_view_gifts_and_stars,omitempty"`
	// CanConvertGiftsToStars 可选。确实如此，如果机器人可以将企业帐户拥有的常规礼物转换为 Telegram Stars
	CanConvertGiftsToStars *bool `json:"can_convert_gifts_to_stars,omitempty"`
	// CanTransferAndUpgradeGifts 可选。确实，如果机器人可以转移和升级企业帐户拥有的礼物
	CanTransferAndUpgradeGifts *bool `json:"can_transfer_and_upgrade_gifts,omitempty"`
	// CanTransferStars 可选。确实，如果机器人可以将企业帐户收到的 Telegram Stars 转移到自己的帐户，或者使用它们来升级和转移礼物
	CanTransferStars *bool `json:"can_transfer_stars,omitempty"`
	// CanManageStories 可选。确实如此，如果机器人可以代表企业帐户发布、编辑和删除故事
	CanManageStories *bool `json:"can_manage_stories,omitempty"`
}

// BusinessConnection 描述机器人与企业帐户的连接
type BusinessConnection struct {
	// ID 业务连接的唯一标识符
	ID string `json:"id"`
	// User 创建业务连接的企业帐户用户
	User User `json:"user"`
	// UserChatID 与创建业务连接的用户的私人聊天的标识符。该数字可能具有超过 32 个有效位，并且某些编程语言在解释它时可能存在困难/静默错误。但它最多有 52 个有效位，因此 64 位整数或双精度浮点类型可以安全地存储此标识符
	UserChatID int64 `json:"user_chat_id"`
	// Date 连接建立的日期（Unix 时间）
	Date int64 `json:"date"`
	// Rights 可选。商业机器人的权利
	Rights *BusinessBotRights `json:"rights,omitempty"`
	// IsEnabled 当连接处于活动状态
	IsEnabled bool `json:"is_enabled"`
}

// BusinessMessagesDeleted 从连接的企业帐户中删除消息时会收到此对象
type BusinessMessagesDeleted struct {
	// BusinessConnectionID 业务连接的唯一标识符
	BusinessConnectionID string `json:"business_connection_id"`
	// Chat 有关企业帐户中聊天的信息。机器人可能无权访问聊天或相应的用户
	Chat Chat `json:"chat"`
	// MessageIds 企业帐户聊天中已删除消息的标识符列表
	MessageIds []int64 `json:"message_ids"`
}

// PreparedInlineMessage 描述小应用程序用户发送的内嵌消息
type PreparedInlineMessage struct {
	// ID 准备好的消息的唯一标识符
	ID string `json:"id"`
	// ExpirationDate 准备好的消息的到期日期（Unix 时间）。过期的准备消息不能再使用
	ExpirationDate int64 `json:"expiration_date"`
}

// PreparedKeyboardButton 描述小应用程序用户使用的键盘按钮
type PreparedKeyboardButton struct {
	// ID 键盘按钮的唯一标识符
	ID string `json:"id"`
}

// InputMediaLink 表示要发送的 HTTP 链接
type InputMediaLink struct {
	// Type 媒体类型，必须是链接
	Type string `json:"type"`
	// URL 链接的 HTTP URL
	URL string `json:"url"`
}

// InputMediaLivePhoto 代表要发送的实时照片
type InputMediaLivePhoto struct {
	// Type 媒体类型，必须是live_photo
	Type string `json:"type"`
	// Media 要发送的实时照片的视频。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息»。目前不支持通过 URL 发送实时照片
	Media RequestFileData `json:"media"`
	// Photo 要发送的静态照片。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息»。目前不支持通过 URL 发送实时照片
	Photo RequestFileData `json:"photo"`
	// Caption 可选。待发送的直播照片的标题，实体解析后为0-1024个字符
	Caption *string `json:"caption,omitempty"`
	// ParseMode 可选。用于解析实时照片标题中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities *[]MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// HasSpoiler 可选。如果实时照片需要用剧透动画覆盖，则传递 True
	HasSpoiler *bool `json:"has_spoiler,omitempty"`
}

// InputMediaLocation 代表要发送的位置
type InputMediaLocation struct {
	// Type 媒体类型，必须是位置
	Type string `json:"type"`
	// Latitude 地点的纬度
	Latitude float64 `json:"latitude"`
	// Longitude 地点的经度
	Longitude float64 `json:"longitude"`
	// HorizontalAccuracy 可选。位置的不确定半径，以米为单位； 0-1500
	HorizontalAccuracy *float64 `json:"horizontal_accuracy,omitempty"`
}

// InputMediaSticker 代表要发送的贴纸文件
type InputMediaSticker struct {
	// Type 介质类型，必须是贴纸
	Type string `json:"type"`
	// Media 要发送的文件。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），传递 Telegram 的 HTTP URL 以从互联网获取 .WEBP 贴纸，或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新的 .WEBP、.TGS 或 .WEBM 贴纸。有关发送文件的更多信息 »
	Media RequestFileData `json:"media"`
	// Emoji 可选。与贴纸相关的表情符号；仅适用于刚刚上传的贴纸
	Emoji *string `json:"emoji,omitempty"`
}

// InputMediaVenue 代表要发送的地点
type InputMediaVenue struct {
	// Type 媒体类型，必须是场地
	Type string `json:"type"`
	// Latitude 地点的纬度
	Latitude float64 `json:"latitude"`
	// Longitude 地点的经度
	Longitude float64 `json:"longitude"`
	// Title 场地名称
	Title string `json:"title"`
	// Address 场地地址
	Address string `json:"address"`
	// FoursquareID 可选。场地的 Foursquare 标识符
	FoursquareID *string `json:"foursquare_id,omitempty"`
	// FoursquareType 可选。场地的 Foursquare 类型（如果已知）。 （例如，“arts_entertainment/default”、“arts_entertainment/aquarium”或“food/icecream”。）
	FoursquareType *string `json:"foursquare_type,omitempty"`
	// GooglePlaceID 可选。地点的 Google 地方信息标识符
	GooglePlaceID *string `json:"google_place_id,omitempty"`
	// GooglePlaceType 可选。 Google 地方信息的场地类型。 （请参阅支持的类型。）
	GooglePlaceType *string `json:"google_place_type,omitempty"`
}

// InputMediaVoiceNote 表示要发送的语音消息文件
type InputMediaVoiceNote struct {
	// Type 媒体类型，必须是voice_note
	Type string `json:"type"`
	// Media 要发送的文件。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），传递 Telegram 的 HTTP URL 以从 Internet 获取文件，或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息 »
	Media RequestFileData `json:"media"`
	// Caption 可选。待发送语音消息的标题，实体解析后为0-1024个字符
	Caption *string `json:"caption,omitempty"`
	// ParseMode 可选。解析语音消息标题中的实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities *[]MessageEntity `json:"caption_entities,omitempty"`
	// Duration 可选。语音消息的持续时间（以秒为单位）
	Duration *int64 `json:"duration,omitempty"`
}

// InputPaidMediaLivePhoto 发送的付费媒体是实时照片
type InputPaidMediaLivePhoto struct {
	// Type 媒体类型，必须是live_photo
	Type string `json:"type"`
	// Media 要发送的实时照片的视频。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息»。目前不支持通过 URL 发送实时照片
	Media RequestFileData `json:"media"`
	// Photo 要发送的静态照片。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息»。目前不支持通过 URL 发送实时照片
	Photo RequestFileData `json:"photo"`
}

// InputPaidMediaPhoto 要发送的付费媒体是照片
type InputPaidMediaPhoto struct {
	// Type 媒体类型，必须是照片
	Type string `json:"type"`
	// Media 要发送的文件。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），传递 Telegram 的 HTTP URL 以从互联网获取文件，或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息 »
	Media RequestFileData `json:"media"`
}

// InputPaidMediaVideo 要发送的付费媒体是视频
type InputPaidMediaVideo struct {
	// Type 媒体类型，必须是视频
	Type string `json:"type"`
	// Media 要发送的文件。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），传递 Telegram 的 HTTP URL 以从互联网获取文件，或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息 »
	Media RequestFileData `json:"media"`
	// Thumbnail 可选。发送的文件的缩略图；如果服务器端支持文件的缩略图生成，则可以忽略。缩略图应为 JPEG 格式且大小小于 200 kB。缩略图的宽度和高度不应超过 320。如果文件不是使用 multipart/form-data 上传的，则忽略。缩略图不能重复使用，只能作为新文件上传，因此如果缩略图是使用 <file_attach_name> 下的 multipart/form-data 上传的，则可以传递“attach://<file_attach_name>”。有关发送文件的更多信息 »
	Thumbnail RequestFileData `json:"thumbnail,omitempty"`
	// Cover 可选。消息中视频的封面。传递 file_id 以发送 Telegram 服务器上存在的文件（推荐），传递 Telegram 的 HTTP URL 以从互联网获取文件，或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。有关发送文件的更多信息 »
	Cover RequestFileData `json:"cover,omitempty"`
	// StartTimestamp 可选。消息中视频的开始时间戳
	StartTimestamp *int64 `json:"start_timestamp,omitempty"`
	// Width 可选。视频宽度
	Width *int64 `json:"width,omitempty"`
	// Height 可选。视频高度
	Height *int64 `json:"height,omitempty"`
	// Duration 可选。视频时长（以秒为单位）
	Duration *int64 `json:"duration,omitempty"`
	// SupportsStreaming 可选。如果上传的视频适合流式传输，则传递 True
	SupportsStreaming *bool `json:"supports_streaming,omitempty"`
}

// InputProfilePhotoStatic .JPG 格式的静态个人资料照片
type InputProfilePhotoStatic struct {
	// Type 个人资料照片的类型，必须是静态的
	Type string `json:"type"`
	// Photo 静态个人资料照片。个人资料照片无法重复使用，只能作为新文件上传，因此如果照片是使用 <file_attach_name> 下的 multipart/form-data 上传的，则可以传递“attach://<file_attach_name>”。有关发送文件的更多信息 »
	Photo RequestFileData `json:"photo"`
}

// InputProfilePhotoAnimated MPEG4 格式的动画个人资料照片
type InputProfilePhotoAnimated struct {
	// Type 个人资料照片的类型，必须是动画的
	Type string `json:"type"`
	// Animation 动画个人资料照片。个人资料照片无法重复使用，只能作为新文件上传，因此如果照片是使用 <file_attach_name> 下的 multipart/form-data 上传的，则可以传递“attach://<file_attach_name>”。有关发送文件的更多信息 »
	Animation RequestFileData `json:"animation"`
	// MainFrameTimestamp 可选。将用作静态个人资料照片的帧的时间戳（以秒为单位）。默认为 0.0
	MainFrameTimestamp *float64 `json:"main_frame_timestamp,omitempty"`
}

// InputStoryContentPhoto 描述要作为故事发布的照片
type InputStoryContentPhoto struct {
	// Type 内容类型，必须是照片
	Type string `json:"type"`
	// Photo 作为故事发布的照片。照片尺寸必须为 1080x1920，且不得超过 10 MB。照片不能重复使用，只能作为新文件上传，因此如果照片是使用 <file_attach_name> 下的 multipart/form-data 上传的，则可以传递“attach://<file_attach_name>”。有关发送文件的更多信息 »
	Photo RequestFileData `json:"photo"`
}

// InputStoryContentVideo 描述要作为故事发布的视频
type InputStoryContentVideo struct {
	// Type 内容类型，必须是视频
	Type string `json:"type"`
	// Video 作为故事发布的视频。视频大小必须为 720x1280、可流式传输、使用 H.265 编解码器编码、以 MPEG4 格式每秒添加关键帧，并且不得超过 30 MB。该视频无法重复使用，只能作为新文件上传，因此如果视频是使用 <file_attach_name> 下的 multipart/form-data 上传的，则可以传递“attach://<file_attach_name>”。有关发送文件的更多信息 »
	Video RequestFileData `json:"video"`
	// Duration 可选。视频的精确时长（以秒为单位）； 0-60
	Duration *float64 `json:"duration,omitempty"`
	// CoverFrameTimestamp 可选。将用作故事静态封面的帧的时间戳（以秒为单位）。默认为 0.0
	CoverFrameTimestamp *float64 `json:"cover_frame_timestamp,omitempty"`
	// IsAnimation 可选。如果视频没有声音则传递 True
	IsAnimation *bool `json:"is_animation,omitempty"`
}

// InputSticker 该对象描述要添加到贴纸集中的贴纸
type InputSticker struct {
	// Sticker 添加的贴纸。将 file_id 作为字符串传递以发送 Telegram 服务器上已存在的文件，将 HTTP URL 作为字符串传递给 Telegram 以从 Internet 获取文件，或传递“attach://<file_attach_name>”以使用 <file_attach_name> 名称下的 multipart/form-data 上传新文件。动画和视频贴纸无法通过 HTTP URL 上传。有关发送文件的更多信息 »
	Sticker RequestFileData `json:"sticker"`
	// Format 添加的贴纸的格式必须是“静态”（对于 .WEBP 或 .PNG 图像）、“动画”（对于 .TGS 动画）、“视频”（对于 .WEBM 视频）之一；对应 JSON 协议字面量依次为 `static`、`animated`、`video`
	Format string `json:"format"`
	// EmojiList 与贴纸相关的 1-20 个表情符号列表
	EmojiList []string `json:"emoji_list"`
	// MaskPosition 可选。面罩应放置在脸上的位置。仅适用于“面具”贴纸；对应 JSON 协议字面量依次为 `mask`
	MaskPosition *MaskPosition `json:"mask_position,omitempty"`
	// Keywords 可选。贴纸的 0-20 个搜索关键字列表，总长度最多 64 个字符。仅适用于“常规”和“自定义表情符号”贴纸；对应 JSON 协议字面量依次为 `regular`、`custom_emoji`
	Keywords *[]string `json:"keywords,omitempty"`
}

// RichMessage 格式丰富的消息
type RichMessage struct {
	// Blocks 讯息内容
	Blocks []RichBlock `json:"blocks"`
	// IsRtl 可选。当丰富消息必须从右到左显示
	IsRtl *bool `json:"is_rtl,omitempty"`
}

// InputRichMessage 描述要发送的丰富消息。必须使用 html、markdown 或 block 字段之一
type InputRichMessage struct {
	// Blocks 可选。要发送的丰富消息的内容描述为块列表
	Blocks *[]InputRichBlock `json:"blocks,omitempty"`
	// Html 可选。使用 HTML 格式描述要发送的丰富消息的内容。有关更多详细信息，请参阅丰富的消息格式选项。使用媒体字段指定消息中使用的媒体
	Html *string `json:"html,omitempty"`
	// Markdown 可选。使用 Markdown 格式描述要发送的丰富消息的内容。有关更多详细信息，请参阅丰富的消息格式选项。使用媒体字段指定消息中使用的媒体
	Markdown *string `json:"markdown,omitempty"`
	// Media 可选。使用 tg://photo?id=、tg://video?id= 和 tg://audio?id= 链接在 markdown 或 html 字段中指定的媒体列表
	Media *[]InputRichMessageMedia `json:"media,omitempty"`
	// IsRtl 可选。如果丰富消息必须从右向左显示，则传递 True
	IsRtl *bool `json:"is_rtl,omitempty"`
	// SkipEntityDetection 可选。传递 True 以跳过文本中实体（例如 URL、电子邮件地址、用户名提及、主题标签、现金标签、机器人命令或电话号码）的自动检测
	SkipEntityDetection *bool `json:"skip_entity_detection,omitempty"`
}

// InputRichMessageMedia 描述嵌入在传出的丰富消息中的媒体元素
type InputRichMessageMedia struct {
	// ID tg://photo?id=、tg://video?id= 或 tg://audio?id= 链接中使用的媒体的唯一标识符。 1-64 个字符，仅允许使用 A-Z、a-z、0-9、_ 和 -
	ID string `json:"id"`
	// Media 要发送的媒体。除了媒体本身及其属性之外的所有内容都将被忽略
	Media InputRichMessageMediaValue `json:"media"`
}

// RichTextBold 粗体文字
type RichTextBold struct {
	// Type 富文本的类型，始终为“粗体”；对应 JSON 协议字面量依次为 `bold`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
}

// RichTextItalic 斜体文本
type RichTextItalic struct {
	// Type 富文本的类型，始终为“斜体”；对应 JSON 协议字面量依次为 `italic`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
}

// RichTextUnderline 带下划线的文本
type RichTextUnderline struct {
	// Type 富文本类型，始终为“下划线”；对应 JSON 协议字面量依次为 `underline`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
}

// RichTextStrikethrough 带删除线的文本
type RichTextStrikethrough struct {
	// Type 富文本类型，始终为“删除线”；对应 JSON 协议字面量依次为 `strikethrough`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
}

// RichTextSpoiler 包含剧透的文字
type RichTextSpoiler struct {
	// Type 富文本的类型，总是“剧透”；对应 JSON 协议字面量依次为 `spoiler`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
}

// RichTextDateTime 格式化的日期和时间
type RichTextDateTime struct {
	// Type 富文本的类型，始终为“date_time”
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
	// UnixTime 与实体关联的 Unix 时间
	UnixTime int64 `json:"unix_time"`
	// DateTimeFormat 定义日期和时间格式的字符串。有关更多详细信息，请参阅日期时间实体格式
	DateTimeFormat string `json:"date_time_format"`
}

// RichTextTextMention 通过标识符提及 Telegram 用户
type RichTextTextMention struct {
	// Type 富文本的类型，始终为“text_mention”
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
	// User 提到的用户
	User User `json:"user"`
}

// RichTextSubscript 下标文本
type RichTextSubscript struct {
	// Type 富文本类型，始终为“下标”；对应 JSON 协议字面量依次为 `subscript`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
}

// RichTextSuperscript 上标文本
type RichTextSuperscript struct {
	// Type 富文本类型，始终为“上标”；对应 JSON 协议字面量依次为 `superscript`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
}

// RichTextMarked 有标记的文字
type RichTextMarked struct {
	// Type 富文本的类型，始终“标记”；对应 JSON 协议字面量依次为 `marked`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
}

// RichTextCode 等宽文本
type RichTextCode struct {
	// Type 富文本的类型，始终为“代码”；对应 JSON 协议字面量依次为 `code`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
}

// RichTextCustomEmoji 自定义表情符号
type RichTextCustomEmoji struct {
	// Type 富文本的类型，始终为“custom_emoji”
	Type string `json:"type"`
	// CustomEmojiID 自定义表情符号的唯一标识符。使用 getCustomEmojiStickers 获取有关贴纸的完整信息
	CustomEmojiID string `json:"custom_emoji_id"`
	// AlternativeText 自定义表情符号的替代表情符号
	AlternativeText string `json:"alternative_text"`
}

// RichTextMathematicalExpression 一个数学表达式
type RichTextMathematicalExpression struct {
	// Type 富文本的类型，始终为“mathematical_expression”
	Type string `json:"type"`
	// Expression LaTeX 格式的表达式
	Expression string `json:"expression"`
}

// RichTextUrl 带有链接的文本
type RichTextUrl struct {
	// Type 富文本类型，始终为“url”
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
	// URL 链接的网址
	URL string `json:"url"`
}

// RichTextEmailAddress 带有电子邮件地址的文本
type RichTextEmailAddress struct {
	// Type 富文本类型，始终为“email_address”
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
	// EmailAddress 电子邮件地址
	EmailAddress string `json:"email_address"`
}

// RichTextPhoneNumber 表示包含电话号码的富文本
type RichTextPhoneNumber struct {
	// Type 富文本类型，始终为“phone_number”
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
	// PhoneNumber 电话号码
	PhoneNumber string `json:"phone_number"`
}

// RichTextBankCardNumber 带有银行卡号的文本
type RichTextBankCardNumber struct {
	// Type 富文本类型，始终为“bank_card_number”
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
	// BankCardNumber 银行卡号
	BankCardNumber string `json:"bank_card_number"`
}

// RichTextMention 用户名的提及
type RichTextMention struct {
	// Type 富文本类型，始终“提及”；对应 JSON 协议字面量依次为 `mention`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
	// Username 用户名
	Username string `json:"username"`
}

// RichTextHashtag 一个标签
type RichTextHashtag struct {
	// Type 富文本的类型，始终为“主题标签”；对应 JSON 协议字面量依次为 `hashtag`
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
	// Hashtag 主题标签
	Hashtag string `json:"hashtag"`
}

// RichTextCashtag 现金标签
type RichTextCashtag struct {
	// Type 富文本的类型，始终为“cashtag”
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
	// Cashtag 现金标签
	Cashtag string `json:"cashtag"`
}

// RichTextBotCommand 机器人命令
type RichTextBotCommand struct {
	// Type 富文本的类型，始终为“bot_command”
	Type string `json:"type"`
	// Text 正文
	Text RichText `json:"text"`
	// BotCommand 机器人命令
	BotCommand string `json:"bot_command"`
}

// RichTextAnchor 一个锚
type RichTextAnchor struct {
	// Type 富文本的类型，始终为“anchor”
	Type string `json:"type"`
	// Name 锚的名称
	Name string `json:"name"`
}

// RichTextAnchorLink 指向锚点的链接
type RichTextAnchorLink struct {
	// Type 富文本的类型，始终为“anchor_link”
	Type string `json:"type"`
	// Text 链接文本
	Text RichText `json:"text"`
	// AnchorName 锚的名称。如果名称为空，则链接将返回到消息的顶部
	AnchorName string `json:"anchor_name"`
}

// RichTextReference 一个参考
type RichTextReference struct {
	// Type 富文本类型，始终为“引用”；对应 JSON 协议字面量依次为 `reference`
	Type string `json:"type"`
	// Text 参考文献的正文
	Text RichText `json:"text"`
	// Name 参考文献名称
	Name string `json:"name"`
}

// RichTextReferenceLink 参考链接
type RichTextReferenceLink struct {
	// Type 富文本类型，始终为“reference_link”
	Type string `json:"type"`
	// Text 链接文本
	Text RichText `json:"text"`
	// ReferenceName 参考文献名称
	ReferenceName string `json:"reference_name"`
}

// RichTextTonAddress TON 区块链中的地址
type RichTextTonAddress struct {
	// Type 富文本类型，始终为“ton_address”
	Type string `json:"type"`
	// Text 地址的文本
	Text RichText `json:"text"`
	// Address 地址
	Address string `json:"address"`
}

// RichTextButton 按钮
type RichTextButton struct {
	// Type 富文本类型，始终为“button”
	Type string `json:"type"`
	// Button 按钮
	Button RichMessageButton `json:"button"`
}

// RichMessageButton 该对象表示 RichMessage 中的一个按钮。除 text 和 style 外，必须且只能使用其中一个字段来指定按钮类型
type RichMessageButton struct {
	// Text 按钮的文本。只能包含纯文本、RichTextCustomEmoji 和 RichTextDateTime 实体
	Text RichText `json:"text"`
	// Style 可选。按钮的样式。必须是“danger”、“success”、“primary”或“link”（按钮显示为无边框的普通链接）之一。应用可能会根据样式使用特定于主题的按钮背景色和文字颜色。“link”样式仅允许用于回调按钮
	Style *string `json:"style,omitempty"`
	// URL 可选。按下按钮时要打开的 HTTP 或 tg:// URL。如果隐私设置允许，链接 tg://user?id=<user_id> 可用于通过标识符提及用户，而无需使用用户名
	URL *string `json:"url,omitempty"`
	// CallbackData 可选。按下按钮时要在回调查询中发送给机器人的数据，1-64 字节
	CallbackData *string `json:"callback_data,omitempty"`
	// WebApp 可选。用户按下按钮时将启动的 Web 应用程序的描述。Web 应用程序将能够使用 answerWebAppQuery 方法代表用户发送任意消息。仅在用户与机器人之间的私人聊天中可用。不支持代表企业帐户发送的消息
	WebApp *WebAppInfo `json:"web_app,omitempty"`
	// LoginURL 可选。用于自动授权用户的 HTTPS URL。可用作 Telegram 登录小部件的替代品。不支持临时消息
	LoginURL *LoginURL `json:"login_url,omitempty"`
	// SwitchInlineQuery 可选。如果设置，按下按钮将提示用户选择其中一个聊天，打开该聊天并在输入字段中插入机器人的用户名和指定的内联查询。可能为空，此时仅插入机器人的用户名。不支持在频道私信聊天中以及代表企业帐户发送的消息
	SwitchInlineQuery *string `json:"switch_inline_query,omitempty"`
	// SwitchInlineQueryCurrentChat 可选。如果设置，按下按钮将在当前聊天的输入字段中插入机器人的用户名和指定的内联查询。可能为空，此时仅插入机器人的用户名。不支持在频道中、频道私信聊天中以及代表企业帐户发送的消息
	SwitchInlineQueryCurrentChat *string `json:"switch_inline_query_current_chat,omitempty"`
	// SwitchInlineQueryChosenChat 可选。如果设置，按下按钮将提示用户选择指定类型的聊天之一，打开该聊天并在输入字段中插入机器人的用户名和指定的内联查询。不支持在频道私信聊天中以及代表企业帐户发送的消息
	SwitchInlineQueryChosenChat *SwitchInlineQueryChosenChat `json:"switch_inline_query_chosen_chat,omitempty"`
	// CopyText 可选。将指定文本复制到剪贴板的按钮
	CopyText *CopyTextButton `json:"copy_text,omitempty"`
	// Disabled 可选。如果设置，则按钮被禁用且不执行任何操作
	Disabled *DisabledButton `json:"disabled,omitempty"`
}

// RichBlockCaption 格式丰富的块的标题
type RichBlockCaption struct {
	// Text 块标题
	Text RichText `json:"text"`
	// Credit 可选。对应于 HTML 标签 <cite> 的块信用
	Credit *RichText `json:"credit,omitempty"`
}

// RichBlockTableCell 表中的单元格
type RichBlockTableCell struct {
	// Text 可选。单元格中的文本。如果省略，则该单元格不可见
	Text *RichText `json:"text,omitempty"`
	// IsHeader 可选。当单元格是标题单元格
	IsHeader *bool `json:"is_header,omitempty"`
	// Colspan 可选。单元格跨越的列数（如果大于 1）
	Colspan *int64 `json:"colspan,omitempty"`
	// Rowspan 可选。单元格跨越的行数（如果大于 1）
	Rowspan *int64 `json:"rowspan,omitempty"`
	// Align 水平单元格内容对齐。目前，必须是“左”、“中”或“右”之一；对应 JSON 协议字面量依次为 `left`、`center`、`right`
	Align string `json:"align"`
	// Valign 垂直单元格内容对齐。目前，必须是“顶部”、“中间”或“底部”之一；对应 JSON 协议字面量依次为 `top`、`middle`、`bottom`
	Valign string `json:"valign"`
}

// RichBlockListItem 列表中的一项
type RichBlockListItem struct {
	// Label 商品标签
	Label string `json:"label"`
	// Blocks 物品内容
	Blocks []RichBlock `json:"blocks"`
	// HasCheckbox 可选。当该项目有一个复选框
	HasCheckbox *bool `json:"has_checkbox,omitempty"`
	// IsChecked 可选。当该项目具有选中的复选框
	IsChecked *bool `json:"is_checked,omitempty"`
	// Value 可选。对于有序列表，项目标签的数值
	Value *int64 `json:"value,omitempty"`
	// Type 可选。对于有序列表，项目标签的类型；必须是以下之一：小写字母“a”、大写字母“A”、小写罗马数字“i”、大写罗马数字“I”或十进制数字“1”
	Type *string `json:"type,omitempty"`
}

// RichBlockParagraph 文本段落，对应于 HTML 标记 <p>
type RichBlockParagraph struct {
	// Type 块的类型，始终为“段落”；对应 JSON 协议字面量依次为 `paragraph`
	Type string `json:"type"`
	// Text 块的文本
	Text RichText `json:"text"`
}

// RichBlockSectionHeading 节标题，对应于 HTML 标记 <h1>、<h2>、<h3>、<h4>、<h5> 或 <h6>
type RichBlockSectionHeading struct {
	// Type 块的类型，始终为“标题”；对应 JSON 协议字面量依次为 `heading`
	Type string `json:"type"`
	// Text 块的文本
	Text RichText `json:"text"`
	// Size 文本字体的相对大小； 1-6，1最大，6最小
	Size int64 `json:"size"`
}

// RichBlockPreformatted 预格式化文本块，对应于嵌套的 HTML 标签 <pre> 和 <code>
type RichBlockPreformatted struct {
	// Type 块的类型，始终为“pre”
	Type string `json:"type"`
	// Text 块的文本
	Text RichText `json:"text"`
	// Language 可选。文本的编程语言
	Language *string `json:"language,omitempty"`
}

// RichBlockFooter 页脚，对应于 HTML 标签 <footer>
type RichBlockFooter struct {
	// Type 块的类型，始终为“页脚”；对应 JSON 协议字面量依次为 `footer`
	Type string `json:"type"`
	// Text 块的文本
	Text RichText `json:"text"`
}

// RichBlockDivider 分隔符，对应于 HTML 标签 <hr/>
type RichBlockDivider struct {
	// Type 块的类型，始终为“divider”
	Type string `json:"type"`
}

// RichBlockMathematicalExpression 具有 LaTeX 格式的数学表达式的块，对应于自定义 HTML 标记 <tg-math-block>
type RichBlockMathematicalExpression struct {
	// Type 块的类型，始终为“数学表达式”；对应 JSON 协议字面量依次为 `mathematical_expression`
	Type string `json:"type"`
	// Expression LaTeX 格式的数学表达式
	Expression string `json:"expression"`
}

// RichBlockAnchor 带有锚点的块，对应于带有属性名称的 HTML 标记 <a>
type RichBlockAnchor struct {
	// Type 块的类型，始终为“锚”；对应 JSON 协议字面量依次为 `anchor`
	Type string `json:"type"`
	// Name 锚的名称
	Name string `json:"name"`
}

// RichBlockList 块列表，对应于带有多个嵌套标签 <li> 的 HTML 标签 <ul> 或 <ol>
type RichBlockList struct {
	// Type 块的类型，始终为“列表”；对应 JSON 协议字面量依次为 `list`
	Type string `json:"type"`
	// Items 清单中的项目
	Items []RichBlockListItem `json:"items"`
}

// RichBlockBlockQuotation 块引用，对应于 HTML 标签 <blockquote>
type RichBlockBlockQuotation struct {
	// Type 块的类型，始终为“blockquote”
	Type string `json:"type"`
	// Blocks 块的内容
	Blocks []RichBlock `json:"blocks"`
	// Credit 可选。区块信用
	Credit *RichText `json:"credit,omitempty"`
}

// RichBlockExpandableBlockQuotation 可展开或折叠的块引用，对应于带有自定义属性“expandable”的 HTML 标签 <blockquote>
type RichBlockExpandableBlockQuotation struct {
	// Type 块的类型，始终为“expandable_blockquote”
	Type string `json:"type"`
	// Blocks 块的内容
	Blocks []RichBlock `json:"blocks"`
	// Credit 可选。区块信用
	Credit *RichText `json:"credit,omitempty"`
}

// RichBlockPullQuotation 带有居中文本的引用，大致对应于 HTML 标记 <aside>
type RichBlockPullQuotation struct {
	// Type 块的类型，始终“pullquote”
	Type string `json:"type"`
	// Text 块的文本
	Text RichText `json:"text"`
	// Credit 可选。区块信用
	Credit *RichText `json:"credit,omitempty"`
}

// RichBlockCollage 拼贴画，对应于自定义 HTML 标签 <tg-collage>
type RichBlockCollage struct {
	// Type 块的类型，始终为“拼贴”；对应 JSON 协议字面量依次为 `collage`
	Type string `json:"type"`
	// Blocks 拼贴画的元素
	Blocks []RichBlock `json:"blocks"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockSlideshow 幻灯片，对应于自定义 HTML 标签 <tg-slideshow>
type RichBlockSlideshow struct {
	// Type 块的类型，始终为“幻灯片”；对应 JSON 协议字面量依次为 `slideshow`
	Type string `json:"type"`
	// Blocks 幻灯片的元素
	Blocks []RichBlock `json:"blocks"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockTable 一个表格，对应于 HTML 标签<table>
type RichBlockTable struct {
	// Type 块的类型，始终为“table”
	Type string `json:"type"`
	// Cells 表格的单元格
	Cells [][]RichBlockTableCell `json:"cells"`
	// IsBordered 可选。当表格有边框
	IsBordered *bool `json:"is_bordered,omitempty"`
	// IsStriped 可选。当表格是条纹的
	IsStriped *bool `json:"is_striped,omitempty"`
	// IsCompact 可选。当表格单元格具有较小的缩进
	IsCompact *bool `json:"is_compact,omitempty"`
	// Caption 可选。表格标题
	Caption *RichText `json:"caption,omitempty"`
}

// RichBlockDetails 用于详细信息披露的可扩展块，对应于 HTML 标签 <details>
type RichBlockDetails struct {
	// Type 块的类型，始终为“详细信息”；对应 JSON 协议字面量依次为 `details`
	Type string `json:"type"`
	// Summary 始终显示块的摘要
	Summary RichText `json:"summary"`
	// Blocks 块的内容
	Blocks []RichBlock `json:"blocks"`
	// IsOpen 可选。 True，如果块的内容默认可见
	IsOpen *bool `json:"is_open,omitempty"`
}

// RichBlockMap 带有地图的块，对应于自定义 HTML 标签 <tg-map>
type RichBlockMap struct {
	// Type 块的类型，始终为“map”
	Type string `json:"type"`
	// Location 地图中心位置
	Location Location `json:"location"`
	// Zoom 地图缩放级别； 13-20日
	Zoom int64 `json:"zoom"`
	// Width 地图的预期宽度
	Width int64 `json:"width"`
	// Height 地图的预期高度
	Height int64 `json:"height"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockAnimation 带有动画的块，对应于 HTML 标签 <video>
type RichBlockAnimation struct {
	// Type 块的类型，始终为“动画”；对应 JSON 协议字面量依次为 `animation`
	Type string `json:"type"`
	// Animation 动画
	Animation Animation `json:"animation"`
	// HasSpoiler 可选。确实，如果媒体预览被剧透动画覆盖
	HasSpoiler *bool `json:"has_spoiler,omitempty"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockAudio 包含音乐文件的块，对应于 HTML 标签 <audio>
type RichBlockAudio struct {
	// Type 块的类型，始终为“音频”；对应 JSON 协议字面量依次为 `audio`
	Type string `json:"type"`
	// Audio 音频
	Audio Audio `json:"audio"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockPhoto 带有照片的块，对应于 HTML 标签 <img>
type RichBlockPhoto struct {
	// Type 块的类型，始终为“照片”；对应 JSON 协议字面量依次为 `photo`
	Type string `json:"type"`
	// Photo 照片的可用尺寸
	Photo []PhotoSize `json:"photo"`
	// HasSpoiler 可选。确实，如果媒体预览被剧透动画覆盖
	HasSpoiler *bool `json:"has_spoiler,omitempty"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockVideo 带有视频的块，对应于 HTML 标签 <video>
type RichBlockVideo struct {
	// Type 块的类型，始终为“视频”；对应 JSON 协议字面量依次为 `video`
	Type string `json:"type"`
	// Video 视频
	Video Video `json:"video"`
	// HasSpoiler 可选。确实，如果媒体预览被剧透动画覆盖
	HasSpoiler *bool `json:"has_spoiler,omitempty"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockVoiceNote 带有语音注释的块，对应于 HTML 标签 <audio>
type RichBlockVoiceNote struct {
	// Type 块的类型，始终为“voice_note”
	Type string `json:"type"`
	// VoiceNote 语音笔记
	VoiceNote Voice `json:"voice_note"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockThinking 带有“Thinking...”占位符的块，对应于自定义 HTML 标签 <tg-thinking>。该块只能在 sendRichMessageDraft 中使用，因此无法在消息中接收。有关建议在块中使用的自定义表情符号的示例，请参阅 https://t.me/adddemoji/AIActions
type RichBlockThinking struct {
	// Type 块的类型，总是“思考”；对应 JSON 协议字面量依次为 `thinking`
	Type string `json:"type"`
	// Text 块的文本。有关建议在块中使用的自定义表情符号的示例，请参阅 https://t.me/adddemoji/AIActions
	Text RichText `json:"text"`
}

// RichBlockButtons 包含一行按钮列表的块，对应于自定义 HTML 标签 <tg-button-row>
type RichBlockButtons struct {
	// Type 块的类型，始终为“buttons”
	Type string `json:"type"`
	// Buttons 按钮
	Buttons []RichMessageButton `json:"buttons"`
	// Align 可选。按钮的水平对齐方式。目前必须是“left”、“center”或“right”之一
	Align *string `json:"align,omitempty"`
}

// RichBlockDocument 带有通用文件的块，对应于自定义 HTML 标签 <tg-document>
type RichBlockDocument struct {
	// Type 块的类型，始终为“document”
	Type string `json:"type"`
	// Document 文件
	Document Document `json:"document"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockListItem 要发送的列表的一项
type InputRichBlockListItem struct {
	// Blocks 物品内容
	Blocks []InputRichBlock `json:"blocks"`
	// HasCheckbox 可选。如果该项目有复选框，则传递 True
	HasCheckbox *bool `json:"has_checkbox,omitempty"`
	// IsChecked 可选。如果该项目具有选中的复选框，则传递 True
	IsChecked *bool `json:"is_checked,omitempty"`
	// Value 可选。对于有序列表，项目标签的数值
	Value *int64 `json:"value,omitempty"`
	// Type 可选。对于有序列表，项目标签的类型；必须是以下之一：小写字母“a”、大写字母“A”、小写罗马数字“i”、大写罗马数字“I”或十进制数字“1”
	Type *string `json:"type,omitempty"`
}

// InputRichBlockParagraph 文本段落，对应于 HTML 标记 <p>
type InputRichBlockParagraph struct {
	// Type 块的类型，始终为“段落”；对应 JSON 协议字面量依次为 `paragraph`
	Type string `json:"type"`
	// Text 块的文本
	Text RichText `json:"text"`
}

// InputRichBlockSectionHeading 节标题，对应于 HTML 标记 <h1>、<h2>、<h3>、<h4>、<h5> 或 <h6>
type InputRichBlockSectionHeading struct {
	// Type 块的类型，始终为“标题”；对应 JSON 协议字面量依次为 `heading`
	Type string `json:"type"`
	// Text 块的文本
	Text RichText `json:"text"`
	// Size 文本字体的相对大小； 1-6，1最大，6最小
	Size int64 `json:"size"`
}

// InputRichBlockPreformatted 预格式化文本块，对应于嵌套的 HTML 标签 <pre> 和 <code>
type InputRichBlockPreformatted struct {
	// Type 块的类型，始终为“pre”
	Type string `json:"type"`
	// Text 块的文本
	Text RichText `json:"text"`
	// Language 可选。文本的编程语言
	Language *string `json:"language,omitempty"`
}

// InputRichBlockFooter 页脚，对应于 HTML 标签 <footer>
type InputRichBlockFooter struct {
	// Type 块的类型，始终为“页脚”；对应 JSON 协议字面量依次为 `footer`
	Type string `json:"type"`
	// Text 块的文本
	Text RichText `json:"text"`
}

// InputRichBlockDivider 分隔符，对应于 HTML 标签 <hr/>
type InputRichBlockDivider struct {
	// Type 块的类型，始终为“divider”
	Type string `json:"type"`
}

// InputRichBlockMathematicalExpression 具有 LaTeX 格式的数学表达式的块，对应于自定义 HTML 标记 <tg-math-block>
type InputRichBlockMathematicalExpression struct {
	// Type 块的类型，始终为“数学表达式”；对应 JSON 协议字面量依次为 `mathematical_expression`
	Type string `json:"type"`
	// Expression LaTeX 格式的数学表达式
	Expression string `json:"expression"`
}

// InputRichBlockAnchor 带有锚点的块，对应于带有属性名称的 HTML 标记 <a>
type InputRichBlockAnchor struct {
	// Type 块的类型，始终为“锚”；对应 JSON 协议字面量依次为 `anchor`
	Type string `json:"type"`
	// Name 锚的名称
	Name string `json:"name"`
}

// InputRichBlockList 块列表，对应于带有多个嵌套标签 <li> 的 HTML 标签 <ul> 或 <ol>
type InputRichBlockList struct {
	// Type 块的类型，始终为“列表”；对应 JSON 协议字面量依次为 `list`
	Type string `json:"type"`
	// Items 清单中的项目
	Items []InputRichBlockListItem `json:"items"`
}

// InputRichBlockBlockQuotation 块引用，对应于 HTML 标签 <blockquote>
type InputRichBlockBlockQuotation struct {
	// Type 块的类型，始终为“blockquote”
	Type string `json:"type"`
	// Blocks 块的内容
	Blocks []InputRichBlock `json:"blocks"`
	// Credit 可选。区块信用
	Credit *RichText `json:"credit,omitempty"`
}

// InputRichBlockExpandableBlockQuotation 可展开或折叠的块引用，对应于带有自定义属性“expandable”的 HTML 标签 <blockquote>
type InputRichBlockExpandableBlockQuotation struct {
	// Type 块的类型，始终为“expandable_blockquote”
	Type string `json:"type"`
	// Blocks 块的内容
	Blocks []InputRichBlock `json:"blocks"`
	// Credit 可选。区块信用
	Credit *RichText `json:"credit,omitempty"`
}

// InputRichBlockPullQuotation 带有居中文本的引用，大致对应于 HTML 标记 <aside>
type InputRichBlockPullQuotation struct {
	// Type 块的类型，始终“pullquote”
	Type string `json:"type"`
	// Text 块的文本
	Text RichText `json:"text"`
	// Credit 可选。区块信用
	Credit *RichText `json:"credit,omitempty"`
}

// InputRichBlockCollage 拼贴画，对应于自定义 HTML 标签 <tg-collage>
type InputRichBlockCollage struct {
	// Type 块的类型，始终为“拼贴”；对应 JSON 协议字面量依次为 `collage`
	Type string `json:"type"`
	// Blocks 拼贴画的元素
	Blocks []InputRichBlock `json:"blocks"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockSlideshow 幻灯片，对应于自定义 HTML 标签 <tg-slideshow>
type InputRichBlockSlideshow struct {
	// Type 块的类型，始终为“幻灯片”；对应 JSON 协议字面量依次为 `slideshow`
	Type string `json:"type"`
	// Blocks 幻灯片的元素
	Blocks []InputRichBlock `json:"blocks"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockTable 一个表格，对应于 HTML 标签<table>
type InputRichBlockTable struct {
	// Type 块的类型，始终为“table”
	Type string `json:"type"`
	// Cells 表格的单元格
	Cells [][]RichBlockTableCell `json:"cells"`
	// IsBordered 可选。如果表格有边框则传递 True
	IsBordered *bool `json:"is_bordered,omitempty"`
	// IsStriped 可选。如果表是条带化的，则传递 True
	IsStriped *bool `json:"is_striped,omitempty"`
	// IsCompact 可选。如果表格单元格必须具有较小的缩进，则传递 True
	IsCompact *bool `json:"is_compact,omitempty"`
	// Caption 可选。表格标题
	Caption *RichText `json:"caption,omitempty"`
}

// InputRichBlockDetails 用于详细信息披露的可扩展块，对应于 HTML 标签 <details>
type InputRichBlockDetails struct {
	// Type 块的类型，始终为“详细信息”；对应 JSON 协议字面量依次为 `details`
	Type string `json:"type"`
	// Summary 始终显示块的摘要
	Summary RichText `json:"summary"`
	// Blocks 块的内容
	Blocks []InputRichBlock `json:"blocks"`
	// IsOpen 可选。如果块的内容默认可见，则传递 True
	IsOpen *bool `json:"is_open,omitempty"`
}

// InputRichBlockMap 带有地图的块，对应于自定义 HTML 标签 <tg-map>。地图的宽度和高度总计不得超过 10000。宽度和高度之比不得超过 20
type InputRichBlockMap struct {
	// Type 块的类型，始终为“map”
	Type string `json:"type"`
	// Location 地图中心位置
	Location Location `json:"location"`
	// Zoom 地图缩放级别； 0-24
	Zoom int64 `json:"zoom"`
	// Width 地图宽度； 0-10000
	Width int64 `json:"width"`
	// Height 地图高度； 0-10000
	Height int64 `json:"height"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockAnimation 带有动画的块，对应于 HTML 标签 <video>
type InputRichBlockAnimation struct {
	// Type 块的类型，始终为“动画”；对应 JSON 协议字面量依次为 `animation`
	Type string `json:"type"`
	// Animation 动画。标题被忽略
	Animation InputMediaAnimation `json:"animation"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockAudio 包含音乐文件的块，对应于 HTML 标签 <audio>
type InputRichBlockAudio struct {
	// Type 块的类型，始终为“音频”；对应 JSON 协议字面量依次为 `audio`
	Type string `json:"type"`
	// Audio 音频。标题被忽略
	Audio InputMediaAudio `json:"audio"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockPhoto 带有照片的块，对应于 HTML 标签 <img>
type InputRichBlockPhoto struct {
	// Type 块的类型，始终为“照片”；对应 JSON 协议字面量依次为 `photo`
	Type string `json:"type"`
	// Photo 照片。标题被忽略
	Photo InputMediaPhoto `json:"photo"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockVideo 带有视频的块，对应于 HTML 标签 <video>
type InputRichBlockVideo struct {
	// Type 块的类型，始终为“视频”；对应 JSON 协议字面量依次为 `video`
	Type string `json:"type"`
	// Video 视频。标题被忽略
	Video InputMediaVideo `json:"video"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockVoiceNote 带有语音注释的块，对应于 HTML 标签 <audio>
type InputRichBlockVoiceNote struct {
	// Type 块的类型，始终为“voice_note”
	Type string `json:"type"`
	// VoiceNote 语音笔记。标题被忽略
	VoiceNote InputMediaVoiceNote `json:"voice_note"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockThinking 带有“Thinking...”占位符的块，对应于自定义 HTML 标签 <tg-thinking>。该块只能在 sendRichMessageDraft 中使用，因此无法在消息中接收。有关建议在块中使用的自定义表情符号的示例，请参阅 https://t.me/adddemoji/AIActions
type InputRichBlockThinking struct {
	// Type 块的类型，总是“思考”；对应 JSON 协议字面量依次为 `thinking`
	Type string `json:"type"`
	// Text 块的文本。有关建议在块中使用的自定义表情符号的示例，请参阅 https://t.me/adddemoji/AIActions
	Text RichText `json:"text"`
}

// InputRichBlockButtons 包含一行按钮列表的块，对应于自定义 HTML 标签 <tg-button-row>
type InputRichBlockButtons struct {
	// Type 块的类型，始终为“buttons”
	Type string `json:"type"`
	// Buttons 要发送的 1-8 个按钮列表
	Buttons []RichMessageButton `json:"buttons"`
	// Align 可选。按钮的水平对齐方式。目前必须是“left”、“center”或“right”之一
	Align *string `json:"align,omitempty"`
}

// InputRichBlockDocument 带有通用文件的块，对应于自定义 HTML 标签 <tg-document>
type InputRichBlockDocument struct {
	// Type 块的类型，始终为“document”
	Type string `json:"type"`
	// Document 文件。标题被忽略
	Document InputMediaDocument `json:"document"`
	// Caption 可选。块的标题
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InlineQueryResultsButton 该对象代表一个在内联查询结果上方显示的按钮。您必须仅使用可选字段之一
type InlineQueryResultsButton struct {
	// Text 按钮上的标签文本
	Text string `json:"text"`
	// WebApp 可选。用户按下按钮时将启动的 Web 应用程序的描述。 Web 应用程序将能够使用 Web 应用程序内部的 switchInlineQuery 方法切换回内联模式
	WebApp *WebAppInfo `json:"web_app,omitempty"`
	// StartParameter 可选。当用户按下按钮时发送到机器人的 /start 消息的深层链接参数。 1-64 个字符，仅允许使用 A-Z、a-z、0-9、_ 和 -。示例：发送 YouTube 视频的内​​联机器人可以要求用户将机器人连接到其 YouTube 帐户，以相应地调整搜索结果。为此，它会在结果上方甚至在显示任何结果之前显示“连接您的 YouTube 帐户”按钮。用户按下按钮，切换到与机器人的私人聊天，并在此过程中传递一个启动参数，指示机器人返回 OAuth 链接。完成后，机器人可以提供 switch_inline 按钮，以便用户可以轻松返回到他们想要使用机器人内联功能的聊天
	StartParameter *string `json:"start_parameter,omitempty"`
}

// InlineQueryResultGif 表示动画 GIF 文件的链接。默认情况下，用户将发送带有可选标题的动画 GIF 文件。或者，您可以使用 input_message_content 发送包含指定内容而不是动画的消息
type InlineQueryResultGif struct {
	// Type 结果类型，必须是gif
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// GifURL GIF 文件的有效 URL
	GifURL string `json:"gif_url"`
	// GifWidth 可选。 GIF 的宽度
	GifWidth *int64 `json:"gif_width,omitempty"`
	// GifHeight 可选。 GIF 的高度
	GifHeight *int64 `json:"gif_height,omitempty"`
	// GifDuration 可选。 GIF 的持续时间（以秒为单位）
	GifDuration *int64 `json:"gif_duration,omitempty"`
	// ThumbnailURL 结果的静态（JPEG 或 GIF）或动画（MPEG4）缩略图的 URL
	ThumbnailURL string `json:"thumbnail_url"`
	// ThumbnailMimeType 可选。缩略图的 MIME 类型必须是“image/jpeg”、“image/gif”或“video/mp4”之一。默认为“image/jpeg”
	ThumbnailMimeType *string `json:"thumbnail_mime_type,omitempty"`
	// Title 可选。结果的标题
	Title *string `json:"title,omitempty"`
	// Caption 可选。待发送GIF文件的标题，实体解析后0-1024个字符
	Caption *string `json:"caption,omitempty"`
	// ParseMode 可选。解析标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities *[]MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是 GIF 动画
	InputMessageContent *InputMessageContent `json:"input_message_content,omitempty"`
}

// InlineQueryResultMpeg4Gif 表示视频动画（无声 H.264/MPEG-4 AVC 视频）的链接。默认情况下，用户将发送带有可选标题的动画 MPEG-4 文件。或者，您可以使用 input_message_content 发送包含指定内容而不是动画的消息
type InlineQueryResultMpeg4Gif struct {
	// Type 结果类型，必须是mpeg4_gif
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// Mpeg4URL MPEG4 文件的有效 URL
	Mpeg4URL string `json:"mpeg4_url"`
	// Mpeg4Width 可选。视频宽度
	Mpeg4Width *int64 `json:"mpeg4_width,omitempty"`
	// Mpeg4Height 可选。视频高度
	Mpeg4Height *int64 `json:"mpeg4_height,omitempty"`
	// Mpeg4Duration 可选。视频时长（以秒为单位）
	Mpeg4Duration *int64 `json:"mpeg4_duration,omitempty"`
	// ThumbnailURL 结果的静态（JPEG 或 GIF）或动画（MPEG4）缩略图的 URL
	ThumbnailURL string `json:"thumbnail_url"`
	// ThumbnailMimeType 可选。缩略图的 MIME 类型必须是“image/jpeg”、“image/gif”或“video/mp4”之一。默认为“image/jpeg”
	ThumbnailMimeType *string `json:"thumbnail_mime_type,omitempty"`
	// Title 可选。结果的标题
	Title *string `json:"title,omitempty"`
	// Caption 可选。待发送的MPEG-4文件的标题，实体解析后0-1024个字符
	Caption *string `json:"caption,omitempty"`
	// ParseMode 可选。解析标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities *[]MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是视频动画
	InputMessageContent *InputMessageContent `json:"input_message_content,omitempty"`
}

// InlineQueryResultCachedGif 表示存储在 Telegram 服务器上的动画 GIF 文件的链接。默认情况下，用户将发送带有可选标题的动画 GIF 文件。或者，您可以使用 input_message_content 发送具有指定内容而不是动画的消息
type InlineQueryResultCachedGif struct {
	// Type 结果类型，必须是gif
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// GifFileID GIF 文件的有效文件标识符
	GifFileID string `json:"gif_file_id"`
	// Title 可选。结果的标题
	Title *string `json:"title,omitempty"`
	// Caption 可选。待发送GIF文件的标题，实体解析后0-1024个字符
	Caption *string `json:"caption,omitempty"`
	// ParseMode 可选。解析标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities *[]MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是 GIF 动画
	InputMessageContent *InputMessageContent `json:"input_message_content,omitempty"`
}

// InlineQueryResultCachedMpeg4Gif 表示存储在 Telegram 服务器上的视频动画（无声 H.264/MPEG-4 AVC 视频）的链接。默认情况下，用户将发送带有可选标题的动画 MPEG-4 文件。或者，您可以使用 input_message_content 发送包含指定内容而不是动画的消息
type InlineQueryResultCachedMpeg4Gif struct {
	// Type 结果类型，必须是mpeg4_gif
	Type string `json:"type"`
	// ID 该结果的唯一标识符，1-64 字节
	ID string `json:"id"`
	// Mpeg4FileID MPEG4 文件的有效文件标识符
	Mpeg4FileID string `json:"mpeg4_file_id"`
	// Title 可选。结果的标题
	Title *string `json:"title,omitempty"`
	// Caption 可选。待发送的MPEG-4文件的标题，实体解析后0-1024个字符
	Caption *string `json:"caption,omitempty"`
	// ParseMode 可选。解析标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替parse_mode
	CaptionEntities *[]MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在消息媒体上方，则传递 True
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup 可选。内联键盘附加到消息
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent 可选。要发送的消息内容而不是视频动画
	InputMessageContent *InputMessageContent `json:"input_message_content,omitempty"`
}

// InputRichMessageContent 表示作为内联查询结果发送的丰富消息的内容
type InputRichMessageContent struct {
	// RichMessage 要发送的消息
	RichMessage InputRichMessage `json:"rich_message"`
}

// InputWidgetMessageContent 表示作为内联查询结果发送的带有 HTML 小组件的消息内容。目前在生产环境中无法在内联查询的响应中发送小组件
type InputWidgetMessageContent struct {
	// HTML 小组件的 HTML 代码，1-32768 字节。使用 zlib 最高压缩级别压缩后不得超过 4096 字节
	HTML string `json:"html"`
	// Width 可选。小组件的宽度（逻辑像素）；如果小组件必须占满消息气泡的整个宽度则省略。应用会将宽度限制在 200 到消息气泡最大宽度之间
	Width *int64 `json:"width,omitempty"`
	// Height 可选。小组件的高度（逻辑像素）；如果小组件的高度不固定则省略。应用会将高度限制在 50-600 之间
	Height *int64 `json:"height,omitempty"`
	// PublicData 可选。小组件的公共数据，0-1024 字节，在显示该小组件的任何地方都可用。如果小组件是共享的，则所有带有它的消息具有相同的公共数据
	PublicData *string `json:"public_data,omitempty"`
	// ChatData 可选。小组件中特定于该消息的数据，0-1024 字节
	ChatData *string `json:"chat_data,omitempty"`
	// Caption 可选。小组件标题，实体解析后 0-1024 个字符
	Caption *string `json:"caption,omitempty"`
	// ParseMode 可选。解析小组件标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替 parse_mode
	CaptionEntities *[]MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在小组件上方，则传递 True
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// AllowQueries 可选。传递 True 以允许小组件向机器人发送查询
	AllowQueries *bool `json:"allow_queries,omitempty"`
	// IsShared 可选。传递 True 以创建共享小组件。由该结果发送的每条消息都会创建一个独立的共享小组件，其标识符仅会在来自该小组件的查询的 widget_id 字段中提供给机器人。要在内联查询的响应中发送已有的共享小组件，请改用 InputSharedWidgetMessageContent
	IsShared *bool `json:"is_shared,omitempty"`
}

// InputSharedWidgetMessageContent 表示作为内联查询结果发送的带有共享小组件的消息内容。目前在生产环境中无法在内联查询的响应中发送小组件
type InputSharedWidgetMessageContent struct {
	// WidgetID 机器人创建的共享小组件的唯一标识符
	WidgetID string `json:"widget_id"`
	// ChatData 可选。小组件中特定于该消息的数据，0-1024 字节
	ChatData *string `json:"chat_data,omitempty"`
	// Caption 可选。小组件标题，实体解析后 0-1024 个字符
	Caption *string `json:"caption,omitempty"`
	// ParseMode 可选。解析小组件标题中实体的模式。有关更多详细信息，请参阅格式选项
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities 可选。标题中出现的特殊实体列表，可以指定它来代替 parse_mode
	CaptionEntities *[]MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia 可选。如果标题必须显示在小组件上方，则传递 True
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
}

// RefundedPayment 该对象包含有关退款的基本信息
type RefundedPayment struct {
	// Currency 三字母 ISO 4217 货币代码，或用于 Telegram Stars 付款的“XTR”。目前，始终为“XTR”
	Currency string `json:"currency"`
	// TotalAmount 退款总价以货币的最小单位表示（整数，非浮点/双精度）。例如，对于 1.45 美元的价格，total_amount = 145。请参阅currency.json 中的 exp 参数，它显示每种货币小数点后的位数（大多数货币为 2）
	TotalAmount int64 `json:"total_amount"`
	// InvoicePayload 机器人指定的发票有效负载
	InvoicePayload string `json:"invoice_payload"`
	// TelegramPaymentChargeID 电报付款标识符
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	// ProviderPaymentChargeID 可选。提供商付款标识符
	ProviderPaymentChargeID *string `json:"provider_payment_charge_id,omitempty"`
}

// PaidMediaPurchased 该对象包含有关付费媒体购买的信息
type PaidMediaPurchased struct {
	// From 购买媒体的用户
	From User `json:"from"`
	// PaidMediaPayload 机器人指定的付费媒体负载
	PaidMediaPayload string `json:"paid_media_payload"`
}

// RevenueWithdrawalStatePending 提款正在进行中
type RevenueWithdrawalStatePending struct {
	// Type 状态类型，始终“待处理”；对应 JSON 协议字面量依次为 `pending`
	Type string `json:"type"`
}

// RevenueWithdrawalStateSucceeded 提现成功了
type RevenueWithdrawalStateSucceeded struct {
	// Type 状态类型，总是“成功”；对应 JSON 协议字面量依次为 `succeeded`
	Type string `json:"type"`
	// Date Unix 时间提款完成日期
	Date int64 `json:"date"`
	// URL 可用于查看交易详细信息的 HTTPS URL
	URL string `json:"url"`
}

// RevenueWithdrawalStateFailed 提现失败，交易被退款
type RevenueWithdrawalStateFailed struct {
	// Type 状态类型，总是“失败”；对应 JSON 协议字面量依次为 `failed`
	Type string `json:"type"`
}

// AffiliateInfo 包含有关通过此交易收到佣金的联营公司的信息
type AffiliateInfo struct {
	// AffiliateUser 可选。收到联属佣金的机器人或用户（如果机器人或用户收到了佣金）
	AffiliateUser *User `json:"affiliate_user,omitempty"`
	// AffiliateChat 可选。如果聊天收到联属佣金，则聊天收到联属佣金
	AffiliateChat *Chat `json:"affiliate_chat,omitempty"`
	// CommissionPerMille 机器人从推荐用户处每收到 1000 个 Telegram 星星，关联公司收到的 Telegram 星星数量
	CommissionPerMille int64 `json:"commission_per_mille"`
	// Amount 关联公司从交易中收到的 Telegram Stars 的整数金额，四舍五入到 0；退款可能为负数
	Amount int64 `json:"amount"`
	// NanostarAmount 可选。关联公司收到的 Telegram Stars 1/1000000000 股数量；从-999999999 到 999999999；退款可能为负数
	NanostarAmount *int64 `json:"nanostar_amount,omitempty"`
}

// TransactionPartnerUser 描述与用户的交易
type TransactionPartnerUser struct {
	// Type 交易伙伴的类型，始终为“用户”；对应 JSON 协议字面量依次为 `user`
	Type string `json:"type"`
	// TransactionType 交易类型，目前为“invoice_ payment”（通过发票付款）、“paid_media_ payment”（付费媒体付款）、“gift_purchase”（机器人发送的礼物）、“premium_purchase”（机器人赠送的 Telegram Premium 订阅）、“business_account_transfer”（从托管企业帐户直接转账）之一；对应 JSON 协议字面量依次为 `invoice_payment`、`paid_media_payment`
	TransactionType string `json:"transaction_type"`
	// User 有关用户的信息
	User User `json:"user"`
	// Affiliate 可选。有关通过此交易获得佣金的联营公司的信息。仅适用于“invoice_ payment”和“paid_media_ payment”交易；对应 JSON 协议字面量依次为 `invoice_payment`、`paid_media_payment`
	Affiliate *AffiliateInfo `json:"affiliate,omitempty"`
	// InvoicePayload 可选。机器人指定的发票有效负载。仅适用于“invoice_ payment”交易；对应 JSON 协议字面量依次为 `invoice_payment`
	InvoicePayload *string `json:"invoice_payload,omitempty"`
	// SubscriptionPeriod 可选。付费订阅的持续时间。仅适用于“invoice_ payment”交易；对应 JSON 协议字面量依次为 `invoice_payment`
	SubscriptionPeriod *int64 `json:"subscription_period,omitempty"`
	// PaidMedia 可选。用户购买的付费媒体信息；仅适用于“paid_media_ payment”交易；对应 JSON 协议字面量依次为 `paid_media_payment`
	PaidMedia *[]PaidMedia `json:"paid_media,omitempty"`
	// PaidMediaPayload 可选。机器人指定的付费媒体负载。仅适用于“paid_media_ payment”交易；对应 JSON 协议字面量依次为 `paid_media_payment`
	PaidMediaPayload *string `json:"paid_media_payload,omitempty"`
	// Gift 可选。机器人发送给用户的礼物；仅适用于“gift_purchase”交易
	Gift *Gift `json:"gift,omitempty"`
	// PremiumSubscriptionDuration 可选。赠送的 Telegram Premium 订阅的有效月数；仅适用于“premium_purchase”交易
	PremiumSubscriptionDuration *int64 `json:"premium_subscription_duration,omitempty"`
}

// TransactionPartnerChat 描述通过聊天进行的交易
type TransactionPartnerChat struct {
	// Type 交易伙伴类型，始终“聊天”；对应 JSON 协议字面量依次为 `chat`
	Type string `json:"type"`
	// Chat 有关聊天的信息
	Chat Chat `json:"chat"`
	// Gift 可选。机器人发送到聊天室的礼物
	Gift *Gift `json:"gift,omitempty"`
}

// TransactionPartnerAffiliateProgram 描述发放通过此交易收到的联属佣金的联属计划
type TransactionPartnerAffiliateProgram struct {
	// Type 交易伙伴的类型，始终为“affiliate_program”
	Type string `json:"type"`
	// SponsorUser 可选。有关赞助联属网络营销计划的机器人的信息
	SponsorUser *User `json:"sponsor_user,omitempty"`
	// CommissionPerMille 联盟计划赞助商从推荐用户处收到的每 1000 个 Telegram Stars 中，机器人收到的 Telegram Stars 数量
	CommissionPerMille int64 `json:"commission_per_mille"`
}

// TransactionPartnerFragment 描述使用 Fragment 的取款交易
type TransactionPartnerFragment struct {
	// Type 交易伙伴的类型，始终为“碎片”；对应 JSON 协议字面量依次为 `fragment`
	Type string `json:"type"`
	// WithdrawalState 可选。交易状态（如果交易正在传出）
	WithdrawalState *RevenueWithdrawalState `json:"withdrawal_state,omitempty"`
}

// TransactionPartnerTelegramAds 描述 Telegram 广告平台的提款交易
type TransactionPartnerTelegramAds struct {
	// Type 交易伙伴的类型，始终为“telegram_ads”
	Type string `json:"type"`
}

// TransactionPartnerTelegramApi 描述付费广播的支付交易
type TransactionPartnerTelegramApi struct {
	// Type 交易伙伴的类型，始终为“telegram_api”
	Type string `json:"type"`
	// RequestCount 超出常规限制并因此计费的成功请求数
	RequestCount int64 `json:"request_count"`
}

// TransactionPartnerOther 描述与未知来源或收件人的交易
type TransactionPartnerOther struct {
	// Type 交易伙伴的类型，始终为“其他”；对应 JSON 协议字面量依次为 `other`
	Type string `json:"type"`
}

// StarTransaction 描述 Telegram Star 交易。请注意，如果买家在此交易后向获得 Stars 的支付提供商（例如 Apple、Google）发起退款，则退款的 Stars 将从机器人余额中扣除。这超出了 Telegram 的控制范围
type StarTransaction struct {
	// ID 交易的唯一标识符。与退款交易的原始交易标识符一致。与 SuccessPayment.telegram_ payment_charge_id 一致，表示用户成功收到付款
	ID string `json:"id"`
	// Amount 交易转移的 Telegram Stars 的整数数量
	Amount int64 `json:"amount"`
	// NanostarAmount 可选。本次交易转让的Telegram Stars 1/1000000000股数量；从 0 到 999999999
	NanostarAmount *int64 `json:"nanostar_amount,omitempty"`
	// Date 交易创建日期（Unix 时间）
	Date int64 `json:"date"`
	// Source 可选。传入交易的来源（例如，用户购买商品或服务、Fragment 退款失败的提款）。仅适用于传入交易
	Source *TransactionPartner `json:"source,omitempty"`
	// Receiver 可选。传出交易的接收者（例如，购买退款的用户、提款的 Fragment）。仅适用于传出交易
	Receiver *TransactionPartner `json:"receiver,omitempty"`
}

// StarTransactions 包含 Telegram Star 交易列表
type StarTransactions struct {
	// Transactions 交易清单
	Transactions []StarTransaction `json:"transactions"`
}

// PassportElementErrorTranslationFile 表示构成文档翻译的文件之一存在问题。当文件更改时，错误被视为已解决
type PassportElementErrorTranslationFile struct {
	// Source 错误来源，必须是translation_file
	Source string `json:"source"`
	// Type 有问题的用户 Telegram Passport 的元素类型，“passport”、“driver_license”、“identity_card”、“internal_passport”、“utility_bill”、“bank_statement”、“rental_agreement”、“passport_registration”、“temporary_registration”之一
	Type string `json:"type"`
	// FileHash Base64 编码的文件哈希
	FileHash string `json:"file_hash"`
	// Message 错误信息
	Message string `json:"message"`
}

// PassportElementErrorTranslationFiles 表示文档的翻译版本存在问题。当包含文档翻译的文件发生更改时，该错误被视为已解决
type PassportElementErrorTranslationFiles struct {
	// Source 错误来源，必须是translation_files
	Source string `json:"source"`
	// Type 有问题的用户 Telegram Passport 的元素类型，“passport”、“driver_license”、“identity_card”、“internal_passport”、“utility_bill”、“bank_statement”、“rental_agreement”、“passport_registration”、“temporary_registration”之一
	Type string `json:"type"`
	// FileHashes Base64 编码的文件哈希值列表
	FileHashes []string `json:"file_hashes"`
	// Message 错误信息
	Message string `json:"message"`
}

// PassportElementErrorUnspecified 代表未指定位置的问题。当添加新数据时，该错误被视为已解决
type PassportElementErrorUnspecified struct {
	// Source 错误源，必须未指定
	Source string `json:"source"`
	// Type 有问题的用户 Telegram Passport 的元素类型
	Type string `json:"type"`
	// ElementHash Base64 编码的元素哈希
	ElementHash string `json:"element_hash"`
	// Message 错误信息
	Message string `json:"message"`
}

// CommunityChatRemoved 表示聊天已从社区移除的服务消息
type CommunityChatRemoved struct {
}

// ForumTopicClosed 表示聊天中话题已关闭的服务消息
type ForumTopicClosed struct {
}

// ForumTopicReopened 表示聊天中话题已重新打开的服务消息
type ForumTopicReopened struct {
}

// GeneralForumTopicHidden 表示聊天中常规论坛话题已隐藏的服务消息
type GeneralForumTopicHidden struct {
}

// GeneralForumTopicUnhidden 表示聊天中常规论坛话题已取消隐藏的服务消息
type GeneralForumTopicUnhidden struct {
}

func isNilValue(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}

type unionVariant struct {
	discriminator string
	prototype     any
}

type unionSpec struct {
	name     string
	field    string
	variants []unionVariant
}

func (spec unionSpec) decode(data []byte) (any, error) {
	object, err := decodeJSONObject(data, spec.name)
	if err != nil {
		return nil, err
	}
	if spec.field == "" {
		return nil, fmt.Errorf("tgbotapi: %s requires shape-based decoding", spec.name)
	}
	rawDiscriminator, exists := object[spec.field]
	if !exists {
		return nil, fmt.Errorf("tgbotapi: %s is missing discriminator %q", spec.name, spec.field)
	}
	var discriminator string
	if err := json.Unmarshal(rawDiscriminator, &discriminator); err != nil || discriminator == "" {
		return nil, fmt.Errorf("tgbotapi: %s has invalid discriminator %q", spec.name, spec.field)
	}

	var selected *unionVariant
	for index := range spec.variants {
		variant := &spec.variants[index]
		if variant.discriminator != discriminator {
			continue
		}
		if selected != nil {
			return nil, fmt.Errorf("tgbotapi: %s discriminator %q is ambiguous", spec.name, discriminator)
		}
		selected = variant
	}
	if selected == nil {
		return nil, fmt.Errorf("tgbotapi: %s has unknown %s %q", spec.name, spec.field, discriminator)
	}
	return unmarshalUnionVariant(data, selected.prototype)
}

func (spec unionSpec) marshal(value any) ([]byte, error) {
	if isNilValue(value) {
		return nil, fmt.Errorf("tgbotapi: %s Value is nil", spec.name)
	}
	variant, ok := spec.variantFor(value)
	if !ok {
		return nil, fmt.Errorf("tgbotapi: %s cannot marshal variant %T", spec.name, value)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("tgbotapi: marshal %s: %w", spec.name, err)
	}
	if spec.field == "" {
		return encoded, nil
	}
	object, err := decodeJSONObject(encoded, spec.name)
	if err != nil {
		return nil, err
	}
	rawDiscriminator, exists := object[spec.field]
	if exists {
		var actual string
		if err := json.Unmarshal(rawDiscriminator, &actual); err != nil || (variant.discriminator != "" && actual != variant.discriminator) {
			return nil, fmt.Errorf("tgbotapi: %s variant %T has invalid %s", spec.name, value, spec.field)
		}
	} else if variant.discriminator != "" {
		discriminator, err := json.Marshal(variant.discriminator)
		if err != nil {
			return nil, err
		}
		object[spec.field] = discriminator
	}
	return json.Marshal(object)
}

func (spec unionSpec) variantFor(value any) (unionVariant, bool) {
	actual := reflect.TypeOf(value)
	for _, variant := range spec.variants {
		expected := reflect.TypeOf(variant.prototype)
		if actual == expected || (expected.Kind() == reflect.Ptr && actual == expected.Elem()) {
			return variant, true
		}
	}
	return unionVariant{}, false
}

func decodeJSONObject(data []byte, name string) (map[string]json.RawMessage, error) {
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return nil, fmt.Errorf("tgbotapi: %s must be a JSON object", name)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return nil, fmt.Errorf("tgbotapi: decode %s object: %w", name, err)
	}
	return object, nil
}

func unmarshalUnionVariant(data []byte, prototype any) (any, error) {
	typeOfPrototype := reflect.TypeOf(prototype)
	if typeOfPrototype.Kind() != reflect.Ptr || typeOfPrototype.Elem().Kind() != reflect.Struct {
		return nil, fmt.Errorf("tgbotapi: invalid union prototype %T", prototype)
	}
	value := reflect.New(typeOfPrototype.Elem()).Interface()
	if err := json.Unmarshal(data, value); err != nil {
		return nil, err
	}
	return value, nil
}

func decodeShape(data []byte, spec unionSpec, selector func(map[string]json.RawMessage) (any, error)) (any, error) {
	object, err := decodeJSONObject(data, spec.name)
	if err != nil {
		return nil, err
	}
	prototype, err := selector(object)
	if err != nil {
		return nil, err
	}
	if _, ok := spec.variantFor(prototype); !ok {
		return nil, fmt.Errorf("tgbotapi: %s selected unsupported variant %T", spec.name, prototype)
	}
	return unmarshalUnionVariant(data, prototype)
}

func hasField(object map[string]json.RawMessage, name string) bool {
	_, exists := object[name]
	return exists
}

func hasJSONFieldOfType[T any](object map[string]json.RawMessage, name string) bool {
	raw, exists := object[name]
	if !exists || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return false
	}
	var value T
	return json.Unmarshal(raw, &value) == nil
}

func hasTrueField(object map[string]json.RawMessage, name string) bool {
	raw, exists := object[name]
	if !exists {
		return false
	}
	var value bool
	return json.Unmarshal(raw, &value) == nil && value
}

func decodeStringField(object map[string]json.RawMessage, name, union string) (string, error) {
	raw, exists := object[name]
	if !exists {
		return "", fmt.Errorf("tgbotapi: %s is missing discriminator %q", union, name)
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil || value == "" {
		return "", fmt.Errorf("tgbotapi: %s has invalid discriminator %q", union, name)
	}
	return value, nil
}

var maybeInaccessibleMessageSpec = unionSpec{name: "MaybeInaccessibleMessage", variants: []unionVariant{
	{"", &Message{}},
	{"", &InaccessibleMessage{}},
}}

var messageOriginSpec = unionSpec{name: "MessageOrigin", field: "type", variants: []unionVariant{
	{"user", &MessageOriginUser{}},
	{"hidden_user", &MessageOriginHiddenUser{}},
	{"chat", &MessageOriginChat{}},
	{"channel", &MessageOriginChannel{}},
}}

var paidMediaSpec = unionSpec{name: "PaidMedia", field: "type", variants: []unionVariant{
	{"live_photo", &PaidMediaLivePhoto{}},
	{"photo", &PaidMediaPhoto{}},
	{"preview", &PaidMediaPreview{}},
	{"video", &PaidMediaVideo{}},
}}

var inputPollMediaSpec = unionSpec{name: "InputPollMedia", field: "type", variants: []unionVariant{
	{"animation", &InputMediaAnimation{}},
	{"audio", &InputMediaAudio{}},
	{"document", &InputMediaDocument{}},
	{"live_photo", &InputMediaLivePhoto{}},
	{"location", &InputMediaLocation{}},
	{"photo", &InputMediaPhoto{}},
	{"venue", &InputMediaVenue{}},
	{"video", &InputMediaVideo{}},
}}

var inputPollOptionMediaSpec = unionSpec{name: "InputPollOptionMedia", field: "type", variants: []unionVariant{
	{"animation", &InputMediaAnimation{}},
	{"link", &InputMediaLink{}},
	{"live_photo", &InputMediaLivePhoto{}},
	{"location", &InputMediaLocation{}},
	{"photo", &InputMediaPhoto{}},
	{"sticker", &InputMediaSticker{}},
	{"venue", &InputMediaVenue{}},
	{"video", &InputMediaVideo{}},
}}

var backgroundFillSpec = unionSpec{name: "BackgroundFill", field: "type", variants: []unionVariant{
	{"solid", &BackgroundFillSolid{}},
	{"gradient", &BackgroundFillGradient{}},
	{"freeform_gradient", &BackgroundFillFreeformGradient{}},
}}

var backgroundTypeSpec = unionSpec{name: "BackgroundType", field: "type", variants: []unionVariant{
	{"fill", &BackgroundTypeFill{}},
	{"wallpaper", &BackgroundTypeWallpaper{}},
	{"pattern", &BackgroundTypePattern{}},
	{"chat_theme", &BackgroundTypeChatTheme{}},
}}

var chatMemberSpec = unionSpec{name: "ChatMember", field: "status", variants: []unionVariant{
	{"creator", &ChatMemberOwner{}},
	{"administrator", &ChatMemberAdministrator{}},
	{"member", &ChatMemberMember{}},
	{"restricted", &ChatMemberRestricted{}},
	{"left", &ChatMemberLeft{}},
	{"kicked", &ChatMemberBanned{}},
}}

var storyAreaTypeSpec = unionSpec{name: "StoryAreaType", field: "type", variants: []unionVariant{
	{"location", &StoryAreaTypeLocation{}},
	{"suggested_reaction", &StoryAreaTypeSuggestedReaction{}},
	{"link", &StoryAreaTypeLink{}},
	{"weather", &StoryAreaTypeWeather{}},
	{"unique_gift", &StoryAreaTypeUniqueGift{}},
}}

var reactionTypeSpec = unionSpec{name: "ReactionType", field: "type", variants: []unionVariant{
	{"emoji", &ReactionTypeEmoji{}},
	{"custom_emoji", &ReactionTypeCustomEmoji{}},
	{"paid", &ReactionTypePaid{}},
}}

var ownedGiftSpec = unionSpec{name: "OwnedGift", field: "type", variants: []unionVariant{
	{"regular", &OwnedGiftRegular{}},
	{"unique", &OwnedGiftUnique{}},
}}

var botCommandScopeSpec = unionSpec{name: "BotCommandScope", field: "type", variants: []unionVariant{
	{"default", &BotCommandScopeDefault{}},
	{"all_private_chats", &BotCommandScopeAllPrivateChats{}},
	{"all_group_chats", &BotCommandScopeAllGroupChats{}},
	{"all_chat_administrators", &BotCommandScopeAllChatAdministrators{}},
	{"chat", &BotCommandScopeChat{}},
	{"chat_administrators", &BotCommandScopeChatAdministrators{}},
	{"chat_member", &BotCommandScopeChatMember{}},
}}

var menuButtonSpec = unionSpec{name: "MenuButton", field: "type", variants: []unionVariant{
	{"commands", &MenuButtonCommands{}},
	{"web_app", &MenuButtonWebApp{}},
	{"default", &MenuButtonDefault{}},
}}

var chatBoostSourceSpec = unionSpec{name: "ChatBoostSource", field: "source", variants: []unionVariant{
	{"premium", &ChatBoostSourcePremium{}},
	{"gift_code", &ChatBoostSourceGiftCode{}},
	{"giveaway", &ChatBoostSourceGiveaway{}},
}}

var inputMediaSpec = unionSpec{name: "InputMedia", field: "type", variants: []unionVariant{
	{"animation", &InputMediaAnimation{}},
	{"audio", &InputMediaAudio{}},
	{"document", &InputMediaDocument{}},
	{"live_photo", &InputMediaLivePhoto{}},
	{"photo", &InputMediaPhoto{}},
	{"video", &InputMediaVideo{}},
}}

var inputPaidMediaSpec = unionSpec{name: "InputPaidMedia", field: "type", variants: []unionVariant{
	{"live_photo", &InputPaidMediaLivePhoto{}},
	{"photo", &InputPaidMediaPhoto{}},
	{"video", &InputPaidMediaVideo{}},
}}

var inputProfilePhotoSpec = unionSpec{name: "InputProfilePhoto", field: "type", variants: []unionVariant{
	{"static", &InputProfilePhotoStatic{}},
	{"animated", &InputProfilePhotoAnimated{}},
}}

var inputStoryContentSpec = unionSpec{name: "InputStoryContent", field: "type", variants: []unionVariant{
	{"photo", &InputStoryContentPhoto{}},
	{"video", &InputStoryContentVideo{}},
}}

var richTextSpec = unionSpec{name: "RichText", field: "type", variants: []unionVariant{
	{"bold", &RichTextBold{}},
	{"italic", &RichTextItalic{}},
	{"underline", &RichTextUnderline{}},
	{"strikethrough", &RichTextStrikethrough{}},
	{"spoiler", &RichTextSpoiler{}},
	{"date_time", &RichTextDateTime{}},
	{"text_mention", &RichTextTextMention{}},
	{"subscript", &RichTextSubscript{}},
	{"superscript", &RichTextSuperscript{}},
	{"marked", &RichTextMarked{}},
	{"code", &RichTextCode{}},
	{"custom_emoji", &RichTextCustomEmoji{}},
	{"mathematical_expression", &RichTextMathematicalExpression{}},
	{"url", &RichTextUrl{}},
	{"email_address", &RichTextEmailAddress{}},
	{"phone_number", &RichTextPhoneNumber{}},
	{"bank_card_number", &RichTextBankCardNumber{}},
	{"ton_address", &RichTextTonAddress{}},
	{"mention", &RichTextMention{}},
	{"hashtag", &RichTextHashtag{}},
	{"cashtag", &RichTextCashtag{}},
	{"bot_command", &RichTextBotCommand{}},
	{"button", &RichTextButton{}},
	{"anchor", &RichTextAnchor{}},
	{"anchor_link", &RichTextAnchorLink{}},
	{"reference", &RichTextReference{}},
	{"reference_link", &RichTextReferenceLink{}},
}}

var richBlockSpec = unionSpec{name: "RichBlock", field: "type", variants: []unionVariant{
	{"paragraph", &RichBlockParagraph{}},
	{"heading", &RichBlockSectionHeading{}},
	{"pre", &RichBlockPreformatted{}},
	{"footer", &RichBlockFooter{}},
	{"divider", &RichBlockDivider{}},
	{"mathematical_expression", &RichBlockMathematicalExpression{}},
	{"anchor", &RichBlockAnchor{}},
	{"list", &RichBlockList{}},
	{"blockquote", &RichBlockBlockQuotation{}},
	{"expandable_blockquote", &RichBlockExpandableBlockQuotation{}},
	{"pullquote", &RichBlockPullQuotation{}},
	{"collage", &RichBlockCollage{}},
	{"slideshow", &RichBlockSlideshow{}},
	{"table", &RichBlockTable{}},
	{"details", &RichBlockDetails{}},
	{"map", &RichBlockMap{}},
	{"buttons", &RichBlockButtons{}},
	{"animation", &RichBlockAnimation{}},
	{"audio", &RichBlockAudio{}},
	{"document", &RichBlockDocument{}},
	{"photo", &RichBlockPhoto{}},
	{"video", &RichBlockVideo{}},
	{"voice_note", &RichBlockVoiceNote{}},
	{"thinking", &RichBlockThinking{}},
}}

var inputRichBlockSpec = unionSpec{name: "InputRichBlock", field: "type", variants: []unionVariant{
	{"paragraph", &InputRichBlockParagraph{}},
	{"heading", &InputRichBlockSectionHeading{}},
	{"pre", &InputRichBlockPreformatted{}},
	{"footer", &InputRichBlockFooter{}},
	{"divider", &InputRichBlockDivider{}},
	{"mathematical_expression", &InputRichBlockMathematicalExpression{}},
	{"anchor", &InputRichBlockAnchor{}},
	{"list", &InputRichBlockList{}},
	{"blockquote", &InputRichBlockBlockQuotation{}},
	{"expandable_blockquote", &InputRichBlockExpandableBlockQuotation{}},
	{"pullquote", &InputRichBlockPullQuotation{}},
	{"collage", &InputRichBlockCollage{}},
	{"slideshow", &InputRichBlockSlideshow{}},
	{"table", &InputRichBlockTable{}},
	{"details", &InputRichBlockDetails{}},
	{"map", &InputRichBlockMap{}},
	{"buttons", &InputRichBlockButtons{}},
	{"animation", &InputRichBlockAnimation{}},
	{"audio", &InputRichBlockAudio{}},
	{"document", &InputRichBlockDocument{}},
	{"photo", &InputRichBlockPhoto{}},
	{"video", &InputRichBlockVideo{}},
	{"voice_note", &InputRichBlockVoiceNote{}},
	{"thinking", &InputRichBlockThinking{}},
}}

var inlineQueryResultSpec = unionSpec{name: "InlineQueryResult", field: "type", variants: []unionVariant{
	{"audio", &InlineQueryResultCachedAudio{}},
	{"document", &InlineQueryResultCachedDocument{}},
	{"gif", &InlineQueryResultCachedGif{}},
	{"mpeg4_gif", &InlineQueryResultCachedMpeg4Gif{}},
	{"photo", &InlineQueryResultCachedPhoto{}},
	{"sticker", &InlineQueryResultCachedSticker{}},
	{"video", &InlineQueryResultCachedVideo{}},
	{"voice", &InlineQueryResultCachedVoice{}},
	{"article", &InlineQueryResultArticle{}},
	{"audio", &InlineQueryResultAudio{}},
	{"contact", &InlineQueryResultContact{}},
	{"game", &InlineQueryResultGame{}},
	{"document", &InlineQueryResultDocument{}},
	{"gif", &InlineQueryResultGif{}},
	{"location", &InlineQueryResultLocation{}},
	{"mpeg4_gif", &InlineQueryResultMpeg4Gif{}},
	{"photo", &InlineQueryResultPhoto{}},
	{"venue", &InlineQueryResultVenue{}},
	{"video", &InlineQueryResultVideo{}},
	{"voice", &InlineQueryResultVoice{}},
}}

var inputMessageContentSpec = unionSpec{name: "InputMessageContent", variants: []unionVariant{
	{"", &InputTextMessageContent{}},
	{"", &InputRichMessageContent{}},
	{"", &InputLocationMessageContent{}},
	{"", &InputVenueMessageContent{}},
	{"", &InputContactMessageContent{}},
	{"", &InputInvoiceMessageContent{}},
	{"", &InputWidgetMessageContent{}},
	{"", &InputSharedWidgetMessageContent{}},
}}

var revenueWithdrawalStateSpec = unionSpec{name: "RevenueWithdrawalState", field: "type", variants: []unionVariant{
	{"pending", &RevenueWithdrawalStatePending{}},
	{"succeeded", &RevenueWithdrawalStateSucceeded{}},
	{"failed", &RevenueWithdrawalStateFailed{}},
}}

var transactionPartnerSpec = unionSpec{name: "TransactionPartner", field: "type", variants: []unionVariant{
	{"user", &TransactionPartnerUser{}},
	{"chat", &TransactionPartnerChat{}},
	{"affiliate_program", &TransactionPartnerAffiliateProgram{}},
	{"fragment", &TransactionPartnerFragment{}},
	{"telegram_ads", &TransactionPartnerTelegramAds{}},
	{"telegram_api", &TransactionPartnerTelegramApi{}},
	{"other", &TransactionPartnerOther{}},
}}

var passportElementErrorSpec = unionSpec{name: "PassportElementError", field: "source", variants: []unionVariant{
	{"data", &PassportElementErrorDataField{}},
	{"front_side", &PassportElementErrorFrontSide{}},
	{"reverse_side", &PassportElementErrorReverseSide{}},
	{"selfie", &PassportElementErrorSelfie{}},
	{"file", &PassportElementErrorFile{}},
	{"files", &PassportElementErrorFiles{}},
	{"translation_file", &PassportElementErrorTranslationFile{}},
	{"translation_files", &PassportElementErrorTranslationFiles{}},
	{"unspecified", &PassportElementErrorUnspecified{}},
}}

var inputRichMessageMediaValueSpec = unionSpec{name: "InputRichMessageMediaValue", field: "type", variants: []unionVariant{
	{"animation", &InputMediaAnimation{}},
	{"audio", &InputMediaAudio{}},
	{"photo", &InputMediaPhoto{}},
	{"video", &InputMediaVideo{}},
	{"voice_note", &InputMediaVoiceNote{}},
}}

var widgetQueryTypeSpec = unionSpec{name: "WidgetQueryType", field: "type", variants: []unionVariant{
	{"data", &WidgetQueryTypeData{}},
	{"sign_data", &WidgetQueryTypeSignData{}},
	{"sent_transaction", &WidgetQueryTypeSentTransaction{}},
}}

var emojiTypeSpec = unionSpec{name: "EmojiType", field: "type", variants: []unionVariant{
	{"emoji", &EmojiTypeEmoji{}},
	{"custom_emoji", &EmojiTypeCustomEmoji{}},
}}

var chatShareThemeSpec = unionSpec{name: "ChatShareTheme", field: "type", variants: []unionVariant{
	{"emoji", &ChatShareThemeEmoji{}},
	{"unique_gift", &ChatShareThemeUniqueGift{}},
}}

var replyMarkupSpec = unionSpec{name: "ReplyMarkup", variants: []unionVariant{
	{"", &InlineKeyboardMarkup{}},
	{"", &ReplyKeyboardMarkup{}},
	{"", &ReplyKeyboardRemove{}},
	{"", &ForceReply{}},
}}

// MaybeInaccessibleMessage wraps either a full Message or an InaccessibleMessage
// Value 联合类型的实际值。
type MaybeInaccessibleMessage struct{ Value any }

func (value MaybeInaccessibleMessage) MarshalJSON() ([]byte, error) {
	return maybeInaccessibleMessageSpec.marshal(value.Value)
}
func (value *MaybeInaccessibleMessage) UnmarshalJSON(data []byte) error {
	decoded, err := decodeMaybeInaccessibleMessage(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// MessageOrigin wraps the concrete origin selected by its type field
// Value 联合类型的实际值。
type MessageOrigin struct{ Value any }

func (value MessageOrigin) MarshalJSON() ([]byte, error) {
	return messageOriginSpec.marshal(value.Value)
}
func (value *MessageOrigin) UnmarshalJSON(data []byte) error {
	decoded, err := decodeMessageOrigin(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type PaidMedia struct{ Value any }

func (value PaidMedia) MarshalJSON() ([]byte, error) { return paidMediaSpec.marshal(value.Value) }
func (value *PaidMedia) UnmarshalJSON(data []byte) error {
	decoded, err := decodePaidMedia(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type InputPollMedia struct{ Value any }

func (value InputPollMedia) MarshalJSON() ([]byte, error) {
	return inputPollMediaSpec.marshal(value.Value)
}
func (value *InputPollMedia) UnmarshalJSON(data []byte) error {
	decoded, err := decodeInputPollMedia(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type InputPollOptionMedia struct{ Value any }

func (value InputPollOptionMedia) MarshalJSON() ([]byte, error) {
	return inputPollOptionMediaSpec.marshal(value.Value)
}
func (value *InputPollOptionMedia) UnmarshalJSON(data []byte) error {
	decoded, err := decodeInputPollOptionMedia(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type BackgroundFill struct{ Value any }

func (value BackgroundFill) MarshalJSON() ([]byte, error) {
	return backgroundFillSpec.marshal(value.Value)
}
func (value *BackgroundFill) UnmarshalJSON(data []byte) error {
	decoded, err := decodeBackgroundFill(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type BackgroundType struct{ Value any }

func (value BackgroundType) MarshalJSON() ([]byte, error) {
	return backgroundTypeSpec.marshal(value.Value)
}
func (value *BackgroundType) UnmarshalJSON(data []byte) error {
	decoded, err := decodeBackgroundType(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type StoryAreaType struct{ Value any }

func (value StoryAreaType) MarshalJSON() ([]byte, error) {
	return storyAreaTypeSpec.marshal(value.Value)
}
func (value *StoryAreaType) UnmarshalJSON(data []byte) error {
	decoded, err := decodeStoryAreaType(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type ReactionType struct{ Value any }

func (value ReactionType) MarshalJSON() ([]byte, error) { return reactionTypeSpec.marshal(value.Value) }
func (value *ReactionType) UnmarshalJSON(data []byte) error {
	decoded, err := decodeReactionType(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type OwnedGift struct{ Value any }

func (value OwnedGift) MarshalJSON() ([]byte, error) { return ownedGiftSpec.marshal(value.Value) }
func (value *OwnedGift) UnmarshalJSON(data []byte) error {
	decoded, err := decodeOwnedGift(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type ChatBoostSource struct{ Value any }

func (value ChatBoostSource) MarshalJSON() ([]byte, error) {
	return chatBoostSourceSpec.marshal(value.Value)
}
func (value *ChatBoostSource) UnmarshalJSON(data []byte) error {
	decoded, err := decodeChatBoostSource(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type InputMedia struct{ Value any }

func (value InputMedia) MarshalJSON() ([]byte, error) { return inputMediaSpec.marshal(value.Value) }
func (value *InputMedia) UnmarshalJSON(data []byte) error {
	decoded, err := decodeInputMedia(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type InputPaidMedia struct{ Value any }

func (value InputPaidMedia) MarshalJSON() ([]byte, error) {
	return inputPaidMediaSpec.marshal(value.Value)
}
func (value *InputPaidMedia) UnmarshalJSON(data []byte) error {
	decoded, err := decodeInputPaidMedia(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type InputProfilePhoto struct{ Value any }

func (value InputProfilePhoto) MarshalJSON() ([]byte, error) {
	return inputProfilePhotoSpec.marshal(value.Value)
}
func (value *InputProfilePhoto) UnmarshalJSON(data []byte) error {
	decoded, err := decodeInputProfilePhoto(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type InputStoryContent struct{ Value any }

func (value InputStoryContent) MarshalJSON() ([]byte, error) {
	return inputStoryContentSpec.marshal(value.Value)
}
func (value *InputStoryContent) UnmarshalJSON(data []byte) error {
	decoded, err := decodeInputStoryContent(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type RichText struct{ Value any }

func (value RichText) MarshalJSON() ([]byte, error) {
	switch typed := value.Value.(type) {
	case string:
		return json.Marshal(typed)
	case []RichText:
		return json.Marshal(typed)
	default:
		return richTextSpec.marshal(value.Value)
	}
}
func (value *RichText) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.HasPrefix(trimmed, []byte(`"`)) {
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		value.Value = text
		return nil
	}
	if bytes.HasPrefix(trimmed, []byte("[")) {
		var fragments []RichText
		if err := json.Unmarshal(data, &fragments); err != nil {
			return err
		}
		value.Value = fragments
		return nil
	}
	decoded, err := decodeRichText(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type RichBlock struct{ Value any }

func (value RichBlock) MarshalJSON() ([]byte, error) { return richBlockSpec.marshal(value.Value) }
func (value *RichBlock) UnmarshalJSON(data []byte) error {
	decoded, err := decodeRichBlock(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type InputRichBlock struct{ Value any }

func (value InputRichBlock) MarshalJSON() ([]byte, error) {
	return inputRichBlockSpec.marshal(value.Value)
}
func (value *InputRichBlock) UnmarshalJSON(data []byte) error {
	decoded, err := decodeInputRichBlock(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type InlineQueryResult struct{ Value any }

func (value InlineQueryResult) MarshalJSON() ([]byte, error) {
	return inlineQueryResultSpec.marshal(value.Value)
}
func (value *InlineQueryResult) UnmarshalJSON(data []byte) error {
	decoded, err := decodeInlineQueryResult(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type InputMessageContent struct{ Value any }

func (value InputMessageContent) MarshalJSON() ([]byte, error) {
	return inputMessageContentSpec.marshal(value.Value)
}
func (value *InputMessageContent) UnmarshalJSON(data []byte) error {
	decoded, err := decodeInputMessageContent(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type RevenueWithdrawalState struct{ Value any }

func (value RevenueWithdrawalState) MarshalJSON() ([]byte, error) {
	return revenueWithdrawalStateSpec.marshal(value.Value)
}
func (value *RevenueWithdrawalState) UnmarshalJSON(data []byte) error {
	decoded, err := decodeRevenueWithdrawalState(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type TransactionPartner struct{ Value any }

func (value TransactionPartner) MarshalJSON() ([]byte, error) {
	return transactionPartnerSpec.marshal(value.Value)
}
func (value *TransactionPartner) UnmarshalJSON(data []byte) error {
	decoded, err := decodeTransactionPartner(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type InputRichMessageMediaValue struct{ Value any }

func (value InputRichMessageMediaValue) MarshalJSON() ([]byte, error) {
	return inputRichMessageMediaValueSpec.marshal(value.Value)
}
func (value *InputRichMessageMediaValue) UnmarshalJSON(data []byte) error {
	decoded, err := decodeInputRichMessageMediaValue(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// Value 联合类型的实际值。
type ReplyMarkup struct{ Value any }

func (value ReplyMarkup) MarshalJSON() ([]byte, error) { return replyMarkupSpec.marshal(value.Value) }
func (value *ReplyMarkup) UnmarshalJSON(data []byte) error {
	decoded, err := decodeReplyMarkup(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// WidgetQueryType 描述来自小组件的查询类型
// Value 联合类型的实际值。
type WidgetQueryType struct{ Value any }

func (value WidgetQueryType) MarshalJSON() ([]byte, error) {
	return widgetQueryTypeSpec.marshal(value.Value)
}
func (value *WidgetQueryType) UnmarshalJSON(data []byte) error {
	decoded, err := decodeWidgetQueryType(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// EmojiType 描述一个普通或自定义表情符号
// Value 联合类型的实际值。
type EmojiType struct{ Value any }

func (value EmojiType) MarshalJSON() ([]byte, error) { return emojiTypeSpec.marshal(value.Value) }
func (value *EmojiType) UnmarshalJSON(data []byte) error {
	decoded, err := decodeEmojiType(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// ChatShareTheme 描述分享用户或聊天链接的界面主题
// Value 联合类型的实际值。
type ChatShareTheme struct{ Value any }

func (value ChatShareTheme) MarshalJSON() ([]byte, error) {
	return chatShareThemeSpec.marshal(value.Value)
}
func (value *ChatShareTheme) UnmarshalJSON(data []byte) error {
	decoded, err := decodeChatShareTheme(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

// MessageOrBool is the result union used by editing methods
// Value 联合类型的实际值。
type MessageOrBool struct{ Value any }

func (value MessageOrBool) MarshalJSON() ([]byte, error) {
	if isNilValue(value.Value) {
		return nil, errors.New("tgbotapi: MessageOrBool Value is nil")
	}
	switch result := value.Value.(type) {
	case bool:
		if !result {
			return nil, errors.New("tgbotapi: MessageOrBool only accepts true")
		}
		return []byte("true"), nil
	case Message, *Message:
		return json.Marshal(result)
	default:
		return nil, fmt.Errorf("tgbotapi: MessageOrBool cannot marshal %T", value.Value)
	}
}

func (value *MessageOrBool) UnmarshalJSON(data []byte) error {
	decoded, err := decodeMessageOrBool(data)
	if err == nil {
		value.Value = decoded
	}
	return err
}

func decodeMaybeInaccessibleMessage(data []byte) (any, error) {
	return decodeShape(data, maybeInaccessibleMessageSpec, func(object map[string]json.RawMessage) (any, error) {
		rawDate, exists := object["date"]
		if !exists {
			return nil, errors.New("tgbotapi: MaybeInaccessibleMessage is missing date")
		}
		if bytes.Equal(bytes.TrimSpace(rawDate), []byte("null")) {
			return nil, errors.New("tgbotapi: MaybeInaccessibleMessage has invalid date")
		}
		var date int64
		if err := json.Unmarshal(rawDate, &date); err != nil {
			return nil, fmt.Errorf("tgbotapi: MaybeInaccessibleMessage has invalid date: %w", err)
		}
		if date == 0 {
			return &InaccessibleMessage{}, nil
		}
		return &Message{}, nil
	})
}

func decodeMessageOrigin(data []byte) (any, error)  { return messageOriginSpec.decode(data) }
func decodePaidMedia(data []byte) (any, error)      { return paidMediaSpec.decode(data) }
func decodeInputPollMedia(data []byte) (any, error) { return inputPollMediaSpec.decode(data) }
func decodeInputPollOptionMedia(data []byte) (any, error) {
	return inputPollOptionMediaSpec.decode(data)
}
func decodeBackgroundFill(data []byte) (any, error)    { return backgroundFillSpec.decode(data) }
func decodeBackgroundType(data []byte) (any, error)    { return backgroundTypeSpec.decode(data) }
func decodeChatMember(data []byte) (any, error)        { return chatMemberSpec.decode(data) }
func decodeStoryAreaType(data []byte) (any, error)     { return storyAreaTypeSpec.decode(data) }
func decodeReactionType(data []byte) (any, error)      { return reactionTypeSpec.decode(data) }
func decodeOwnedGift(data []byte) (any, error)         { return ownedGiftSpec.decode(data) }
func decodeBotCommandScope(data []byte) (any, error)   { return botCommandScopeSpec.decode(data) }
func decodeMenuButton(data []byte) (any, error)        { return menuButtonSpec.decode(data) }
func decodeChatBoostSource(data []byte) (any, error)   { return chatBoostSourceSpec.decode(data) }
func decodeInputMedia(data []byte) (any, error)        { return inputMediaSpec.decode(data) }
func decodeInputPaidMedia(data []byte) (any, error)    { return inputPaidMediaSpec.decode(data) }
func decodeInputProfilePhoto(data []byte) (any, error) { return inputProfilePhotoSpec.decode(data) }
func decodeInputStoryContent(data []byte) (any, error) { return inputStoryContentSpec.decode(data) }
func decodeRichText(data []byte) (any, error)          { return richTextSpec.decode(data) }
func decodeRichBlock(data []byte) (any, error)         { return richBlockSpec.decode(data) }
func decodeInputRichBlock(data []byte) (any, error)    { return inputRichBlockSpec.decode(data) }
func decodeRevenueWithdrawalState(data []byte) (any, error) {
	return revenueWithdrawalStateSpec.decode(data)
}
func decodeTransactionPartner(data []byte) (any, error) { return transactionPartnerSpec.decode(data) }
func decodePassportElementError(data []byte) (any, error) {
	return passportElementErrorSpec.decode(data)
}
func decodeInputRichMessageMediaValue(data []byte) (any, error) {
	return inputRichMessageMediaValueSpec.decode(data)
}
func decodeWidgetQueryType(data []byte) (any, error) { return widgetQueryTypeSpec.decode(data) }
func decodeEmojiType(data []byte) (any, error)       { return emojiTypeSpec.decode(data) }
func decodeChatShareTheme(data []byte) (any, error)  { return chatShareThemeSpec.decode(data) }

func decodeInlineQueryResult(data []byte) (any, error) {
	return decodeShape(data, inlineQueryResultSpec, func(object map[string]json.RawMessage) (any, error) {
		kind, err := decodeStringField(object, "type", inlineQueryResultSpec.name)
		if err != nil {
			return nil, err
		}
		for _, pair := range []struct {
			kind      string
			fileField string
			urlField  string
			cached    any
			direct    any
		}{
			{"audio", "audio_file_id", "audio_url", &InlineQueryResultCachedAudio{}, &InlineQueryResultAudio{}},
			{"document", "document_file_id", "document_url", &InlineQueryResultCachedDocument{}, &InlineQueryResultDocument{}},
			{"gif", "gif_file_id", "gif_url", &InlineQueryResultCachedGif{}, &InlineQueryResultGif{}},
			{"mpeg4_gif", "mpeg4_file_id", "mpeg4_url", &InlineQueryResultCachedMpeg4Gif{}, &InlineQueryResultMpeg4Gif{}},
			{"photo", "photo_file_id", "photo_url", &InlineQueryResultCachedPhoto{}, &InlineQueryResultPhoto{}},
			{"video", "video_file_id", "video_url", &InlineQueryResultCachedVideo{}, &InlineQueryResultVideo{}},
			{"voice", "voice_file_id", "voice_url", &InlineQueryResultCachedVoice{}, &InlineQueryResultVoice{}},
		} {
			if kind != pair.kind {
				continue
			}
			if hasJSONFieldOfType[string](object, pair.fileField) && !hasJSONFieldOfType[string](object, pair.urlField) {
				return pair.cached, nil
			}
			if hasJSONFieldOfType[string](object, pair.urlField) && !hasJSONFieldOfType[string](object, pair.fileField) {
				return pair.direct, nil
			}
			return nil, fmt.Errorf("tgbotapi: InlineQueryResult %q needs exactly one of %q or %q", kind, pair.fileField, pair.urlField)
		}

		for _, variant := range inlineQueryResultSpec.variants {
			if variant.discriminator == kind {
				return variant.prototype, nil
			}
		}
		return nil, fmt.Errorf("tgbotapi: InlineQueryResult has unknown type %q", kind)
	})
}

func decodeInputMessageContent(data []byte) (any, error) {
	return decodeShape(data, inputMessageContentSpec, func(object map[string]json.RawMessage) (any, error) {
		matches := make([]any, 0, 8)
		if hasJSONFieldOfType[string](object, "message_text") {
			matches = append(matches, &InputTextMessageContent{})
		}
		if hasJSONFieldOfType[InputRichMessage](object, "rich_message") {
			matches = append(matches, &InputRichMessageContent{})
		}
		if hasJSONFieldOfType[string](object, "phone_number") && hasJSONFieldOfType[string](object, "first_name") {
			matches = append(matches, &InputContactMessageContent{})
		}
		if hasJSONFieldOfType[string](object, "payload") && hasJSONFieldOfType[string](object, "currency") && hasJSONFieldOfType[[]LabeledPrice](object, "prices") {
			matches = append(matches, &InputInvoiceMessageContent{})
		}
		latitudeLongitude := hasJSONFieldOfType[float64](object, "latitude") && hasJSONFieldOfType[float64](object, "longitude")
		venueFields := hasJSONFieldOfType[string](object, "title") && hasJSONFieldOfType[string](object, "address")
		if latitudeLongitude && venueFields {
			matches = append(matches, &InputVenueMessageContent{})
		}
		if latitudeLongitude && !hasField(object, "title") && !hasField(object, "address") {
			matches = append(matches, &InputLocationMessageContent{})
		}
		if hasJSONFieldOfType[string](object, "html") {
			matches = append(matches, &InputWidgetMessageContent{})
		}
		if hasJSONFieldOfType[string](object, "widget_id") {
			matches = append(matches, &InputSharedWidgetMessageContent{})
		}
		if len(matches) == 0 {
			return nil, errors.New("tgbotapi: InputMessageContent has no recognized variant shape")
		}
		if len(matches) > 1 {
			return nil, errors.New("tgbotapi: InputMessageContent must match exactly one variant shape")
		}
		return matches[0], nil
	})
}

func decodeReplyMarkup(data []byte) (any, error) {
	return decodeShape(data, replyMarkupSpec, func(object map[string]json.RawMessage) (any, error) {
		matches := make([]any, 0, 4)
		if hasJSONFieldOfType[[][]InlineKeyboardButton](object, "inline_keyboard") {
			matches = append(matches, &InlineKeyboardMarkup{})
		}
		if hasJSONFieldOfType[[][]KeyboardButton](object, "keyboard") {
			matches = append(matches, &ReplyKeyboardMarkup{})
		}
		if hasTrueField(object, "remove_keyboard") {
			matches = append(matches, &ReplyKeyboardRemove{})
		}
		if hasTrueField(object, "force_reply") && !hasField(object, "inline_keyboard") && !hasField(object, "keyboard") {
			matches = append(matches, &ForceReply{})
		}
		if len(matches) != 1 {
			return nil, errors.New("tgbotapi: ReplyMarkup must match exactly one variant shape")
		}
		return matches[0], nil
	})
}

func decodeMessageOrBool(data []byte) (any, error) {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("true")) {
		return true, nil
	}
	if bytes.Equal(trimmed, []byte("false")) {
		return nil, errors.New("tgbotapi: MessageOrBool only accepts true")
	}
	if !bytes.HasPrefix(trimmed, []byte("{")) {
		return nil, errors.New("tgbotapi: MessageOrBool must be true or a Message object")
	}
	var message Message
	if err := json.Unmarshal(trimmed, &message); err != nil {
		return nil, fmt.Errorf("tgbotapi: decode MessageOrBool Message: %w", err)
	}
	return &message, nil
}
