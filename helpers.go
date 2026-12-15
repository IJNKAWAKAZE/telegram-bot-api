package tgbotapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// NewMessage 创建一条新消息。
//
// chatID 是发送的位置，text 是消息文本。
func NewMessage(chatID int64, text string) MessageConfig {
	return MessageConfig{
		BaseChat: BaseChat{
			ChatID:           chatID,
			ReplyToMessageID: 0,
		},
		Text:                  text,
		DisableWebPagePreview: false,
	}
}

// NewDeleteMessage 创建删除消息的请求。
func NewDeleteMessage(chatID int64, messageID int64) DeleteMessageConfig {
	return DeleteMessageConfig{
		ChatID:    chatID,
		MessageID: messageID,
	}
}

// NewMessageToChannel 创建发送到通道的新消息
// 通过用户名。
//
// username 是频道的用户名，text 是消息文本，
// 用户名应采用 `@username` 的形式。
func NewMessageToChannel(username string, text string) MessageConfig {
	return MessageConfig{
		BaseChat: BaseChat{
			ChannelUsername: username,
		},
		Text: text,
	}
}

// NewForward 创建一个新的转发。
//
// chatID 是发送的地方，fromChatID 是源聊天，
// messageID是原始消息的ID。
func NewForward(chatID int64, fromChatID int64, messageID int) ForwardConfig {
	return ForwardConfig{
		BaseChat:   BaseChat{ChatID: chatID},
		FromChatID: fromChatID,
		MessageID:  messageID,
	}
}

// NewCopyMessage 创建一条新的复制消息。
//
// chatID 是发送的地方，fromChatID 是源聊天，
// messageID是原始消息的ID。
func NewCopyMessage(chatID int64, fromChatID int64, messageID int) CopyMessageConfig {
	return CopyMessageConfig{
		BaseChat:   BaseChat{ChatID: chatID},
		FromChatID: fromChatID,
		MessageID:  messageID,
	}
}

// NewPhoto 创建一个新的 sendPhoto 请求。
//
// chatID 是发送的位置，file 是文件的字符串路径，
// 文件读取器或文件字节。
//
// 请注意，您必须将动画 GIF 作为文档发送。
func NewPhoto(chatID int64, file RequestFileData) PhotoConfig {
	return PhotoConfig{
		BaseFile: BaseFile{
			BaseChat: BaseChat{ChatID: chatID},
			File:     file,
		},
	}
}

// NewPhotoToChannel 创建一个新的照片上传器以将照片发送到频道。
//
// 请注意，您必须将动画 GIF 作为文档发送。
func NewPhotoToChannel(username string, file RequestFileData) PhotoConfig {
	return PhotoConfig{
		BaseFile: BaseFile{
			BaseChat: BaseChat{
				ChannelUsername: username,
			},
			File: file,
		},
	}
}

// NewAudio 创建一个新的 sendAudio 请求。
func NewAudio(chatID int64, file RequestFileData) AudioConfig {
	return AudioConfig{
		BaseFile: BaseFile{
			BaseChat: BaseChat{ChatID: chatID},
			File:     file,
		},
	}
}

// NewDocument 创建一个新的 sendDocument 请求。
func NewDocument(chatID int64, file RequestFileData) DocumentConfig {
	return DocumentConfig{
		BaseFile: BaseFile{
			BaseChat: BaseChat{ChatID: chatID},
			File:     file,
		},
	}
}

// NewSticker 创建一个新的 sendSticker 请求。
func NewSticker(chatID int64, file RequestFileData) StickerConfig {
	return StickerConfig{
		BaseFile: BaseFile{
			BaseChat: BaseChat{ChatID: chatID},
			File:     file,
		},
	}
}

// NewVideo 创建一个新的 sendVideo 请求。
func NewVideo(chatID int64, file RequestFileData) VideoConfig {
	return VideoConfig{
		BaseFile: BaseFile{
			BaseChat: BaseChat{ChatID: chatID},
			File:     file,
		},
	}
}

// NewAnimation 创建一个新的 sendAnimation 请求。
func NewAnimation(chatID int64, file RequestFileData) AnimationConfig {
	return AnimationConfig{
		BaseFile: BaseFile{
			BaseChat: BaseChat{ChatID: chatID},
			File:     file,
		},
	}
}

// NewVideoNote 创建一个新的 sendVideoNote 请求。
//
// chatID 是发送的位置，file 是文件的字符串路径，
// 文件读取器或文件字节。
func NewVideoNote(chatID int64, length int, file RequestFileData) VideoNoteConfig {
	return VideoNoteConfig{
		BaseFile: BaseFile{
			BaseChat: BaseChat{ChatID: chatID},
			File:     file,
		},
		Length: length,
	}
}

// NewVoice 创建一个新的 sendVoice 请求。
func NewVoice(chatID int64, file RequestFileData) VoiceConfig {
	return VoiceConfig{
		BaseFile: BaseFile{
			BaseChat: BaseChat{ChatID: chatID},
			File:     file,
		},
	}
}

// NewMediaGroup 创建一个新媒体组。文件应该是一个数组
// 两到十个InputMediaPhoto 或InputMediaVideo。
func NewMediaGroup(chatID int64, files []interface{}) MediaGroupConfig {
	return MediaGroupConfig{
		ChatID: chatID,
		Media:  files,
	}
}

// NewInputMediaPhoto 创建一个新的InputMediaPhoto。
func NewInputMediaPhoto(media RequestFileData) InputMediaPhoto {
	return InputMediaPhoto{
		BaseInputMedia: BaseInputMedia{
			Type:  "photo",
			Media: media,
		},
	}
}

// NewInputMediaVideo 创建一个新的InputMediaVideo。
func NewInputMediaVideo(media RequestFileData) InputMediaVideo {
	return InputMediaVideo{
		BaseInputMedia: BaseInputMedia{
			Type:  "video",
			Media: media,
		},
	}
}

// NewInputMediaAnimation 创建一个新的InputMediaAnimation。
func NewInputMediaAnimation(media RequestFileData) InputMediaAnimation {
	return InputMediaAnimation{
		BaseInputMedia: BaseInputMedia{
			Type:  "animation",
			Media: media,
		},
	}
}

// NewInputMediaAudio 创建一个新的InputMediaAudio。
func NewInputMediaAudio(media RequestFileData) InputMediaAudio {
	return InputMediaAudio{
		BaseInputMedia: BaseInputMedia{
			Type:  "audio",
			Media: media,
		},
	}
}

// NewInputMediaDocument 创建一个新的InputMediaDocument。
func NewInputMediaDocument(media RequestFileData) InputMediaDocument {
	return InputMediaDocument{
		BaseInputMedia: BaseInputMedia{
			Type:  "document",
			Media: media,
		},
	}
}

// NewContact 允许您发送共享联系人。
func NewContact(chatID int64, phoneNumber, firstName string) ContactConfig {
	return ContactConfig{
		BaseChat: BaseChat{
			ChatID: chatID,
		},
		PhoneNumber: phoneNumber,
		FirstName:   firstName,
	}
}

// NewLocation 分享您的位置。
//
// chatID是发送的地方，纬度和经度是坐标。
func NewLocation(chatID int64, latitude float64, longitude float64) LocationConfig {
	return LocationConfig{
		BaseChat: BaseChat{
			ChatID: chatID,
		},
		Latitude:  latitude,
		Longitude: longitude,
	}
}

// NewVenue 允许您发送场地及其位置。
func NewVenue(chatID int64, title, address string, latitude, longitude float64) VenueConfig {
	return VenueConfig{
		BaseChat: BaseChat{
			ChatID: chatID,
		},
		Title:     title,
		Address:   address,
		Latitude:  latitude,
		Longitude: longitude,
	}
}

// NewChatAction 设置聊天操作。
// 操作持续 5 秒，或直到您执行下一个操作。
//
// chatID 是发送它的位置，应通过聊天常量设置操作。
func NewChatAction(chatID int64, action string) ChatActionConfig {
	return ChatActionConfig{
		BaseChat: BaseChat{ChatID: chatID},
		Action:   action,
	}
}

// NewUserProfilePhotos 获取用户个人资料照片。
//
// userID 是您希望获取个人资料照片的用户的 ID。
func NewUserProfilePhotos(userID int64) UserProfilePhotosConfig {
	return UserProfilePhotosConfig{
		UserID: userID,
		Offset: 0,
		Limit:  0,
	}
}

