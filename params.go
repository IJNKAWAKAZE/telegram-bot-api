package tgbotapi

import (
	"encoding/json"
	"reflect"
	"strconv"
)

// Params 表示传递给请求的一组参数。
type Params map[string]string

// 如果值不是空字符串，则 AddNonEmpty 会添加一个值。
func (p Params) AddNonEmpty(key, value string) {
	if value != "" {
		p[key] = value
	}
}

// AddNonZero 如果值不为零则添加一个值。
func (p Params) AddNonZero(key string, value int) {
	if value != 0 {
		p[key] = strconv.Itoa(value)
	}
}

// AddNonZero64 与 AddNonZero 相同，只是使用 int64。
func (p Params) AddNonZero64(key string, value int64) {
	if value != 0 {
		p[key] = strconv.FormatInt(value, 10)
	}
}

// 如果为 true，AddBool 会添加一个 bool 值。
func (p Params) AddBool(key string, value bool) {
	if value {
		p[key] = strconv.FormatBool(value)
	}
}

// AddNonZeroFloat 添加一个不为零的浮点值。
func (p Params) AddNonZeroFloat(key string, value float64) {
	if value != 0 {
		p[key] = strconv.FormatFloat(value, 'f', 6, 64)
	}
}

// 如果接口不为 nil，则 AddInterface 添加一个接口，并且可以进行 JSON 编组。
func (p Params) AddInterface(key string, value interface{}) error {
	if value == nil || (reflect.ValueOf(value).Kind() == reflect.Ptr && reflect.ValueOf(value).IsNil()) {
		return nil
	}

	b, err := json.Marshal(value)
	if err != nil {
		return err
	}

	p[key] = string(b)

	return nil
}

// AddFirstValid 尝试添加第一个不是默认值的项目。
//
// 例如，AddFirstValid(0, "", "test") 将添加“test”。
func (p Params) AddFirstValid(key string, args ...interface{}) error {
	for _, arg := range args {
		switch v := arg.(type) {
		case int:
			if v != 0 {
				p[key] = strconv.Itoa(v)
				return nil
			}
		case int64:
			if v != 0 {
				p[key] = strconv.FormatInt(v, 10)
				return nil
			}
		case string:
			if v != "" {
				p[key] = v
				return nil
			}
		case nil:
		default:
			b, err := json.Marshal(arg)
			if err != nil {
				return err
			}

			p[key] = string(b)
			return nil
		}
	}

	return nil
}

// dropLegacyReplyIfReplyParameters 在已设置 reply_parameters 时移除旧的
// reply_to_message_id 与 allow_sending_without_reply，避免两者同时发送。
func (p Params) dropLegacyReplyIfReplyParameters() {
	if _, ok := p["reply_parameters"]; ok {
		delete(p, "reply_to_message_id")
		delete(p, "allow_sending_without_reply")
	}
}
