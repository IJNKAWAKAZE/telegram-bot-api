package tgbotapi

import (
	"fmt"
	"strconv"
	"strings"
)

// MaxCallbackDataLength 是 Telegram 允许的 callback_data 最大字节数。
const MaxCallbackDataLength = 64

// Keyboard 以链式调用构建内联键盘，并在构建时检查回调数据是否合法。
//
//	kb := tgbotapi.NewKeyboard().
//		Row(tgbotapi.Btn("签到", "sign", uid).For(userID)).
//		Row(tgbotapi.URLBtn("官网", "https://example.com"))
type Keyboard struct {
	rows [][]Button
}

// NewKeyboard 创建一个空的内联键盘构建器。
func NewKeyboard() *Keyboard {
	return &Keyboard{}
}

// Row 追加一行按钮，空行会被忽略。
func (k *Keyboard) Row(buttons ...Button) *Keyboard {
	if len(buttons) > 0 {
		k.rows = append(k.rows, buttons)
	}
	return k
}

// Grid 把按钮按每行 perRow 个排列追加到键盘中。
func (k *Keyboard) Grid(perRow int, buttons ...Button) *Keyboard {
	if perRow <= 0 {
		perRow = 1
	}
	for len(buttons) > 0 {
		n := perRow
		if n > len(buttons) {
			n = len(buttons)
		}
		k.Row(buttons[:n]...)
		buttons = buttons[n:]
	}
	return k
}

// Build 生成 InlineKeyboardMarkup；任一回调数据含逗号或超过 64 字节时返回错误。
func (k *Keyboard) Build() (InlineKeyboardMarkup, error) {
	rows := make([][]InlineKeyboardButton, 0, len(k.rows))
	for _, row := range k.rows {
		built := make([]InlineKeyboardButton, 0, len(row))
		for _, b := range row {
			button, err := b.build()
			if err != nil {
				return InlineKeyboardMarkup{}, err
			}
			built = append(built, button)
		}
		rows = append(rows, built)
	}
	return InlineKeyboardMarkup{InlineKeyboard: rows}, nil
}

// Button 是 Keyboard 中的一个按钮，由 Btn、URLBtn 等函数创建。
type Button struct {
	text  string
	data  []string
	owner int64
	url   string
	raw   *InlineKeyboardButton
	err   error
}

// Btn 创建回调按钮，parts 会格式化后用逗号拼接成 callback_data，
// 第一段即 Callback 注册时的前缀，后续各段可在处理器中通过 Context.Args 取得。
func Btn(text string, parts ...any) Button {
	b := Button{text: text, data: make([]string, len(parts))}
	for i, part := range parts {
		s := fmt.Sprint(part)
		if strings.Contains(s, ",") {
			b.err = fmt.Errorf("tgbotapi: callback data part %q of button %q contains a comma", s, text)
		}
		b.data[i] = s
	}
	if len(parts) == 0 {
		b.err = fmt.Errorf("tgbotapi: button %q has no callback data", text)
	}
	return b
}

// URLBtn 创建打开链接的按钮。
func URLBtn(text, url string) Button {
	return Button{text: text, url: url}
}

// RawBtn 直接使用一个 InlineKeyboardButton，用于 Web App、登录、切换内联等其他按钮类型。
func RawBtn(button InlineKeyboardButton) Button {
	return Button{raw: &button}
}

// For 把按钮绑定给指定用户：其他人点击时不会进入处理器，而是收到 DeniedNotButtonOwner 提示。
// 仅对 Btn 创建的回调按钮有效。
func (b Button) For(userID int64) Button {
	b.owner = userID
	return b
}

func (b Button) build() (InlineKeyboardButton, error) {
	if b.err != nil {
		return InlineKeyboardButton{}, b.err
	}
	if b.raw != nil {
		return *b.raw, nil
	}
	if b.url != "" {
		url := b.url
		return InlineKeyboardButton{Text: b.text, URL: &url}, nil
	}
	parts := b.data
	if b.owner != 0 {
		parts = append(append([]string(nil), parts...), callbackOwnerPrefix+strconv.FormatInt(b.owner, 10))
	}
	data := strings.Join(parts, ",")
	if len(data) > MaxCallbackDataLength {
		return InlineKeyboardButton{}, fmt.Errorf("tgbotapi: callback data of button %q is %d bytes, max %d", b.text, len(data), MaxCallbackDataLength)
	}
	return InlineKeyboardButton{Text: b.text, CallbackData: &data}, nil
}