// NewUpdate 获取自上次 Offset 以来的更新。
//
// offset 是要包含的最后一个更新 ID。
// 您可能希望将其设置为最后一个更新 ID 加 1。
func NewUpdate(offset int) UpdateConfig {
	return UpdateConfig{
		Offset:  int64(offset),
		Limit:   0,
		Timeout: 0,
	}
}

// NewAnswerGuestQuery 创建新的访客查询答案。
func NewAnswerGuestQuery(guestQueryID string, result interface{}) AnswerGuestQueryConfig {
	return AnswerGuestQueryConfig{
		GuestQueryID: guestQueryID,
		Result:       result,
	}
}

// NewWebhook 创建一个新的 Webhook。
//
// link 是您希望获取更新的 url 可解析链接。
func NewWebhook(link string) (WebhookConfig, error) {
	u, err := url.Parse(link)

	if err != nil {
		return WebhookConfig{}, err
	}

	return WebhookConfig{
		URL: u,
	}, nil
}

// NewWebhookWithCert 创建一个带有证书的新 Webhook。
//
// link 是您希望获取 webhooks 的 url，
// file 包含文件、FileReader 或 FileBytes 的字符串。
func NewWebhookWithCert(link string, file RequestFileData) (WebhookConfig, error) {
	u, err := url.Parse(link)

	if err != nil {
		return WebhookConfig{}, err
	}

	return WebhookConfig{
		URL:         u,
		Certificate: file,
	}, nil
}

// NewInlineQueryResultArticle 创建新的内联查询文章。
func NewInlineQueryResultArticle(id, title, messageText string) InlineQueryResultArticle {
	return InlineQueryResultArticle{
		Type:  "article",
		ID:    id,
		Title: title,
		InputMessageContent: InputTextMessageContent{
			Text: messageText,
		},
	}
}

// NewInlineQueryResultArticleMarkdown 使用 Markdown 解析创建新的内联查询文章。
func NewInlineQueryResultArticleMarkdown(id, title, messageText string) InlineQueryResultArticle {
	return InlineQueryResultArticle{
		Type:  "article",
		ID:    id,
		Title: title,
		InputMessageContent: InputTextMessageContent{
			Text:      messageText,
			ParseMode: "Markdown",
		},
	}
}

// NewInlineQueryResultArticleMarkdownV2 使用 MarkdownV2 解析创建新的内联查询文章。
func NewInlineQueryResultArticleMarkdownV2(id, title, messageText string) InlineQueryResultArticle {
	return InlineQueryResultArticle{
		Type:  "article",
		ID:    id,
		Title: title,
		InputMessageContent: InputTextMessageContent{
			Text:      messageText,
			ParseMode: "MarkdownV2",
		},
	}
}

// NewInlineQueryResultArticleHTML 使用 HTML 解析创建新的内联查询文章。
func NewInlineQueryResultArticleHTML(id, title, messageText string) InlineQueryResultArticle {
	return InlineQueryResultArticle{
		Type:  "article",
		ID:    id,
		Title: title,
		InputMessageContent: InputTextMessageContent{
			Text:      messageText,
			ParseMode: "HTML",
		},
	}
}

// NewInlineQueryResultGIF 创建一个新的内联查询 GIF。
func NewInlineQueryResultGIF(id, url string) InlineQueryResultGIF {
	return InlineQueryResultGIF{
		Type: "gif",
		ID:   id,
		URL:  url,
	}
}

// NewInlineQueryResultCachedGIF 使用缓存的 GIF 创建新的内联查询。
func NewInlineQueryResultCachedGIF(id, gifID string) InlineQueryResultCachedGIF {
	return InlineQueryResultCachedGIF{
		Type:  "gif",
		ID:    id,
		GIFID: gifID,
	}
}

// NewInlineQueryResultMPEG4GIF 创建新的内联查询 MPEG4 GIF。
func NewInlineQueryResultMPEG4GIF(id, url string) InlineQueryResultMPEG4GIF {
	return InlineQueryResultMPEG4GIF{
		Type: "mpeg4_gif",
		ID:   id,
		URL:  url,
	}
}

// NewInlineQueryResultCachedMPEG4GIF 使用缓存的 MPEG4 GIF 创建新的内联查询。
func NewInlineQueryResultCachedMPEG4GIF(id, MPEG4GIFID string) InlineQueryResultCachedMPEG4GIF {
	return InlineQueryResultCachedMPEG4GIF{
		Type:        "mpeg4_gif",
		ID:          id,
		MPEG4FileID: MPEG4GIFID,
	}
}

// NewInlineQueryResultPhoto 创建新的内联查询照片。
func NewInlineQueryResultPhoto(id, url string) InlineQueryResultPhoto {
	return InlineQueryResultPhoto{
		Type: "photo",
		ID:   id,
		URL:  url,
	}
}

// NewInlineQueryResultPhotoWithThumb 创建新的内联查询照片。
func NewInlineQueryResultPhotoWithThumb(id, url, thumb string) InlineQueryResultPhoto {
	return InlineQueryResultPhoto{
		Type:     "photo",
		ID:       id,
		URL:      url,
		ThumbURL: thumb,
	}
}

// NewInlineQueryResultCachedPhoto 使用缓存的照片创建新的内联查询。
func NewInlineQueryResultCachedPhoto(id, photoID string) InlineQueryResultCachedPhoto {
	return InlineQueryResultCachedPhoto{
		Type:    "photo",
		ID:      id,
		PhotoID: photoID,
	}
}

// NewInlineQueryResultVideo 创建新的内联查询视频。
func NewInlineQueryResultVideo(id, url string) InlineQueryResultVideo {
	return InlineQueryResultVideo{
		Type: "video",
		ID:   id,
		URL:  url,
	}
}

// NewInlineQueryResultCachedVideo 使用缓存视频创建新的内联查询。
func NewInlineQueryResultCachedVideo(id, videoID, title string) InlineQueryResultCachedVideo {
	return InlineQueryResultCachedVideo{
		Type:    "video",
		ID:      id,
		VideoID: videoID,
		Title:   title,
	}
}

// NewInlineQueryResultCachedSticker 使用缓存贴纸创建新的内联查询。
func NewInlineQueryResultCachedSticker(id, stickerID, title string) InlineQueryResultCachedSticker {
	return InlineQueryResultCachedSticker{
		Type:      "sticker",
		ID:        id,
		StickerID: stickerID,
		Title:     title,
	}
}

// NewInlineQueryResultAudio 创建新的内联查询音频。
func NewInlineQueryResultAudio(id, url, title string) InlineQueryResultAudio {
	return InlineQueryResultAudio{
		Type:  "audio",
		ID:    id,
		URL:   url,
		Title: title,
	}
}

// NewInlineQueryResultCachedAudio 使用缓存的音频创建新的内联查询。
func NewInlineQueryResultCachedAudio(id, audioID string) InlineQueryResultCachedAudio {
	return InlineQueryResultCachedAudio{
		Type:    "audio",
		ID:      id,
		AudioID: audioID,
	}
}

// NewInlineQueryResultVoice 创建新的内联查询语音。
func NewInlineQueryResultVoice(id, url, title string) InlineQueryResultVoice {
	return InlineQueryResultVoice{
		Type:  "voice",
		ID:    id,
		URL:   url,
		Title: title,
	}
}

// NewInlineQueryResultCachedVoice 使用缓存的语音创建新的内联查询。
func NewInlineQueryResultCachedVoice(id, voiceID, title string) InlineQueryResultCachedVoice {
	return InlineQueryResultCachedVoice{
		Type:    "voice",
		ID:      id,
		VoiceID: voiceID,
		Title:   title,
	}
}

// NewInlineQueryResultDocument 创建一个新的内联查询文档。
func NewInlineQueryResultDocument(id, url, title, mimeType string) InlineQueryResultDocument {
	return InlineQueryResultDocument{
		Type:     "document",
		ID:       id,
		URL:      url,
		Title:    title,
		MimeType: mimeType,
	}
}

// NewInlineQueryResultCachedDocument 使用缓存的文档创建新的内联查询。
func NewInlineQueryResultCachedDocument(id, documentID, title string) InlineQueryResultCachedDocument {
	return InlineQueryResultCachedDocument{
		Type:       "document",
		ID:         id,
		DocumentID: documentID,
		Title:      title,
	}
}

