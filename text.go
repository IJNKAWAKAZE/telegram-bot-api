package tgbotapi

import (
	"fmt"
	"strings"
)

// MaxMessageLength 是一条文本消息的长度上限，按 UTF-16 码元计（表情等非 BMP 字符占 2 个）。
const MaxMessageLength = 4096

var (
	htmlEscaper     = strings.NewReplacer("<", "&lt;", ">", "&gt;", "&", "&amp;", `"`, "&quot;")
	markdownEscaper = strings.NewReplacer("_", "\\_", "*", "\\*", "`", "\\`", "[", "\\[")
	// 反斜杠本身是 MarkdownV2 的转义字符，必须一并转义，否则它后面的内容会被当成转义序列。
	markdownV2Escaper = strings.NewReplacer(
		"\\", "\\\\",
		"_", "\\_", "*", "\\*", "[", "\\[", "]", "\\]", "(",
		"\\(", ")", "\\)", "~", "\\~", "`", "\\`", ">", "\\>",
		"#", "\\#", "+", "\\+", "-", "\\-", "=", "\\=", "|",
		"\\|", "{", "\\{", "}", "\\}", ".", "\\.", "!", "\\!",
	)
)

// EscapeMarkdownV2 转义 MarkdownV2 的全部特殊字符，动态内容拼进 MarkdownV2 消息前都应经过它。
func EscapeMarkdownV2(text string) string { return markdownV2Escaper.Replace(text) }

// EscapeHTML 转义 HTML 解析模式下的特殊字符。
func EscapeHTML(text string) string { return htmlEscaper.Replace(text) }

// Mention 生成按用户 ID 提及用户的文本（对方没有用户名也能提及），name 会按 parseMode 自动转义。
// parseMode 不是 ModeMarkdownV2、ModeMarkdown 或 ModeHTML 时无法生成链接，原样返回 name。
func Mention(parseMode, name string, userID int64) string {
	switch parseMode {
	case ModeMarkdownV2, ModeMarkdown:
		return fmt.Sprintf("[%s](tg://user?id=%d)", EscapeText(parseMode, name), userID)
	case ModeHTML:
		return fmt.Sprintf(`<a href="tg://user?id=%d">%s</a>`, userID, EscapeHTML(name))
	default:
		return name
	}
}

// Mention 生成提及该用户的文本，显示名为用户全名。
func (u *User) Mention(parseMode string) string {
	if u == nil {
		return ""
	}
	return Mention(parseMode, u.FullName(), u.ID)
}

func utf16Len(r rune) int {
	if r > 0xFFFF {
		return 2
	}
	return 1
}

// SplitText 把文本切成每段不超过 limit 个 UTF-16 码元的分片（limit <= 0 时使用 MaxMessageLength）。
// 优先在换行处切开，其次是空格；不会把 MarkdownV2 / HTML 的转义序列（反斜杠加字符）切成两半。
// 所有分片依次拼接后与原文完全一致。
func SplitText(text string, limit int) []string {
	if limit <= 0 {
		limit = MaxMessageLength
	}
	if limit < 2 {
		limit = 2
	}
	runes := []rune(text)
	var chunks []string
	for len(runes) > 0 {
		units, end := 0, 0
		for end < len(runes) && units+utf16Len(runes[end]) <= limit {
			units += utf16Len(runes[end])
			end++
		}
		if end < len(runes) {
			end = splitPoint(runes, end)
		}
		chunks = append(chunks, string(runes[:end]))
		runes = runes[end:]
	}
	return chunks
}

// splitPoint 在 runes[:max] 内选择切分位置：最后一个换行之后，其次最后一个空格之后，否则就在 max 处。
func splitPoint(runes []rune, max int) int {
	cut := max
	for _, sep := range []rune{'\n', ' '} {
		found := -1
		for i := max - 1; i > 0; i-- {
			if runes[i] == sep {
				found = i + 1
				break
			}
		}
		// 分隔符太靠前时切出来的分片过短，不如直接按长度切。
		if found > max/2 {
			cut = found
			break
		}
	}
	// 切点前是奇数个连续反斜杠时，最后一个反斜杠正在转义切点后的字符，退一位保持完整。
	slashes := 0
	for i := cut - 1; i >= 0 && runes[i] == '\\'; i-- {
		slashes++
	}
	if slashes%2 == 1 && cut > 1 {
		cut--
	}
	return cut
}
