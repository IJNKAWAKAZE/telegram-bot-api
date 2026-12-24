package tgbotapi

import "fmt"

// 富消息（sendRichMessage）可以在一条消息里放标题、列表、表格、折叠块和多个媒体，
// 文字最多 32768 个字符，媒体最多 50 个，适合发长文。
//
// 最省事的写法是用 HTML 描述内容，媒体用 tg://photo?id=<编号> 这样的链接引用：
//
//	html := `<p>正文</p>` +
//		`<blockquote expandable>很长的内容，默认折叠</blockquote>` +
//		`<tg-collage><img src="tg://photo?id=a"/><img src="tg://photo?id=b"/></tg-collage>`
//	bot.SendRichTo(chatID, html, []InputRichMessageMedia{
//		RichPhoto("a", FileBytes{Name: "a.png", Bytes: picA}),
//		RichPhoto("b", FileBytes{Name: "b.png", Bytes: picB}),
//	})
//
// 支持的标签见 https://core.telegram.org/bots/api#rich-html-style 。
// 正文里的文字要先用 EscapeHTML 转义。

// MaxRichMessageLength 是富消息文字的最大长度（UTF-8 字符数）。
const MaxRichMessageLength = 32768

// MaxRichMessageMedia 是一条富消息最多能带的媒体数量。
const MaxRichMessageMedia = 50

// RichPhoto 是富消息里的一张图片，在 HTML 里用 tg://photo?id=<id> 引用。
// id 只能包含字母、数字、_ 和 -，最长 64 个字符。
func RichPhoto(id string, file RequestFileData) InputRichMessageMedia {
	return InputRichMessageMedia{ID: id, Media: InputRichMessageMediaValue{Value: NewInputMediaPhoto(file)}}
}

// RichVideo 是富消息里的一个视频，在 HTML 里用 tg://video?id=<id> 引用。
func RichVideo(id string, file RequestFileData) InputRichMessageMedia {
	return InputRichMessageMedia{ID: id, Media: InputRichMessageMediaValue{Value: NewInputMediaVideo(file)}}
}

// RichDocument 是富消息里的一个文件，在 HTML 里用 tg://document?id=<id> 引用。
func RichDocument(id string, file RequestFileData) InputRichMessageMedia {
	return InputRichMessageMedia{ID: id, Media: InputRichMessageMediaValue{Value: NewInputMediaDocument(file)}}
}

// SendRichTo 向指定聊天发送一条用 HTML 描述的富消息，media 是 HTML 里引用到的媒体，没有时传 nil。
func (b *Bot) SendRichTo(chatID int64, html string, media []InputRichMessageMedia, opts ...SendOption) (Message, error) {
	o := collectOptions(opts)
	if o.err != nil {
		return Message{}, o.err
	}
	if len(media) > MaxRichMessageMedia {
		return Message{}, fmt.Errorf("tgbotapi: rich message has %d media, at most %d allowed", len(media), MaxRichMessageMedia)
	}
	config := SendRichMessageConfig{
		ChatID:      ChatID{Value: chatID},
		RichMessage: InputRichMessage{Html: &html},
	}
	if len(media) > 0 {
		config.RichMessage.Media = &media
	}
	if o.replyTo != 0 {
		config.ReplyParameters = &ReplyParameters{MessageID: &o.replyTo}
	}
	if o.markup != nil {
		config.ReplyMarkup = &ReplyMarkup{Value: o.markup}
	}
	if o.silent {
		config.DisableNotification = &o.silent
	}
	if o.protect {
		config.ProtectContent = &o.protect
	}
	return b.sendWith(config, chatID, o)
}

// SendRich 向当前聊天发送富消息，用法见 SendRichTo。
func (c *Context) SendRich(html string, media []InputRichMessageMedia, opts ...SendOption) (Message, error) {
	chatID, err := c.requireChat()
	if err != nil {
		return Message{}, err
	}
	return c.Bot.SendRichTo(chatID, html, media, opts...)
}

// ReplyRich 用富消息回复当前消息，用法见 SendRichTo。
func (c *Context) ReplyRich(html string, media []InputRichMessageMedia, opts ...SendOption) (Message, error) {
	chatID, err := c.requireChat()
	if err != nil {
		return Message{}, err
	}
	return c.Bot.SendRichTo(chatID, html, media, c.replyOptions(opts)...)
}

// 下面是上传文件的处理。富消息的 media 列表里如果有需要上传的文件（FileBytes、FilePath 等），
// 请求里对应的位置要换成 attach://file-N，文件本身作为表单的一部分一起上传，和相册的做法一样。
// 只处理 InputRichMessage.Media；用 Blocks 逐块描述消息时，块里的媒体只能用 file_id 或网址。

// richMessageForParams 返回把待上传文件换成 attach:// 引用后的消息，不修改原来的 message。
func richMessageForParams(message InputRichMessage) InputRichMessage {
	if message.Media == nil {
		return message
	}
	prepared := make([]InputRichMessageMedia, len(*message.Media))
	for i, item := range *message.Media {
		// 不认识的媒体类型返回 nil，这时保持原样
		if param := prepareInputMediaParam(richMediaValue(item), i); param != nil {
			item.Media.Value = param
		}
		prepared[i] = item
	}
	message.Media = &prepared
	return message
}

func (config SendRichMessageConfig) files() []RequestFile {
	if config.RichMessage.Media == nil {
		return nil
	}
	var files []RequestFile
	for i, item := range *config.RichMessage.Media {
		files = append(files, prepareInputMediaFile(richMediaValue(item), i)...)
	}
	return files
}

// richMediaValue 取出媒体的值。prepareInputMedia* 只认值类型，这里把指针解开。
func richMediaValue(item InputRichMessageMedia) any {
	switch m := item.Media.Value.(type) {
	case *InputMediaPhoto:
		return *m
	case *InputMediaVideo:
		return *m
	case *InputMediaDocument:
		return *m
	case *InputMediaAudio:
		return *m
	case *InputMediaAnimation:
		return *m
	}
	return item.Media.Value
}