// NewInlineQueryResultLocation 创建一个新的内联查询位置。
func NewInlineQueryResultLocation(id, title string, latitude, longitude float64) InlineQueryResultLocation {
	return InlineQueryResultLocation{
		Type:      "location",
		ID:        id,
		Title:     title,
		Latitude:  latitude,
		Longitude: longitude,
	}
}

// NewInlineQueryResultVenue 创建一个新的内联查询地点。
func NewInlineQueryResultVenue(id, title, address string, latitude, longitude float64) InlineQueryResultVenue {
	return InlineQueryResultVenue{
		Type:      "venue",
		ID:        id,
		Title:     title,
		Address:   address,
		Latitude:  latitude,
		Longitude: longitude,
	}
}

// NewEditMessageText 允许您编辑消息的文本。
func NewEditMessageText(chatID int64, messageID int, text string) EditMessageTextConfig {
	return EditMessageTextConfig{
		BaseEdit: BaseEdit{
			ChatID:    chatID,
			MessageID: messageID,
		},
		Text: text,
	}
}

// NewEditMessageTextAndMarkup 允许您编辑消息的文本和回复标记。
func NewEditMessageTextAndMarkup(chatID int64, messageID int, text string, replyMarkup InlineKeyboardMarkup) EditMessageTextConfig {
	return EditMessageTextConfig{
		BaseEdit: BaseEdit{
			ChatID:      chatID,
			MessageID:   messageID,
			ReplyMarkup: &replyMarkup,
		},
		Text: text,
	}
}

// NewEditMessageCaption 允许您编辑消息的标题。
func NewEditMessageCaption(chatID int64, messageID int, caption string) EditMessageCaptionConfig {
	return EditMessageCaptionConfig{
		BaseEdit: BaseEdit{
			ChatID:    chatID,
			MessageID: messageID,
		},
		Caption: caption,
	}
}

// NewEditMessageReplyMarkup 允许您编辑内联
// 键盘标记。
func NewEditMessageReplyMarkup(chatID int64, messageID int, replyMarkup InlineKeyboardMarkup) EditMessageReplyMarkupConfig {
	return EditMessageReplyMarkupConfig{
		BaseEdit: BaseEdit{
			ChatID:      chatID,
			MessageID:   messageID,
			ReplyMarkup: &replyMarkup,
		},
	}
}

// NewRemoveKeyboard 隐藏键盘，可以选择
// 或为大家隐藏。
func NewRemoveKeyboard(selective bool) ReplyKeyboardRemove {
	return ReplyKeyboardRemove{
		RemoveKeyboard: true,
		Selective:      selective,
	}
}

// NewKeyboardButton 创建一个常规键盘按钮。
func NewKeyboardButton(text string) KeyboardButton {
	return KeyboardButton{
		Text: text,
	}
}

// NewKeyboardButtonWebApp 创建一个带有文本的键盘按钮
// 它会转到 WebApp。
func NewKeyboardButtonWebApp(text string, webapp WebAppInfo) KeyboardButton {
	return KeyboardButton{
		Text:   text,
		WebApp: &webapp,
	}
}

// NewKeyboardButtonContact 创建一个请求的键盘按钮
// 点击后的用户联系信息。
func NewKeyboardButtonContact(text string) KeyboardButton {
	return KeyboardButton{
		Text:           text,
		RequestContact: true,
	}
}

// NewKeyboardButtonLocation 创建一个请求的键盘按钮
// 单击时的用户位置信息。
func NewKeyboardButtonLocation(text string) KeyboardButton {
	return KeyboardButton{
		Text:            text,
		RequestLocation: true,
	}
}

// NewKeyboardButtonRow 创建一行键盘按钮。
func NewKeyboardButtonRow(buttons ...KeyboardButton) []KeyboardButton {
	var row []KeyboardButton

	row = append(row, buttons...)

	return row
}

// NewReplyKeyboard 创建一个具有合理默认值的新常规键盘。
func NewReplyKeyboard(rows ...[]KeyboardButton) ReplyKeyboardMarkup {
	var keyboard [][]KeyboardButton

	keyboard = append(keyboard, rows...)

	return ReplyKeyboardMarkup{
		ResizeKeyboard: true,
		Keyboard:       keyboard,
	}
}

// NewOneTimeReplyKeyboard 创建一个新的一次性键盘。
func NewOneTimeReplyKeyboard(rows ...[]KeyboardButton) ReplyKeyboardMarkup {
	markup := NewReplyKeyboard(rows...)
	markup.OneTimeKeyboard = true
	return markup
}

// NewInlineKeyboardButtonData 创建带有文本的内联键盘按钮
// 和回调数据。
func NewInlineKeyboardButtonData(text, data string) InlineKeyboardButton {
	return InlineKeyboardButton{
		Text:         text,
		CallbackData: &data,
	}
}

// NewInlineKeyboardButtonWebApp 创建带有文本的内联键盘按钮
// 它会转到 WebApp。
func NewInlineKeyboardButtonWebApp(text string, webapp WebAppInfo) InlineKeyboardButton {
	return InlineKeyboardButton{
		Text:   text,
		WebApp: &webapp,
	}
}

// NewInlineKeyboardButtonLoginURL 创建带有文本的内联键盘按钮
// 它转到 LoginURL。
func NewInlineKeyboardButtonLoginURL(text string, loginURL LoginURL) InlineKeyboardButton {
	return InlineKeyboardButton{
		Text:     text,
		LoginURL: &loginURL,
	}
}

// NewInlineKeyboardButtonURL 创建带有文本的内联键盘按钮
// 它转到一个 URL。
func NewInlineKeyboardButtonURL(text, url string) InlineKeyboardButton {
	return InlineKeyboardButton{
		Text: text,
		URL:  &url,
	}
}

// NewInlineKeyboardButtonSwitch 创建一个内联键盘按钮
// 允许用户切换到聊天或返回聊天的文本。
func NewInlineKeyboardButtonSwitch(text, sw string) InlineKeyboardButton {
	return InlineKeyboardButton{
		Text:              text,
		SwitchInlineQuery: &sw,
	}
}

// NewInlineKeyboardRow 创建带有按钮的内联键盘行。
func NewInlineKeyboardRow(buttons ...InlineKeyboardButton) []InlineKeyboardButton {
	var row []InlineKeyboardButton

	row = append(row, buttons...)

	return row
}

// NewInlineKeyboardMarkup 创建一个新的内联键盘。
func NewInlineKeyboardMarkup(rows ...[]InlineKeyboardButton) InlineKeyboardMarkup {
	var keyboard [][]InlineKeyboardButton

	keyboard = append(keyboard, rows...)

	return InlineKeyboardMarkup{
		InlineKeyboard: keyboard,
	}
}

// NewCallback 创建一个新的回调消息。
func NewCallback(id, text string) CallbackConfig {
	return CallbackConfig{
		CallbackQueryID: id,
		Text:            text,
		ShowAlert:       false,
	}
}

// NewCallbackWithAlert 创建一个新的回调消息来发出警报
// 用户。
func NewCallbackWithAlert(id, text string) CallbackConfig {
	return CallbackConfig{
		CallbackQueryID: id,
		Text:            text,
		ShowAlert:       true,
	}
}

// NewInvoice 向用户创建一个新的发票请求。
func NewInvoice(chatID int64, title, description, payload, providerToken, startParameter, currency string, prices []LabeledPrice) InvoiceConfig {
	return InvoiceConfig{
		BaseChat:       BaseChat{ChatID: chatID},
		Title:          title,
		Description:    description,
		Payload:        payload,
		ProviderToken:  providerToken,
		StartParameter: startParameter,
		Currency:       currency,
		Prices:         prices}
}

// NewChatTitle 允许您更新聊天的标题。
func NewChatTitle(chatID int64, title string) SetChatTitleConfig {
	return SetChatTitleConfig{
		ChatID: chatID,
		Title:  title,
	}
}

// NewChatDescription 允许您更新聊天的描述。
func NewChatDescription(chatID int64, description string) SetChatDescriptionConfig {
	return SetChatDescriptionConfig{
		ChatID:      chatID,
		Description: description,
	}
}

