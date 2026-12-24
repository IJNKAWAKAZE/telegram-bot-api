package tgbotapi

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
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
	mu        sync.Mutex
	values    map[string]time.Time
	lastSweep time.Time
}

// NewExpiringSet 创建带过期时间的字符串集合。
func NewExpiringSet() *ExpiringSet {
	return &ExpiringSet{values: make(map[string]time.Time)}
}

// Add 添加一个会在 ttl 后过期的 key。
func (s *ExpiringSet) Add(key string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	// 定期清理过期 key，避免只写入、从不查询的 key 一直占用内存。
	if now.Sub(s.lastSweep) > time.Minute {
		for k, expiresAt := range s.values {
			if !expiresAt.IsZero() && now.After(expiresAt) {
				delete(s.values, k)
			}
		}
		s.lastSweep = now
	}
	s.values[key] = now.Add(ttl)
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

// IsAdmin 是否是创建者或管理员
func (bot *BotAPI) IsAdmin(chatId, userId int64) bool {
	return bot.IsAdminWithPermissions(chatId, userId, 0)
}

// IsAdminWithPermissions 检查用户是否为创建者，或具备指定权限的管理员；查询失败时返回 false。
// 需要区分"无权限"和"查询失败"时使用 CheckAdmin。
func (bot *BotAPI) IsAdminWithPermissions(chatId, userId int64, requiredPermissions uint16) bool {
	ok, err := bot.CheckAdmin(chatId, userId, requiredPermissions)
	if err != nil {
		log.Printf("tgbotapi: check admin failed: %v\n", err)
	}
	return ok
}

// CheckAdmin 检查用户是否为创建者，或具备所有 requiredPermissions 权限的管理员
// （requiredPermissions 为 0 时只要求是管理员）。查询失败时返回错误。
func (bot *BotAPI) CheckAdmin(chatID, userID int64, requiredPermissions uint16) (bool, error) {
	member, err := bot.GetChatMember(GetChatMemberConfig{
		ChatConfigWithUser: ChatConfigWithUser{ChatID: chatID, UserID: userID},
	})
	if err != nil {
		return false, err
	}
	switch member.Status {
	case "creator":
		return true, nil
	case "administrator":
		return convertAdminRightToInt(member)&requiredPermissions == requiredPermissions, nil
	default:
		return false, nil
	}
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

// RestrictMember 把用户在群内的权限设置为 permissions，until 为零值时永久生效。
func (bot *BotAPI) RestrictMember(chatID, userID int64, permissions ChatPermissions, until time.Time) (bool, error) {
	config := RestrictChatMemberConfig{
		ChatMemberConfig: ChatMemberConfig{ChatID: chatID, UserID: userID},
		Permissions:      &permissions,
	}
	if !until.IsZero() {
		config.UntilDate = until.Unix()
	}
	return bot.requestBool(config)
}

// MuteMember 禁止用户在群内发送任何消息，until 为零值时永久生效。
func (bot *BotAPI) MuteMember(chatID, userID int64, until time.Time) (bool, error) {
	return bot.RestrictMember(chatID, userID, ChatPermissions{}, until)
}

// UnrestrictMember 解除对用户的限制（例如入群验证通过后解除禁言）。
// 按 Telegram 的约定传入全部为 true 的权限，用户恢复为普通成员，之后跟随群组的默认权限。
func (bot *BotAPI) UnrestrictMember(chatID, userID int64) (bool, error) {
	return bot.RestrictMember(chatID, userID, ChatPermissions{
		CanSendMessages:       true,
		CanSendAudios:         true,
		CanSendDocuments:      true,
		CanSendPhotos:         true,
		CanSendVideos:         true,
		CanSendVideoNotes:     true,
		CanSendVoiceNotes:     true,
		CanSendPolls:          true,
		CanSendOtherMessages:  true,
		CanAddWebPagePreviews: true,
		CanReactToMessages:    true,
		CanChangeInfo:         true,
		CanInviteUsers:        true,
		CanPinMessages:        true,
		CanEditTag:            true,
		CanManageTopics:       true,
	}, time.Time{})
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
func (m *Message) Delete(api *BotAPI) (*APIResponse, error) {
	if m == nil || m.Chat == nil {
		return nil, errors.New("tgbotapi: message or chat is nil")
	}

	if api == nil {
		return nil, errors.New("tgbotapi: bot API is nil")
	}

	delMsg := NewDeleteMessage(m.Chat.ID, m.MessageID)
	return api.Request(delMsg)
}

// Delete 删除回调消息
func (c *CallbackQuery) Delete(api *BotAPI) (*APIResponse, error) {
	if c == nil || c.Message == nil || c.Message.Chat == nil {
		return nil, errors.New("tgbotapi: callback query or message chat is nil")
	}

	if api == nil {
		return nil, errors.New("tgbotapi: bot API is nil")
	}

	delMsg := NewDeleteMessage(c.Message.Chat.ID, c.Message.MessageID)
	return api.Request(delMsg)
}

// Answer 回调响应
func (c *CallbackQuery) Answer(showAlert bool, text string, api *BotAPI) (*APIResponse, error) {
	if c == nil {
		return nil, errors.New("tgbotapi: callback query is nil")
	}

	if api == nil {
		return nil, errors.New("tgbotapi: bot API is nil")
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

// chatActionInterval 是刷新聊天状态的间隔：Telegram 的状态约 5 秒后失效。
const chatActionInterval = 4 * time.Second

// KeepChatAction 持续显示"正在输入""正在上传图片"等聊天状态，直到调用返回的 stop。
// 适合取数、渲染图片等耗时操作：
//
//	defer bot.KeepChatAction(chatID, tgbotapi.ChatUploadPhoto)()
func (bot *BotAPI) KeepChatAction(chatID int64, action string) (stop func()) {
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(chatActionInterval)
		defer ticker.Stop()
		for {
			_, _ = bot.SendChatAction(chatID, action)
			select {
			case <-done:
				return
			case <-ticker.C:
			}
		}
	}()
	var once sync.Once
	return func() { once.Do(func() { close(done) }) }
}

// Reply 用指定的 BotAPI 回复消息。
func (m *Message) Reply(text string, api *BotAPI) (Message, error) {
	if m == nil || m.Chat == nil {
		return Message{}, errors.New("tgbotapi: message or chat is nil")
	}

	if api == nil {
		return Message{}, errors.New("tgbotapi: bot API is nil")
	}

	return api.ReplyText(m.Chat.ID, m.MessageID, text)
}

// ReplyMarkdownV2 以 MarkdownV2 格式回复消息。
func (m *Message) ReplyMarkdownV2(text string, api *BotAPI) (Message, error) {
	if m == nil || m.Chat == nil {
		return Message{}, errors.New("tgbotapi: message or chat is nil")
	}

	if api == nil {
		return Message{}, errors.New("tgbotapi: bot API is nil")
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
func (m *Message) DeleteAfter(delay time.Duration, api *BotAPI) error {
	if m == nil || m.Chat == nil {
		return errors.New("tgbotapi: message or chat is nil")
	}

	if api == nil {
		return errors.New("tgbotapi: bot API is nil")
	}

	api.DeleteMessageAfter(m.Chat.ID, m.MessageID, delay)
	return nil
}
