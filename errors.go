package tgbotapi

import (
	"errors"
	"strings"
	"time"
)

const (
	// DefaultMaxRetries 是被限流时默认的自动重试次数。
	DefaultMaxRetries = 3
	// DefaultMaxRetryWait 是默认的单次重试最长等待时间。
	DefaultMaxRetryWait = 30 * time.Second
)

// AsAPIError 取出错误链中的 Telegram API 错误（ok 为 false 的响应）。
func AsAPIError(err error) (*Error, bool) {
	var apiErr *Error
	if errors.As(err, &apiErr) && apiErr != nil {
		return apiErr, true
	}
	var value Error
	if errors.As(err, &value) {
		return &value, true
	}
	return nil, false
}

// RetryAfter 返回 Telegram 限流（429）时要求等待的时间；不是限流错误时返回 0。
func RetryAfter(err error) time.Duration {
	if apiErr, ok := AsAPIError(err); ok && apiErr.RetryAfter > 0 {
		return time.Duration(apiErr.RetryAfter) * time.Second
	}
	return 0
}

func apiErrorContains(err error, code int, fragments ...string) bool {
	apiErr, ok := AsAPIError(err)
	if !ok || apiErr.Code != code {
		return false
	}
	message := strings.ToLower(apiErr.Message)
	for _, fragment := range fragments {
		if strings.Contains(message, fragment) {
			return true
		}
	}
	return len(fragments) == 0
}

// IsMessageNotFound 判断错误是否表示目标消息已不存在（例如重复删除同一条消息）。
func IsMessageNotFound(err error) bool {
	return apiErrorContains(err, 400, "message to delete not found", "message to edit not found",
		"message to reply not found", "message not found", "message_id_invalid")
}

// IsMessageNotModified 判断错误是否表示编辑后的内容与原消息完全相同。
func IsMessageNotModified(err error) bool {
	return apiErrorContains(err, 400, "message is not modified")
}

// IsMessageCantBeDeleted 判断错误是否表示这条消息已无法删除（超过 48 小时、没有权限等），重试也不会成功。
func IsMessageCantBeDeleted(err error) bool {
	return IsMessageNotFound(err) || apiErrorContains(err, 400, "message can't be deleted")
}

// IsBadRequest 报告 err 是否是 Telegram 拒绝了请求内容（错误码 400），重试同样的请求没有用。
// 常用来在新的发送方式（比如富消息）被拒绝时，换一种方式再发。
func IsBadRequest(err error) bool {
	apiErr, ok := AsAPIError(err)
	return ok && apiErr.Code == 400
}

// IsForbidden 判断错误是否表示机器人无权向对方发送消息：被用户拉黑、被移出群聊、用户从未与机器人对话等。
func IsForbidden(err error) bool {
	return apiErrorContains(err, 403)
}

// retryWait 判断请求失败后是否应当重试，以及重试前等待多久。只有限流错误会重试。
func (bot *BotAPI) retryWait(err error, attempt int, replayable bool) (time.Duration, bool) {
	if err == nil || !replayable || attempt >= bot.MaxRetries {
		return 0, false
	}
	wait := RetryAfter(err)
	if wait <= 0 {
		return 0, false
	}
	limit := bot.MaxRetryWait
	if limit <= 0 {
		limit = DefaultMaxRetryWait
	}
	if wait > limit {
		return 0, false
	}
	return wait, true
}