// NewChatPhoto 允许您更新聊天照片。
func NewChatPhoto(chatID int64, photo RequestFileData) SetChatPhotoConfig {
	return SetChatPhotoConfig{
		BaseFile: BaseFile{
			BaseChat: BaseChat{
				ChatID: chatID,
			},
			File: photo,
		},
	}
}

// NewDeleteChatPhoto 允许您删除聊天照片。
func NewDeleteChatPhoto(chatID int64) DeleteChatPhotoConfig {
	return DeleteChatPhotoConfig{
		ChatID: chatID,
	}
}

// NewPoll 允许您创建新的民意调查。
func NewPoll(chatID int64, question string, options ...string) SendPollConfig {
	return SendPollConfig{
		BaseChat: BaseChat{
			ChatID: chatID,
		},
		Question:    question,
		Options:     options,
		IsAnonymous: true, // 这是 Telegram 的默认设置。
	}
}

// NewStopPoll 允许您停止投票。
func NewStopPoll(chatID int64, messageID int) StopPollConfig {
	return StopPollConfig{
		BaseEdit{
			ChatID:    chatID,
			MessageID: messageID,
		},
	}
}

// NewDice 允许您发送随机骰子。
func NewDice(chatID int64) DiceConfig {
	return DiceConfig{
		BaseChat: BaseChat{
			ChatID: chatID,
		},
	}
}

// NewDiceWithEmoji 允许您发送多种类型之一的随机掷骰。
//
// 表情符号可能是 🎲 (1-6)、🎯 (1-6) 或 🏀 (1-5)。
func NewDiceWithEmoji(chatID int64, emoji string) DiceConfig {
	return DiceConfig{
		BaseChat: BaseChat{
			ChatID: chatID,
		},
		Emoji: emoji,
	}
}

// NewBotCommandScopeDefault 表示机器人命令的默认范围。
func NewBotCommandScopeDefault() BotCommandScope {
	return BotCommandScope{Type: "default"}
}

// NewBotCommandScopeAllPrivateChats 表示机器人命令的范围，
// 涵盖所有私人聊天。
func NewBotCommandScopeAllPrivateChats() BotCommandScope {
	return BotCommandScope{Type: "all_private_chats"}
}

// NewBotCommandScopeAllGroupChats 代表机器人命令的范围，
// 涵盖所有群聊和超级群聊。
func NewBotCommandScopeAllGroupChats() BotCommandScope {
	return BotCommandScope{Type: "all_group_chats"}
}

// NewBotCommandScopeAllChatAdministrators 代表机器人命令的范围，
// 涵盖所有群聊和超级群聊管理员。
func NewBotCommandScopeAllChatAdministrators() BotCommandScope {
	return BotCommandScope{Type: "all_chat_administrators"}
}

// NewBotCommandScopeChat 代表机器人命令的范围，涵盖
// 具体聊天。
func NewBotCommandScopeChat(chatID int64) BotCommandScope {
	return BotCommandScope{
		Type:   "chat",
		ChatID: chatID,
	}
}

// NewBotCommandScopeChatAdministrators 代表机器人命令的范围，
// 覆盖特定群组或超级群组聊天的所有管理员。
func NewBotCommandScopeChatAdministrators(chatID int64) BotCommandScope {
	return BotCommandScope{
		Type:   "chat_administrators",
		ChatID: chatID,
	}
}

// NewBotCommandScopeChatMember 代表机器人命令的范围，涵盖
// 群组或超级群组聊天的特定成员。
func NewBotCommandScopeChatMember(chatID, userID int64) BotCommandScope {
	return BotCommandScope{
		Type:   "chat_member",
		ChatID: chatID,
		UserID: userID,
	}
}

// NewGetMyCommandsWithScope 允许您设置已注册的命令
// 给定范围。
func NewGetMyCommandsWithScope(scope BotCommandScope) GetMyCommandsConfig {
	return GetMyCommandsConfig{Scope: &scope}
}

// NewGetMyCommandsWithScopeAndLanguage 允许您设置注册的
// 给定范围和语言代码的命令。
func NewGetMyCommandsWithScopeAndLanguage(scope BotCommandScope, languageCode string) GetMyCommandsConfig {
	return GetMyCommandsConfig{Scope: &scope, LanguageCode: languageCode}
}

// NewSetMyCommands 允许您设置已注册的命令。
func NewSetMyCommands(commands ...BotCommand) SetMyCommandsConfig {
	return SetMyCommandsConfig{Commands: commands}
}

// NewSetMyCommandsWithScope 允许您为给定范围设置注册命令。
func NewSetMyCommandsWithScope(scope BotCommandScope, commands ...BotCommand) SetMyCommandsConfig {
	return SetMyCommandsConfig{Commands: commands, Scope: &scope}
}

// NewSetMyCommandsWithScopeAndLanguage 允许您为给定范围设置注册命令
// 和语言代码。
func NewSetMyCommandsWithScopeAndLanguage(scope BotCommandScope, languageCode string, commands ...BotCommand) SetMyCommandsConfig {
	return SetMyCommandsConfig{Commands: commands, Scope: &scope, LanguageCode: languageCode}
}

// NewDeleteMyCommands 允许您删除已注册的命令。
func NewDeleteMyCommands() DeleteMyCommandsConfig {
	return DeleteMyCommandsConfig{}
}

// NewDeleteMyCommandsWithScope 允许您删除给定的已注册命令
// 范围。
func NewDeleteMyCommandsWithScope(scope BotCommandScope) DeleteMyCommandsConfig {
	return DeleteMyCommandsConfig{Scope: &scope}
}

// NewDeleteMyCommandsWithScopeAndLanguage 允许您删除给定的已注册命令
// 范围和语言代码。
func NewDeleteMyCommandsWithScopeAndLanguage(scope BotCommandScope, languageCode string) DeleteMyCommandsConfig {
	return DeleteMyCommandsConfig{Scope: &scope, LanguageCode: languageCode}
}

// ValidateWebAppData 验证通过 Web 应用程序接收到的数据
// https://core.telegram.org/bots/webapps#validating-data-received-via-the-web-app
func ValidateWebAppData(token, telegramInitData string) (bool, error) {
	initData, err := url.ParseQuery(telegramInitData)
	if err != nil {
		return false, fmt.Errorf("error parsing data %w", err)
	}

	dataCheckString := make([]string, 0, len(initData))
	for k, v := range initData {
		if k == "hash" {
			continue
		}
		if len(v) > 0 {
			dataCheckString = append(dataCheckString, fmt.Sprintf("%s=%s", k, v[0]))
		}
	}

	sort.Strings(dataCheckString)

	secret := hmac.New(sha256.New, []byte("WebAppData"))
	secret.Write([]byte(token))

	hHash := hmac.New(sha256.New, secret.Sum(nil))
	hHash.Write([]byte(strings.Join(dataCheckString, "\n")))

	hash := hex.EncodeToString(hHash.Sum(nil))

	if initData.Get("hash") != hash {
		return false, errors.New("hash not equal")
	}

	return true, nil
}

// NewAnswerChatJoinRequestQuery 创建 answerChatJoinRequestQuery 请求。
func NewAnswerChatJoinRequestQuery(argChatJoinRequestQueryID string, argResult string) AnswerChatJoinRequestQueryConfig {
	return AnswerChatJoinRequestQueryConfig{
		ChatJoinRequestQueryID: argChatJoinRequestQueryID,
		Result:                 argResult,
	}
}

// NewAnswerWidgetQuery 创建 answerWidgetQuery 请求。
func NewAnswerWidgetQuery(argWidgetQueryID string) AnswerWidgetQueryConfig {
	return AnswerWidgetQueryConfig{
		WidgetQueryID: argWidgetQueryID,
	}
}

// NewApproveSuggestedPost 创建 approveSuggestedPost 请求。
func NewApproveSuggestedPost(argChatID int64, argMessageID int64) ApproveSuggestedPostConfig {
	return ApproveSuggestedPostConfig{
		ChatID:    argChatID,
		MessageID: argMessageID,
	}
}

// NewCloseForumTopic 创建 closeForumTopic 请求。
func NewCloseForumTopic(argChatID ChatID, argMessageThreadID int64) CloseForumTopicConfig {
	return CloseForumTopicConfig{
		ChatID:          argChatID,
		MessageThreadID: argMessageThreadID,
	}
}

// NewCloseGeneralForumTopic 创建 closeGeneralForumTopic 请求。
func NewCloseGeneralForumTopic(argChatID ChatID) CloseGeneralForumTopicConfig {
	return CloseGeneralForumTopicConfig{
		ChatID: argChatID,
	}
}

// NewConvertGiftToStars 创建 convertGiftToStars 请求。
func NewConvertGiftToStars(argBusinessConnectionID string, argOwnedGiftID string) ConvertGiftToStarsConfig {
	return ConvertGiftToStarsConfig{
		BusinessConnectionID: argBusinessConnectionID,
		OwnedGiftID:          argOwnedGiftID,
	}
}

// NewCopyMessages 创建 copyMessages 请求。
func NewCopyMessages(argChatID ChatID, argFromChatID ChatID, argMessageIds []int64) CopyMessagesConfig {
	return CopyMessagesConfig{
		ChatID:     argChatID,
		FromChatID: argFromChatID,
		MessageIds: argMessageIds,
	}
}

// NewCreateChatSubscriptionInviteLink 创建 createChatSubscriptionInviteLink 请求。
func NewCreateChatSubscriptionInviteLink(argChatID ChatID, argSubscriptionPeriod int64, argSubscriptionPrice int64) CreateChatSubscriptionInviteLinkConfig {
	return CreateChatSubscriptionInviteLinkConfig{
		ChatID:             argChatID,
		SubscriptionPeriod: argSubscriptionPeriod,
		SubscriptionPrice:  argSubscriptionPrice,
	}
}

// NewCreateForumTopic 创建 createForumTopic 请求。
func NewCreateForumTopic(argChatID ChatID, argName string) CreateForumTopicConfig {
	return CreateForumTopicConfig{
		ChatID: argChatID,
		Name:   argName,
	}
}

// NewCreateInvoiceLink 创建 createInvoiceLink 请求。
func NewCreateInvoiceLink(argTitle string, argDescription string, argPayload string, argCurrency string, argPrices []LabeledPrice) CreateInvoiceLinkConfig {
	return CreateInvoiceLinkConfig{
		Title:       argTitle,
		Description: argDescription,
		Payload:     argPayload,
		Currency:    argCurrency,
		Prices:      argPrices,
	}
}

// NewDeclineSuggestedPost 创建 declineSuggestedPost 请求。
func NewDeclineSuggestedPost(argChatID int64, argMessageID int64) DeclineSuggestedPostConfig {
	return DeclineSuggestedPostConfig{
		ChatID:    argChatID,
		MessageID: argMessageID,
	}
}

// NewDeleteAllMessageReactions 创建 deleteAllMessageReactions 请求。
func NewDeleteAllMessageReactions(argChatID ChatID) DeleteAllMessageReactionsConfig {
	return DeleteAllMessageReactionsConfig{
		ChatID: argChatID,
	}
}

// NewDeleteBusinessAccountGift 创建 deleteBusinessAccountGift 请求。
func NewDeleteBusinessAccountGift(argBusinessConnectionID string, argOwnedGiftID string) DeleteBusinessAccountGiftConfig {
	return DeleteBusinessAccountGiftConfig{
		BusinessConnectionID: argBusinessConnectionID,
		OwnedGiftID:          argOwnedGiftID,
	}
}

// NewDeleteBusinessMessages 创建 deleteBusinessMessages 请求。
func NewDeleteBusinessMessages(argBusinessConnectionID string, argMessageIds []int64) DeleteBusinessMessagesConfig {
	return DeleteBusinessMessagesConfig{
		BusinessConnectionID: argBusinessConnectionID,
		MessageIds:           argMessageIds,
	}
}

// NewDeleteEphemeralMessage 创建 deleteEphemeralMessage 请求。
func NewDeleteEphemeralMessage(argChatID ChatID, argReceiverUserID int64, argEphemeralMessageID int64) DeleteEphemeralMessageConfig {
	return DeleteEphemeralMessageConfig{
		ChatID:             argChatID,
		ReceiverUserID:     argReceiverUserID,
		EphemeralMessageID: argEphemeralMessageID,
	}
}

// NewDeleteForumTopic 创建 deleteForumTopic 请求。
func NewDeleteForumTopic(argChatID ChatID, argMessageThreadID int64) DeleteForumTopicConfig {
	return DeleteForumTopicConfig{
		ChatID:          argChatID,
		MessageThreadID: argMessageThreadID,
	}
}

// NewDeleteMessageReaction 创建 deleteMessageReaction 请求。
func NewDeleteMessageReaction(argChatID ChatID, argMessageID int64) DeleteMessageReactionConfig {
	return DeleteMessageReactionConfig{
		ChatID:    argChatID,
		MessageID: argMessageID,
	}
}

// NewDeleteMessages 创建 deleteMessages 请求。
func NewDeleteMessages(argChatID ChatID, argMessageIds []int64) DeleteMessagesConfig {
	return DeleteMessagesConfig{
		ChatID:     argChatID,
		MessageIds: argMessageIds,
	}
}

// NewDeleteStickerSet 创建 deleteStickerSet 请求。
func NewDeleteStickerSet(argName string) DeleteStickerSetConfig {
	return DeleteStickerSetConfig{
		Name: argName,
	}
}

// NewDeleteStory 创建 deleteStory 请求。
func NewDeleteStory(argBusinessConnectionID string, argStoryID int64) DeleteStoryConfig {
	return DeleteStoryConfig{
		BusinessConnectionID: argBusinessConnectionID,
		StoryID:              argStoryID,
	}
}

// NewEditChatSubscriptionInviteLink 创建 editChatSubscriptionInviteLink 请求。
func NewEditChatSubscriptionInviteLink(argChatID ChatID, argInviteLink string) EditChatSubscriptionInviteLinkConfig {
	return EditChatSubscriptionInviteLinkConfig{
		ChatID:     argChatID,
		InviteLink: argInviteLink,
	}
}

// NewEditEphemeralMessageCaption 创建 editEphemeralMessageCaption 请求。
func NewEditEphemeralMessageCaption(argChatID ChatID, argReceiverUserID int64, argEphemeralMessageID int64) EditEphemeralMessageCaptionConfig {
	return EditEphemeralMessageCaptionConfig{
		ChatID:             argChatID,
		ReceiverUserID:     argReceiverUserID,
		EphemeralMessageID: argEphemeralMessageID,
	}
}

// NewEditEphemeralMessageMedia 创建 editEphemeralMessageMedia 请求。
func NewEditEphemeralMessageMedia(argChatID ChatID, argReceiverUserID int64, argEphemeralMessageID int64, argMedia InputMedia) EditEphemeralMessageMediaConfig {
	return EditEphemeralMessageMediaConfig{
		ChatID:             argChatID,
		ReceiverUserID:     argReceiverUserID,
		EphemeralMessageID: argEphemeralMessageID,
		Media:              argMedia,
	}
}

// NewEditEphemeralMessageReplyMarkup 创建 editEphemeralMessageReplyMarkup 请求。
func NewEditEphemeralMessageReplyMarkup(argChatID ChatID, argReceiverUserID int64, argEphemeralMessageID int64) EditEphemeralMessageReplyMarkupConfig {
	return EditEphemeralMessageReplyMarkupConfig{
		ChatID:             argChatID,
		ReceiverUserID:     argReceiverUserID,
		EphemeralMessageID: argEphemeralMessageID,
	}
}

// NewEditEphemeralMessageText 创建 editEphemeralMessageText 请求。
func NewEditEphemeralMessageText(argChatID ChatID, argReceiverUserID int64, argEphemeralMessageID int64, argText string) EditEphemeralMessageTextConfig {
	return EditEphemeralMessageTextConfig{
		ChatID:             argChatID,
		ReceiverUserID:     argReceiverUserID,
		EphemeralMessageID: argEphemeralMessageID,
		Text:               argText,
	}
}

// NewEditForumTopic 创建 editForumTopic 请求。
func NewEditForumTopic(argChatID ChatID, argMessageThreadID int64) EditForumTopicConfig {
	return EditForumTopicConfig{
		ChatID:          argChatID,
		MessageThreadID: argMessageThreadID,
	}
}

// NewEditGeneralForumTopic 创建 editGeneralForumTopic 请求。
func NewEditGeneralForumTopic(argChatID ChatID, argName string) EditGeneralForumTopicConfig {
	return EditGeneralForumTopicConfig{
		ChatID: argChatID,
		Name:   argName,
	}
}

// NewEditMessageChecklist 创建 editMessageChecklist 请求。
func NewEditMessageChecklist(argBusinessConnectionID string, argChatID ChatID, argMessageID int64, argChecklist InputChecklist) EditMessageChecklistConfig {
	return EditMessageChecklistConfig{
		BusinessConnectionID: argBusinessConnectionID,
		ChatID:               argChatID,
		MessageID:            argMessageID,
		Checklist:            argChecklist,
	}
}

// NewEditMessageWidgetData 创建 editMessageWidgetData 请求，用于编辑普通消息中的小组件数据。
func NewEditMessageWidgetData(argChatID ChatID, argMessageID int64) EditMessageWidgetDataConfig {
	return EditMessageWidgetDataConfig{
		ChatID:    &argChatID,
		MessageID: &argMessageID,
	}
}

// NewEditInlineMessageWidgetData 创建 editMessageWidgetData 请求，用于编辑内联消息中的小组件数据。
func NewEditInlineMessageWidgetData(argInlineMessageID string) EditMessageWidgetDataConfig {
	return EditMessageWidgetDataConfig{
		InlineMessageID: &argInlineMessageID,
	}
}

// NewEditSharedWidgetData 创建 editSharedWidgetData 请求。
func NewEditSharedWidgetData(argWidgetID string, argPublicData string) EditSharedWidgetDataConfig {
	return EditSharedWidgetDataConfig{
		WidgetID:   argWidgetID,
		PublicData: argPublicData,
	}
}

// NewEditStory 创建 editStory 请求。
func NewEditStory(argBusinessConnectionID string, argStoryID int64, argContent InputStoryContent) EditStoryConfig {
	return EditStoryConfig{
		BusinessConnectionID: argBusinessConnectionID,
		StoryID:              argStoryID,
		Content:              argContent,
	}
}

// NewEditUserStarSubscription 创建 editUserStarSubscription 请求。
func NewEditUserStarSubscription(argUserID int64, argTelegramPaymentChargeID string, argIsCanceled bool) EditUserStarSubscriptionConfig {
	return EditUserStarSubscriptionConfig{
		UserID:                  argUserID,
		TelegramPaymentChargeID: argTelegramPaymentChargeID,
		IsCanceled:              argIsCanceled,
	}
}

// NewForwardMessages 创建 forwardMessages 请求。
func NewForwardMessages(argChatID ChatID, argFromChatID ChatID, argMessageIds []int64) ForwardMessagesConfig {
	return ForwardMessagesConfig{
		ChatID:     argChatID,
		FromChatID: argFromChatID,
		MessageIds: argMessageIds,
	}
}

// NewGetAvailableGifts 创建 getAvailableGifts 请求。
func NewGetAvailableGifts() GetAvailableGiftsConfig {
	return GetAvailableGiftsConfig{}
}

// NewGetBusinessAccountGifts 创建 getBusinessAccountGifts 请求。
func NewGetBusinessAccountGifts(argBusinessConnectionID string) GetBusinessAccountGiftsConfig {
	return GetBusinessAccountGiftsConfig{
		BusinessConnectionID: argBusinessConnectionID,
	}
}

// NewGetBusinessAccountStarBalance 创建 getBusinessAccountStarBalance 请求。
func NewGetBusinessAccountStarBalance(argBusinessConnectionID string) GetBusinessAccountStarBalanceConfig {
	return GetBusinessAccountStarBalanceConfig{
		BusinessConnectionID: argBusinessConnectionID,
	}
}

// NewGetBusinessConnection 创建 getBusinessConnection 请求。
func NewGetBusinessConnection(argBusinessConnectionID string) GetBusinessConnectionConfig {
	return GetBusinessConnectionConfig{
		BusinessConnectionID: argBusinessConnectionID,
	}
}

// NewGetChatGifts 创建 getChatGifts 请求。
func NewGetChatGifts(argChatID ChatID) GetChatGiftsConfig {
	return GetChatGiftsConfig{
		ChatID: argChatID,
	}
}

// NewGetChatMemberCount 创建 getChatMemberCount 请求。
func NewGetChatMemberCount(argChatID ChatID) GetChatMemberCountConfig {
	return GetChatMemberCountConfig{
		ChatID: argChatID,
	}
}

// NewGetChatShareThemeBackdrops 创建 getChatShareThemeBackdrops 请求。
func NewGetChatShareThemeBackdrops() GetChatShareThemeBackdropsConfig {
	return GetChatShareThemeBackdropsConfig{}
}

// NewGetCustomEmojiStickers 创建 getCustomEmojiStickers 请求。
func NewGetCustomEmojiStickers(argCustomEmojiIds []string) GetCustomEmojiStickersConfig {
	return GetCustomEmojiStickersConfig{
		CustomEmojiIds: argCustomEmojiIds,
	}
}

// NewGetForumTopicIconStickers 创建 getForumTopicIconStickers 请求。
func NewGetForumTopicIconStickers() GetForumTopicIconStickersConfig {
	return GetForumTopicIconStickersConfig{}
}

// NewGetManagedBotAccessSettings 创建 getManagedBotAccessSettings 请求。
func NewGetManagedBotAccessSettings(argUserID int64) GetManagedBotAccessSettingsConfig {
	return GetManagedBotAccessSettingsConfig{
		UserID: argUserID,
	}
}

// NewGetManagedBotToken 创建 getManagedBotToken 请求。
func NewGetManagedBotToken(argUserID int64) GetManagedBotTokenConfig {
	return GetManagedBotTokenConfig{
		UserID: argUserID,
	}
}

// NewGetMyDescription 创建 getMyDescription 请求。
func NewGetMyDescription() GetMyDescriptionConfig {
	return GetMyDescriptionConfig{}
}

// NewGetMyName 创建 getMyName 请求。
func NewGetMyName() GetMyNameConfig {
	return GetMyNameConfig{}
}

// NewGetMyShortDescription 创建 getMyShortDescription 请求。
func NewGetMyShortDescription() GetMyShortDescriptionConfig {
	return GetMyShortDescriptionConfig{}
}

// NewGetMyStarBalance 创建 getMyStarBalance 请求。
func NewGetMyStarBalance() GetMyStarBalanceConfig {
	return GetMyStarBalanceConfig{}
}

// NewGetStarTransactions 创建 getStarTransactions 请求。
func NewGetStarTransactions() GetStarTransactionsConfig {
	return GetStarTransactionsConfig{}
}

// NewGetUniqueGift 创建 getUniqueGift 请求。
func NewGetUniqueGift(argName string) GetUniqueGiftConfig {
	return GetUniqueGiftConfig{
		Name: argName,
	}
}

// NewGetUserChatBoosts 创建 getUserChatBoosts 请求。
func NewGetUserChatBoosts(argChatID ChatID, argUserID int64) GetUserChatBoostsConfig {
	return GetUserChatBoostsConfig{
		ChatID: argChatID,
		UserID: argUserID,
	}
}

// NewGetUserGifts 创建 getUserGifts 请求。
func NewGetUserGifts(argUserID int64) GetUserGiftsConfig {
	return GetUserGiftsConfig{
		UserID: argUserID,
	}
}

// NewGetUserPersonalChatMessages 创建 getUserPersonalChatMessages 请求。
func NewGetUserPersonalChatMessages(argUserID int64, argLimit int64) GetUserPersonalChatMessagesConfig {
	return GetUserPersonalChatMessagesConfig{
		UserID: argUserID,
		Limit:  argLimit,
	}
}

// NewGetUserProfileAudios 创建 getUserProfileAudios 请求。
func NewGetUserProfileAudios(argUserID int64) GetUserProfileAudiosConfig {
	return GetUserProfileAudiosConfig{
		UserID: argUserID,
	}
}

// NewGiftPremiumSubscription 创建 giftPremiumSubscription 请求。
func NewGiftPremiumSubscription(argUserID int64, argMonthCount int64, argStarCount int64) GiftPremiumSubscriptionConfig {
	return GiftPremiumSubscriptionConfig{
		UserID:     argUserID,
		MonthCount: argMonthCount,
		StarCount:  argStarCount,
	}
}

// NewHideGeneralForumTopic 创建 hideGeneralForumTopic 请求。
func NewHideGeneralForumTopic(argChatID ChatID) HideGeneralForumTopicConfig {
	return HideGeneralForumTopicConfig{
		ChatID: argChatID,
	}
}

// NewPostStory 创建 postStory 请求。
func NewPostStory(argBusinessConnectionID string, argContent InputStoryContent, argActivePeriod int64) PostStoryConfig {
	return PostStoryConfig{
		BusinessConnectionID: argBusinessConnectionID,
		Content:              argContent,
		ActivePeriod:         argActivePeriod,
	}
}

// NewReadBusinessMessage 创建 readBusinessMessage 请求。
func NewReadBusinessMessage(argBusinessConnectionID string, argChatID int64, argMessageID int64) ReadBusinessMessageConfig {
	return ReadBusinessMessageConfig{
		BusinessConnectionID: argBusinessConnectionID,
		ChatID:               argChatID,
		MessageID:            argMessageID,
	}
}

// NewRefundStarPayment 创建 refundStarPayment 请求。
func NewRefundStarPayment(argUserID int64, argTelegramPaymentChargeID string) RefundStarPaymentConfig {
	return RefundStarPaymentConfig{
		UserID:                  argUserID,
		TelegramPaymentChargeID: argTelegramPaymentChargeID,
	}
}

// NewRemoveBusinessAccountProfilePhoto 创建 removeBusinessAccountProfilePhoto 请求。
func NewRemoveBusinessAccountProfilePhoto(argBusinessConnectionID string) RemoveBusinessAccountProfilePhotoConfig {
	return RemoveBusinessAccountProfilePhotoConfig{
		BusinessConnectionID: argBusinessConnectionID,
	}
}

// NewRemoveChatVerification 创建 removeChatVerification 请求。
func NewRemoveChatVerification(argChatID ChatID) RemoveChatVerificationConfig {
	return RemoveChatVerificationConfig{
		ChatID: argChatID,
	}
}

// NewRemoveMyProfilePhoto 创建 removeMyProfilePhoto 请求。
func NewRemoveMyProfilePhoto() RemoveMyProfilePhotoConfig {
	return RemoveMyProfilePhotoConfig{}
}

// NewRemoveUserVerification 创建 removeUserVerification 请求。
func NewRemoveUserVerification(argUserID int64) RemoveUserVerificationConfig {
	return RemoveUserVerificationConfig{
		UserID: argUserID,
	}
}

// NewReopenForumTopic 创建 reopenForumTopic 请求。
func NewReopenForumTopic(argChatID ChatID, argMessageThreadID int64) ReopenForumTopicConfig {
	return ReopenForumTopicConfig{
		ChatID:          argChatID,
		MessageThreadID: argMessageThreadID,
	}
}

// NewReopenGeneralForumTopic 创建 reopenGeneralForumTopic 请求。
func NewReopenGeneralForumTopic(argChatID ChatID) ReopenGeneralForumTopicConfig {
	return ReopenGeneralForumTopicConfig{
		ChatID: argChatID,
	}
}

// NewReplaceManagedBotToken 创建 replaceManagedBotToken 请求。
func NewReplaceManagedBotToken(argUserID int64) ReplaceManagedBotTokenConfig {
	return ReplaceManagedBotTokenConfig{
		UserID: argUserID,
	}
}

// NewReplaceStickerInSet 创建 replaceStickerInSet 请求。
func NewReplaceStickerInSet(argUserID int64, argName string, argOldSticker string, argSticker InputSticker) ReplaceStickerInSetConfig {
	return ReplaceStickerInSetConfig{
		UserID:     argUserID,
		Name:       argName,
		OldSticker: argOldSticker,
		Sticker:    argSticker,
	}
}

// NewRepostStory 创建 repostStory 请求。
func NewRepostStory(argBusinessConnectionID string, argFromChatID int64, argFromStoryID int64, argActivePeriod int64) RepostStoryConfig {
	return RepostStoryConfig{
		BusinessConnectionID: argBusinessConnectionID,
		FromChatID:           argFromChatID,
		FromStoryID:          argFromStoryID,
		ActivePeriod:         argActivePeriod,
	}
}

// NewSavePreparedInlineMessage 创建 savePreparedInlineMessage 请求。
func NewSavePreparedInlineMessage(argUserID int64, argResult InlineQueryResult) SavePreparedInlineMessageConfig {
	return SavePreparedInlineMessageConfig{
		UserID: argUserID,
		Result: argResult,
	}
}

// NewSavePreparedKeyboardButton 创建 savePreparedKeyboardButton 请求。
func NewSavePreparedKeyboardButton(argUserID int64, argButton KeyboardButton) SavePreparedKeyboardButtonConfig {
	return SavePreparedKeyboardButtonConfig{
		UserID: argUserID,
		Button: argButton,
	}
}

// NewSendChatJoinRequestWebApp 创建 sendChatJoinRequestWebApp 请求。
func NewSendChatJoinRequestWebApp(argChatJoinRequestQueryID string, argWebAppURL string) SendChatJoinRequestWebAppConfig {
	return SendChatJoinRequestWebAppConfig{
		ChatJoinRequestQueryID: argChatJoinRequestQueryID,
		WebAppURL:              argWebAppURL,
	}
}

// NewSendChecklist 创建 sendChecklist 请求。
func NewSendChecklist(argBusinessConnectionID string, argChatID ChatID, argChecklist InputChecklist) SendChecklistConfig {
	return SendChecklistConfig{
		BusinessConnectionID: argBusinessConnectionID,
		ChatID:               argChatID,
		Checklist:            argChecklist,
	}
}

// NewSendGift 创建 sendGift 请求。
func NewSendGift(argGiftID string) SendGiftConfig {
	return SendGiftConfig{
		GiftID: argGiftID,
	}
}

// NewSendLivePhoto 创建 sendLivePhoto 请求。
func NewSendLivePhoto(argChatID ChatID, argLivePhoto RequestFileData, argPhoto RequestFileData) SendLivePhotoConfig {
	return SendLivePhotoConfig{
		ChatID:    argChatID,
		LivePhoto: argLivePhoto,
		Photo:     argPhoto,
	}
}

// NewSendMessageDraft 创建 sendMessageDraft 请求。
func NewSendMessageDraft(argChatID int64, argDraftID int64) SendMessageDraftConfig {
	return SendMessageDraftConfig{
		ChatID:  argChatID,
		DraftID: argDraftID,
	}
}

// NewSendPaidMedia 创建 sendPaidMedia 请求。
func NewSendPaidMedia(argChatID ChatID, argStarCount int64, argMedia []InputPaidMedia) SendPaidMediaConfig {
	return SendPaidMediaConfig{
		ChatID:    argChatID,
		StarCount: argStarCount,
		Media:     argMedia,
	}
}

// NewSendRichMessage 创建 sendRichMessage 请求。
func NewSendRichMessage(argChatID ChatID, argRichMessage InputRichMessage) SendRichMessageConfig {
	return SendRichMessageConfig{
		ChatID:      argChatID,
		RichMessage: argRichMessage,
	}
}

// NewSendRichMessageDraft 创建 sendRichMessageDraft 请求。
func NewSendRichMessageDraft(argChatID int64, argDraftID int64, argRichMessage InputRichMessage) SendRichMessageDraftConfig {
	return SendRichMessageDraftConfig{
		ChatID:      argChatID,
		DraftID:     argDraftID,
		RichMessage: argRichMessage,
	}
}

// NewSendSharedWidget 创建 sendSharedWidget 请求。
func NewSendSharedWidget(argChatID ChatID, argWidgetID string) SendSharedWidgetConfig {
	return SendSharedWidgetConfig{
		ChatID:   argChatID,
		WidgetID: argWidgetID,
	}
}

// NewSendWidget 创建 sendWidget 请求。
func NewSendWidget(argChatID ChatID, argHTML string) SendWidgetConfig {
	return SendWidgetConfig{
		ChatID: argChatID,
		HTML:   argHTML,
	}
}

// NewSetBusinessAccountBio 创建 setBusinessAccountBio 请求。
func NewSetBusinessAccountBio(argBusinessConnectionID string) SetBusinessAccountBioConfig {
	return SetBusinessAccountBioConfig{
		BusinessConnectionID: argBusinessConnectionID,
	}
}

// NewSetBusinessAccountGiftSettings 创建 setBusinessAccountGiftSettings 请求。
func NewSetBusinessAccountGiftSettings(argBusinessConnectionID string, argShowGiftButton bool, argAcceptedGiftTypes AcceptedGiftTypes) SetBusinessAccountGiftSettingsConfig {
	return SetBusinessAccountGiftSettingsConfig{
		BusinessConnectionID: argBusinessConnectionID,
		ShowGiftButton:       argShowGiftButton,
		AcceptedGiftTypes:    argAcceptedGiftTypes,
	}
}

// NewSetBusinessAccountName 创建 setBusinessAccountName 请求。
func NewSetBusinessAccountName(argBusinessConnectionID string, argFirstName string) SetBusinessAccountNameConfig {
	return SetBusinessAccountNameConfig{
		BusinessConnectionID: argBusinessConnectionID,
		FirstName:            argFirstName,
	}
}

// NewSetBusinessAccountProfilePhoto 创建 setBusinessAccountProfilePhoto 请求。
func NewSetBusinessAccountProfilePhoto(argBusinessConnectionID string, argPhoto InputProfilePhoto) SetBusinessAccountProfilePhotoConfig {
	return SetBusinessAccountProfilePhotoConfig{
		BusinessConnectionID: argBusinessConnectionID,
		Photo:                argPhoto,
	}
}

// NewSetBusinessAccountUsername 创建 setBusinessAccountUsername 请求。
func NewSetBusinessAccountUsername(argBusinessConnectionID string) SetBusinessAccountUsernameConfig {
	return SetBusinessAccountUsernameConfig{
		BusinessConnectionID: argBusinessConnectionID,
	}
}

// NewSetCustomEmojiStickerSetThumbnail 创建 setCustomEmojiStickerSetThumbnail 请求。
func NewSetCustomEmojiStickerSetThumbnail(argName string) SetCustomEmojiStickerSetThumbnailConfig {
	return SetCustomEmojiStickerSetThumbnailConfig{
		Name: argName,
	}
}

// NewSetManagedBotAccessSettings 创建 setManagedBotAccessSettings 请求。
func NewSetManagedBotAccessSettings(argUserID int64, argIsAccessRestricted bool) SetManagedBotAccessSettingsConfig {
	return SetManagedBotAccessSettingsConfig{
		UserID:             argUserID,
		IsAccessRestricted: argIsAccessRestricted,
	}
}

// NewSetMessageReaction 创建 setMessageReaction 请求。
func NewSetMessageReaction(argChatID ChatID, argMessageID int64) SetMessageReactionConfig {
	return SetMessageReactionConfig{
		ChatID:    argChatID,
		MessageID: argMessageID,
	}
}

// NewSetMyDescription 创建 setMyDescription 请求。
func NewSetMyDescription() SetMyDescriptionConfig {
	return SetMyDescriptionConfig{}
}

// NewSetMyName 创建 setMyName 请求。
func NewSetMyName() SetMyNameConfig {
	return SetMyNameConfig{}
}

// NewSetMyProfilePhoto 创建 setMyProfilePhoto 请求。
func NewSetMyProfilePhoto(argPhoto InputProfilePhoto) SetMyProfilePhotoConfig {
	return SetMyProfilePhotoConfig{
		Photo: argPhoto,
	}
}

// NewSetMySettings 创建 setMySettings 请求。所有设置均为可选，未设置的字段保持不变。
func NewSetMySettings() SetMySettingsConfig {
	return SetMySettingsConfig{}
}

// NewSetMyShortDescription 创建 setMyShortDescription 请求。
func NewSetMyShortDescription() SetMyShortDescriptionConfig {
	return SetMyShortDescriptionConfig{}
}

// NewSetPassportDataErrors 创建 setPassportDataErrors 请求。
func NewSetPassportDataErrors(argUserID int64, argErrors []PassportElementError) SetPassportDataErrorsConfig {
	return SetPassportDataErrorsConfig{
		UserID: argUserID,
		Errors: argErrors,
	}
}

// NewSetStickerEmojiList 创建 setStickerEmojiList 请求。
func NewSetStickerEmojiList(argSticker string, argEmojiList []string) SetStickerEmojiListConfig {
	return SetStickerEmojiListConfig{
		Sticker:   argSticker,
		EmojiList: argEmojiList,
	}
}

// NewSetStickerKeywords 创建 setStickerKeywords 请求。
func NewSetStickerKeywords(argSticker string) SetStickerKeywordsConfig {
	return SetStickerKeywordsConfig{
		Sticker: argSticker,
	}
}

// NewSetStickerMaskPosition 创建 setStickerMaskPosition 请求。
func NewSetStickerMaskPosition(argSticker string) SetStickerMaskPositionConfig {
	return SetStickerMaskPositionConfig{
		Sticker: argSticker,
	}
}

// NewSetStickerSetThumbnail 创建 setStickerSetThumbnail 请求。
func NewSetStickerSetThumbnail(argName string, argUserID int64, argFormat string) SetStickerSetThumbnailConfig {
	return SetStickerSetThumbnailConfig{
		Name:   argName,
		UserID: argUserID,
		Format: argFormat,
	}
}

// NewSetStickerSetTitle 创建 setStickerSetTitle 请求。
func NewSetStickerSetTitle(argName string, argTitle string) SetStickerSetTitleConfig {
	return SetStickerSetTitleConfig{
		Name:  argName,
		Title: argTitle,
	}
}

// NewSetUserEmojiStatus 创建 setUserEmojiStatus 请求。
func NewSetUserEmojiStatus(argUserID int64) SetUserEmojiStatusConfig {
	return SetUserEmojiStatusConfig{
		UserID: argUserID,
	}
}

// NewTransferBusinessAccountStars 创建 transferBusinessAccountStars 请求。
func NewTransferBusinessAccountStars(argBusinessConnectionID string, argStarCount int64) TransferBusinessAccountStarsConfig {
	return TransferBusinessAccountStarsConfig{
		BusinessConnectionID: argBusinessConnectionID,
		StarCount:            argStarCount,
	}
}

// NewTransferGift 创建 transferGift 请求。
func NewTransferGift(argBusinessConnectionID string, argOwnedGiftID string, argNewOwnerChatID int64) TransferGiftConfig {
	return TransferGiftConfig{
		BusinessConnectionID: argBusinessConnectionID,
		OwnedGiftID:          argOwnedGiftID,
		NewOwnerChatID:       argNewOwnerChatID,
	}
}

// NewUnhideGeneralForumTopic 创建 unhideGeneralForumTopic 请求。
func NewUnhideGeneralForumTopic(argChatID ChatID) UnhideGeneralForumTopicConfig {
	return UnhideGeneralForumTopicConfig{
		ChatID: argChatID,
	}
}

// NewUnpinAllForumTopicMessages 创建 unpinAllForumTopicMessages 请求。
func NewUnpinAllForumTopicMessages(argChatID ChatID, argMessageThreadID int64) UnpinAllForumTopicMessagesConfig {
	return UnpinAllForumTopicMessagesConfig{
		ChatID:          argChatID,
		MessageThreadID: argMessageThreadID,
	}
}

// NewUnpinAllGeneralForumTopicMessages 创建 unpinAllGeneralForumTopicMessages 请求。
func NewUnpinAllGeneralForumTopicMessages(argChatID ChatID) UnpinAllGeneralForumTopicMessagesConfig {
	return UnpinAllGeneralForumTopicMessagesConfig{
		ChatID: argChatID,
	}
}

// NewUpgradeGift 创建 upgradeGift 请求。
func NewUpgradeGift(argBusinessConnectionID string, argOwnedGiftID string) UpgradeGiftConfig {
	return UpgradeGiftConfig{
		BusinessConnectionID: argBusinessConnectionID,
		OwnedGiftID:          argOwnedGiftID,
	}
}

// NewVerifyChat 创建 verifyChat 请求。
func NewVerifyChat(argChatID ChatID) VerifyChatConfig {
	return VerifyChatConfig{
		ChatID: argChatID,
	}
}

// NewVerifyUser 创建 verifyUser 请求。
func NewVerifyUser(argUserID int64) VerifyUserConfig {
	return VerifyUserConfig{
		UserID: argUserID,
	}
}
