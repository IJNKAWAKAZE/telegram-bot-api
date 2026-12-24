// tgbotapi 包具有用于交互的函数和类型
// Telegram 机器人 API。
package tgbotapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// HTTPClient 是机器人执行 HTTP 请求所需的类型。
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// BotAPI 允许您与 Telegram Bot API 进行交互。
type BotAPI struct {
	// 机器人令牌，由 BotFather 提供。
	Token string `json:"token"`
	// 为 true 时打印请求日志。
	Debug bool `json:"debug"`
	// 更新通道的缓冲大小。
	Buffer           int  `json:"buffer"`
	IgnoreChannelCMD bool `json:"ignoreChannelCMD"` //忽略来自频道的指令

	// 调用 getMe 后缓存的机器人信息。
	Self BotFullInfo `json:"-"`
	// 用于请求 Telegram API 的 HTTP 客户端。
	Client HTTPClient `json:"-"`
	// MaxRetries 是被 Telegram 限流（429）时自动重试的次数，NewBotAPI 默认设为 DefaultMaxRetries；0 表示不重试。
	MaxRetries int `json:"-"`
	// MaxRetryWait 是单次重试最多愿意等待的时间；Telegram 要求等待更久时直接返回错误。<=0 时使用 DefaultMaxRetryWait。
	MaxRetryWait time.Duration `json:"-"`

	shutdownChannel chan interface{}
	shutdownOnce    sync.Once

	apiEndpoint string
}

const (
	// DefaultConnectAttempts 是创建 BotAPI 时连接 Telegram 的默认尝试次数。
	DefaultConnectAttempts = 5
	// DefaultConnectInterval 是两次连接尝试之间的默认间隔。
	DefaultConnectInterval = 3 * time.Second
)

// ConnectOptions 是 Connect 的可选参数，零值即默认行为。
type ConnectOptions struct {
	// APIEndpoint 是 API 端点模板，为空时使用官方的 APIEndpoint；自建 Bot API 服务器时修改。
	APIEndpoint string
	// Client 是 HTTP 客户端，为 nil 时使用带超时的默认客户端；需要代理时传入自己的客户端。
	Client HTTPClient
	// Attempts 是连接 Telegram 的最多尝试次数，为 0 时使用 DefaultConnectAttempts；设为 1 则失败后立即返回。
	Attempts int
	// Interval 是两次尝试之间的间隔，为 0 时使用 DefaultConnectInterval。
	Interval time.Duration
	// Context 可选。取消后停止重试并返回 ctx.Err()。
	Context context.Context
}

// NewBotAPI 创建一个新的 BotAPI 实例，并调用 getMe 确认 token 可用。
// 网络不通或 Telegram 暂时不可用时会重试几次（见 Connect）；token 错误会立即返回。
//
// 它需要一个令牌，由 Telegram 上的 @BotFather（https://t.me/botfather）提供。
func NewBotAPI(token string) (*BotAPI, error) {
	return Connect(token, ConnectOptions{})
}

// NewBotAPIWithAPIEndpoint 创建一个新的 BotAPI 实例并指定 API 端点。
func NewBotAPIWithAPIEndpoint(token, apiEndpoint string) (*BotAPI, error) {
	return Connect(token, ConnectOptions{APIEndpoint: apiEndpoint})
}

// NewBotAPIWithClient 创建一个新的 BotAPI 实例并指定 API 端点和 HTTP 客户端。
func NewBotAPIWithClient(token, apiEndpoint string, client HTTPClient) (*BotAPI, error) {
	return Connect(token, ConnectOptions{APIEndpoint: apiEndpoint, Client: client})
}

// Connect 创建 BotAPI 并调用 getMe 确认可用。
// 启动时网络还没就绪、代理没起来、Telegram 暂时不可用（网络错误、5xx、限流）时，
// 按 Interval 间隔重试，最多尝试 Attempts 次；token 无效等不会自行恢复的错误立即返回。
func Connect(token string, o ConnectOptions) (*BotAPI, error) {
	if o.APIEndpoint == "" {
		o.APIEndpoint = APIEndpoint
	}
	if o.Client == nil {
		o.Client = newDefaultHTTPClient()
	}
	if o.Attempts <= 0 {
		o.Attempts = DefaultConnectAttempts
	}
	if o.Interval <= 0 {
		o.Interval = DefaultConnectInterval
	}
	if o.Context == nil {
		o.Context = context.Background()
	}

	bot := &BotAPI{
		Token:           token,
		Client:          o.Client,
		Buffer:          100,
		MaxRetries:      DefaultMaxRetries,
		shutdownChannel: make(chan interface{}),

		apiEndpoint: o.APIEndpoint,
	}

	for attempt := 1; ; attempt++ {
		self, err := bot.GetMe()
		if err == nil {
			bot.Self = self
			return bot, nil
		}
		if attempt >= o.Attempts || !connectRetryable(err) {
			return nil, err
		}
		log.Printf("tgbotapi: connect failed (attempt %d/%d), retrying in %s: %v\n", attempt, o.Attempts, o.Interval, err)
		select {
		case <-o.Context.Done():
			return nil, o.Context.Err()
		case <-time.After(o.Interval):
		}
	}
}

// connectRetryable 判断连接失败后重试是否可能成功：Telegram 明确拒绝（token 无效等）时不重试。
func connectRetryable(err error) bool {
	apiErr, ok := AsAPIError(err)
	if !ok {
		return true // 网络错误、代理返回的非 JSON 响应等
	}
	return apiErr.Code >= 500 || apiErr.Code == 429
}

// SetAPIEndpoint 更改实例使用的 Telegram Bot API 端点。
func (bot *BotAPI) SetAPIEndpoint(apiEndpoint string) {
	bot.apiEndpoint = apiEndpoint
}

func buildParams(in Params) url.Values {
	if in == nil {
		return url.Values{}
	}

	out := url.Values{}

	for key, value := range in {
		out.Set(key, value)
	}

	return out
}

// MakeRequest 使用我们的令牌向特定端点发出请求。
func (bot *BotAPI) MakeRequest(endpoint string, params Params) (*APIResponse, error) {
	if bot.Debug {
		log.Printf("Endpoint: %s, params: %v\n", endpoint, params)
	}

	method := fmt.Sprintf(bot.apiEndpoint, bot.Token, endpoint)

	values := buildParams(params)

	req, err := http.NewRequest("POST", method, strings.NewReader(values.Encode()))
	if err != nil {
		return &APIResponse{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := bot.Client.Do(req)
	if err != nil {
		return nil, bot.redactError(err)
	}
	defer resp.Body.Close()

	var apiResp APIResponse
	bytes, err := bot.decodeAPIResponse(resp.Body, &apiResp)
	if err != nil {
		return &apiResp, err
	}

	if bot.Debug {
		log.Printf("Endpoint: %s, response: %s\n", endpoint, string(bytes))
	}

	if !apiResp.Ok {
		var parameters ResponseParameters

		if apiResp.Parameters != nil {
			parameters = *apiResp.Parameters
		}

		return &apiResp, &Error{
			Code:               apiResp.ErrorCode,
			Message:            apiResp.Description,
			ResponseParameters: parameters,
		}
	}

	return &apiResp, nil
}

// 如果启用了调试，decodeAPIResponse 会解码响应并返回字节片段。
// 如果禁用调试，只需将 http.Response.Body 流解码为 APIResponse 结构
// 有效利用内存
func (bot *BotAPI) decodeAPIResponse(responseBody io.Reader, resp *APIResponse) ([]byte, error) {
	if !bot.Debug {
		dec := json.NewDecoder(responseBody)
		err := dec.Decode(resp)
		return nil, err
	}

	// 如果调试，读取响应正文
	data, err := io.ReadAll(responseBody)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(data, resp)
	if err != nil {
		return nil, err
	}

	return data, nil
}

// UploadFiles 向 API 发出文件请求。
func (bot *BotAPI) UploadFiles(endpoint string, params Params, files []RequestFile) (*APIResponse, error) {
	r, w := io.Pipe()
	m := multipart.NewWriter(w)

	// 此代码修改自非常有用的@HirbodBehnam
	// https://github.com/go-telegram-bot-api/telegram-bot-api/issues/354#issuecomment-663856473
	go func() {
		defer w.Close()
		defer m.Close()

		for field, value := range params {
			if err := m.WriteField(field, value); err != nil {
				w.CloseWithError(err)
				return
			}
		}

		for _, file := range files {
			if file.Data.NeedsUpload() {
				name, reader, err := file.Data.UploadData()
				if err != nil {
					w.CloseWithError(err)
					return
				}

				part, err := m.CreateFormFile(file.Name, name)
				if err != nil {
					w.CloseWithError(err)
					return
				}

				if _, err := io.Copy(part, reader); err != nil {
					w.CloseWithError(err)
					return
				}

				if closer, ok := reader.(io.ReadCloser); ok {
					if err = closer.Close(); err != nil {
						w.CloseWithError(err)
						return
					}
				}
			} else {
				value := file.Data.SendData()

				if err := m.WriteField(file.Name, value); err != nil {
					w.CloseWithError(err)
					return
				}
			}
		}
	}()

	if bot.Debug {
		log.Printf("Endpoint: %s, params: %v, with %d files\n", endpoint, params, len(files))
	}

	method := fmt.Sprintf(bot.apiEndpoint, bot.Token, endpoint)

	req, err := http.NewRequest("POST", method, r)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", m.FormDataContentType())

	resp, err := bot.Client.Do(req)
	if err != nil {
		return nil, bot.redactError(err)
	}
	defer resp.Body.Close()

	var apiResp APIResponse
	bytes, err := bot.decodeAPIResponse(resp.Body, &apiResp)
	if err != nil {
		return &apiResp, err
	}

	if bot.Debug {
		log.Printf("Endpoint: %s, response: %s\n", endpoint, string(bytes))
	}

	if !apiResp.Ok {
		var parameters ResponseParameters

		if apiResp.Parameters != nil {
			parameters = *apiResp.Parameters
		}

		return &apiResp, &Error{
			Code:               apiResp.ErrorCode,
			Message:            apiResp.Description,
			ResponseParameters: parameters,
		}
	}

	return &apiResp, nil
}

// GetFileDirectURL 返回文件的直接 URL
//
// 它需要文件 ID。
func (bot *BotAPI) GetFileDirectURL(fileID string) (string, error) {
	file, err := bot.GetFile(FileConfig{fileID})

	if err != nil {
		return "", err
	}

	return file.Link(bot.Token), nil
}

// 测试机器人身份验证令牌的简单方法。不需要参数。以 BotFullInfo 对象的形式返回有关机器人的信息
func (bot *BotAPI) GetMe() (BotFullInfo, error) {
	resp, err := bot.MakeRequest("getMe", nil)
	if err != nil {
		return BotFullInfo{}, err
	}

	var info BotFullInfo
	err = json.Unmarshal(resp.Result, &info)

	return info, err
}

// 如果消息定向到此机器人，则 IsMessageToMe 返回 true。
//
// 它需要消息。
func (bot *BotAPI) IsMessageToMe(message Message) bool {
	return strings.Contains(message.Text, "@"+bot.Self.UserName)
}

func filterRequestFiles(files []RequestFile) []RequestFile {
	filtered := make([]RequestFile, 0, len(files))
	for _, file := range files {
		if file.Data != nil {
			filtered = append(filtered, file)
		}
	}

	return filtered
}

func hasFilesNeedingUpload(files []RequestFile) bool {
	for _, file := range files {
		if file.Data.NeedsUpload() {
			return true
		}
	}

	return false
}

// Request 将 Chattable 发送到 Telegram，并返回 APIResponse。
func (bot *BotAPI) Request(c Chattable) (*APIResponse, error) {
	for attempt := 0; ; attempt++ {
		resp, replayable, err := bot.requestOnce(c)
		wait, retry := bot.retryWait(err, attempt, replayable)
		if !retry {
			return resp, err
		}
		if bot.Debug {
			log.Printf("Endpoint: %s, rate limited, retrying in %s\n", c.method(), wait)
		}
		time.Sleep(wait)
	}
}

// requestOnce 发出一次请求。replayable 表示请求可以原样重发（没有只能读取一次的 FileReader）。
func (bot *BotAPI) requestOnce(c Chattable) (resp *APIResponse, replayable bool, err error) {
	params, err := c.params()
	if err != nil {
		return nil, false, err
	}

	if t, ok := c.(Fileable); ok {
		files := filterRequestFiles(t.files())

		// 有需要上传的文件时改用 multipart 上传。
		if hasFilesNeedingUpload(files) {
			replayable = true
			for _, file := range files {
				switch file.Data.(type) {
				case FileReader, *FileReader:
					replayable = false
				}
			}
			resp, err = bot.UploadFiles(t.method(), params, files)
			return resp, replayable, err
		}

		// 不需要上传的文件（file_id、URL）直接作为参数发送。
		for _, file := range files {
			params[file.Name] = file.Data.SendData()
		}
	}

	resp, err = bot.MakeRequest(c.method(), params)
	return resp, true, err
}

// Send 发送 Chattable 并把结果解析为 Message。
// 结果不是消息对象的方法（deleteMessage、sendChatAction 等返回 true，sendMediaGroup 返回数组）
// 成功时返回空 Message 和 nil，不会再报解析错误。
func (bot *BotAPI) Send(c Chattable) (Message, error) {
	resp, err := bot.Request(c)
	if err != nil {
		return Message{}, err
	}

	result := bytes.TrimSpace(resp.Result)
	if len(result) == 0 || result[0] != '{' {
		return Message{}, nil
	}

	var message Message
	err = json.Unmarshal(result, &message)

	return message, err
}

// requestBool 将 Chattable 发送到 Telegram，并把 result 解析为布尔值。
func (bot *BotAPI) requestBool(c Chattable) (bool, error) {
	resp, err := bot.Request(c)
	if err != nil {
		return false, err
	}

	var result bool
	err = json.Unmarshal(resp.Result, &result)

	return result, err
}

// 使用此方法可以将一组照片、实时照片、视频、文档或音频作为相册发送。文档和音频文件只能与相同类型的消息分组在一个相册中。成功后，将返回已发送的 Message
// 对象数组
func (bot *BotAPI) SendMediaGroup(config MediaGroupConfig) ([]Message, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return nil, err
	}

	var messages []Message
	err = json.Unmarshal(resp.Result, &messages)

	return messages, err
}

// 使用此方法获取用户的个人资料图片列表。返回 UserProfilePhotos 对象
func (bot *BotAPI) GetUserProfilePhotos(config UserProfilePhotosConfig) (UserProfilePhotos, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return UserProfilePhotos{}, err
	}

	var profilePhotos UserProfilePhotos
	err = json.Unmarshal(resp.Result, &profilePhotos)

	return profilePhotos, err
}

// 使用此方法获取有关文件的基本信息并准备下载。目前，机器人可以下载最大 20MB 的文件。成功时，返回一个 File 对象。然后可以通过链接 https://api.telegram.org/file/bot<token>/<file_path> 下载该文件，其中 <file_path> 取自响应。保证链接有效期至少1小时。当链接过期时，可以通过再次调用 getFile 来请求新的链接
func (bot *BotAPI) GetFile(config FileConfig) (File, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return File{}, err
	}

	var file File
	err = json.Unmarshal(resp.Result, &file)

	return file, err
}

// 使用此方法通过长轮询接收传入的更新 (wiki)。返回更新对象的数组
func (bot *BotAPI) GetUpdates(config UpdateConfig) ([]Update, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return []Update{}, err
	}

	var updates []Update
	err = json.Unmarshal(resp.Result, &updates)

	return updates, err
}

// 使用此方法获取当前的 webhook 状态。不需要参数。成功时，返回 WebhookInfo 对象。如果机器人使用 getUpdates，将返回一个 url
// 字段为空的对象
func (bot *BotAPI) GetWebhookInfo() (WebhookInfo, error) {
	resp, err := bot.MakeRequest("getWebhookInfo", nil)
	if err != nil {
		return WebhookInfo{}, err
	}

	var info WebhookInfo
	err = json.Unmarshal(resp.Result, &info)

	return info, err
}

// GetUpdatesChan 启动并返回用于获取更新的通道。
func (bot *BotAPI) GetUpdatesChan(config UpdateConfig) UpdatesChannel {
	ch := make(chan Update, bot.Buffer)

	go func() {
		for {
			select {
			case <-bot.shutdownChannel:
				close(ch)
				return
			default:
			}

			updates, err := bot.GetUpdates(config)
			if err != nil {
				log.Println(err)
				log.Println("Failed to get updates, retrying in 3 seconds...")
				time.Sleep(time.Second * 3)

				continue
			}

			for _, update := range updates {
				if update.UpdateID >= config.Offset {
					config.Offset = update.UpdateID + 1
					select {
					case ch <- update:
					case <-bot.shutdownChannel:
						close(ch)
						return
					}
				}
			}
		}
	}()

	return ch
}

// StopReceivingUpdates 停止接收更新的 go 例程
func (bot *BotAPI) StopReceivingUpdates() {
	if bot.Debug {
		log.Println("Stopping the update receiver routine...")
	}
	bot.shutdownOnce.Do(func() { close(bot.shutdownChannel) })
}

// ListenForWebhook 为 Webhook 注册一个 http 处理程序。
func (bot *BotAPI) ListenForWebhook(pattern string) UpdatesChannel {
	ch := make(chan Update, bot.Buffer)

	http.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		update, err := bot.HandleUpdate(r)
		if err != nil {
			errMsg, _ := json.Marshal(map[string]string{"error": err.Error()})
			w.WriteHeader(http.StatusBadRequest)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(errMsg)
			return
		}

		ch <- *update
	})

	return ch
}

// ListenForWebhookRespReqFormat 为单个传入 webhook 注册 http 处理程序。
func (bot *BotAPI) ListenForWebhookRespReqFormat(w http.ResponseWriter, r *http.Request) UpdatesChannel {
	ch := make(chan Update, bot.Buffer)

	func(w http.ResponseWriter, r *http.Request) {
		defer close(ch)

		update, err := bot.HandleUpdate(r)
		if err != nil {
			errMsg, _ := json.Marshal(map[string]string{"error": err.Error()})
			w.WriteHeader(http.StatusBadRequest)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(errMsg)
			return
		}

		ch <- *update
	}(w, r)

	return ch
}

// HandleUpdate 解析并返回通过 webhook 收到的更新
func (bot *BotAPI) HandleUpdate(r *http.Request) (*Update, error) {
	if r.Method != http.MethodPost {
		err := errors.New("wrong HTTP method required POST")
		return nil, err
	}

	var update Update
	err := json.NewDecoder(r.Body).Decode(&update)
	if err != nil {
		return nil, err
	}

	return &update, nil
}

// WriteToHTTPResponse 将请求写入 HTTP ResponseWriter。
//
// 它不支持上传文件。
//
// 请参阅 https://core.telegram.org/bots/api#making-requests-when-getting-updates
// 了解详情。
func WriteToHTTPResponse(w http.ResponseWriter, c Chattable) error {
	params, err := c.params()
	if err != nil {
		return err
	}

	if t, ok := c.(Fileable); ok {
		if hasFilesNeedingUpload(t.files()) {
			return errors.New("unable to use http response to upload files")
		}
	}

	values := buildParams(params)
	values.Set("method", c.method())

	w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
	_, err = w.Write([]byte(values.Encode()))
	return err
}

// 使用此方法获取有关聊天的最新信息。成功时返回 ChatFullInfo 对象
func (bot *BotAPI) GetChat(config ChatInfoConfig) (Chat, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return Chat{}, err
	}

	var chat Chat
	err = json.Unmarshal(resp.Result, &chat)

	return chat, err
}

// 使用此方法获取聊天中的管理员列表。返回 ChatMember 对象的数组
func (bot *BotAPI) GetChatAdministrators(config ChatAdministratorsConfig) ([]ChatMember, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return []ChatMember{}, err
	}

	var members []ChatMember
	err = json.Unmarshal(resp.Result, &members)

	return members, err
}

// 使用此方法获取有关聊天成员的信息。仅当机器人是聊天中的管理员时，该方法才保证对其他用户有效。成功时返回 ChatMember 对象
func (bot *BotAPI) GetChatMember(config GetChatMemberConfig) (ChatMember, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return ChatMember{}, err
	}

	var member ChatMember
	err = json.Unmarshal(resp.Result, &member)

	return member, err
}

// 使用此方法获取高分表的数据。将返回指定用户及其几个邻居在游戏中的得分。返回 GameHighScore 对象的数组
func (bot *BotAPI) GetGameHighScores(config GetGameHighScoresConfig) ([]GameHighScore, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return []GameHighScore{}, err
	}

	var highScores []GameHighScore
	err = json.Unmarshal(resp.Result, &highScores)

	return highScores, err
}

// GetInviteLink 获取聊天的 InviteLink
func (bot *BotAPI) GetInviteLink(config ChatInviteLinkConfig) (string, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return "", err
	}

	var inviteLink string
	err = json.Unmarshal(resp.Result, &inviteLink)

	return inviteLink, err
}

// 使用此方法可以获得贴纸套装。成功后，将返回 StickerSet 对象
func (bot *BotAPI) GetStickerSet(config GetStickerSetConfig) (StickerSet, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return StickerSet{}, err
	}

	var stickers StickerSet
	err = json.Unmarshal(resp.Result, &stickers)

	return stickers, err
}

// 使用此方法可以停止机器人发送的投票。成功后，将返回已停止的投票
func (bot *BotAPI) StopPoll(config StopPollConfig) (Poll, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return Poll{}, err
	}

	var poll Poll
	err = json.Unmarshal(resp.Result, &poll)

	return poll, err
}

// 使用此方法可获取给定范围和用户语言的机器人命令的当前列表。返回 BotCommand 对象的数组。如果未设置命令，则返回空列表
func (bot *BotAPI) GetMyCommands() ([]BotCommand, error) {
	return bot.GetMyCommandsWithConfig(GetMyCommandsConfig{})
}

// GetMyCommandsWithConfig 获取当前注册的带有配置的命令。
func (bot *BotAPI) GetMyCommandsWithConfig(config GetMyCommandsConfig) ([]BotCommand, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return nil, err
	}

	var commands []BotCommand
	err = json.Unmarshal(resp.Result, &commands)

	return commands, err
}

// 使用此方法复制任何类型的消息。服务消息、付费媒体消息、赠品消息、赠品获奖者消息和发票消息无法复制。仅当机器人已知字段 Correct_option_ids 的值时，
// 才可以复制测验投票。该方法与forwardMessage 方法类似，但复制的消息没有指向原始消息的链接。成功时返回发送消息的MessageId
func (bot *BotAPI) CopyMessage(config CopyMessageConfig) (MessageID, error) {
	resp, err := bot.Request(config)
	if err != nil {
		return MessageID{}, err
	}

	var messageID MessageID
	err = json.Unmarshal(resp.Result, &messageID)

	return messageID, err
}

// 使用此方法设置与 Web 应用程序交互的结果，并代表用户将相应的消息发送到发起查询的聊天。成功后，将返回 SentWebAppMessage 对象
func (bot *BotAPI) AnswerWebAppQuery(config AnswerWebAppQueryConfig) (SentWebAppMessage, error) {
	var sentWebAppMessage SentWebAppMessage

	resp, err := bot.Request(config)
	if err != nil {
		return sentWebAppMessage, err
	}

	err = json.Unmarshal(resp.Result, &sentWebAppMessage)
	return sentWebAppMessage, err
}

// 使用此方法回复收到的访客消息。成功后，将返回 SentGuestMessage 对象
func (bot *BotAPI) AnswerGuestQuery(config AnswerGuestQueryConfig) (SentGuestMessage, error) {
	var sentGuestMessage SentGuestMessage

	resp, err := bot.Request(config)
	if err != nil {
		return sentGuestMessage, err
	}

	err = json.Unmarshal(resp.Result, &sentGuestMessage)
	return sentGuestMessage, err
}

// 使用此方法获取机器人当前默认的管理员权限。成功时返回 ChatAdministratorRights
func (bot *BotAPI) GetMyDefaultAdministratorRights(config GetMyDefaultAdministratorRightsConfig) (ChatAdministratorRights, error) {
	var rights ChatAdministratorRights

	resp, err := bot.Request(config)
	if err != nil {
		return rights, err
	}

	err = json.Unmarshal(resp.Result, &rights)
	return rights, err
}

// EscapeText 接受输入文本和转义 Telegram 标记符号。
// 通过这种方式，我们可以发送文本而不必担心必须手动转义字符。
// 请注意，您不必在输入文本中包含格式样式，否则它也会被转义。
// parseMode 不是已知的解析模式时原样返回 text。
//
// parseMode 是文本格式化模式（ModeMarkdown、ModeMarkdownV2 或 ModeHTML）
// text 是将要转义的输入字符串
func EscapeText(parseMode string, text string) string {
	switch parseMode {
	case ModeHTML:
		return htmlEscaper.Replace(text)
	case ModeMarkdown:
		return markdownEscaper.Replace(text)
	case ModeMarkdownV2:
		return markdownV2Escaper.Replace(text)
	default:
		return text
	}
}

// AnswerChatJoinRequestQuery 使用此方法处理收到的聊天加入请求查询。成功则返回 True
func (bot *BotAPI) AnswerChatJoinRequestQuery(config AnswerChatJoinRequestQueryConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// AnswerWidgetQuery 使用此方法回答来自小组件的查询。必须在 15 秒内回答查询。答复只会被发送查询的小组件收到，并且不会更改小组件的数据；请使用 editMessageWidgetData 或 editSharedWidgetData 更改数据。成功则返回 True
func (bot *BotAPI) AnswerWidgetQuery(config AnswerWidgetQueryConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// ApproveSuggestedPost 使用此方法可以批准直接消息聊天中的建议帖子。机器人必须在相应频道聊天中拥有“can_post_messages”管理员权限。成功则返回 True
func (bot *BotAPI) ApproveSuggestedPost(config ApproveSuggestedPostConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// CloseForumTopic 使用此方法可以关闭论坛超级群聊中的开放主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限，除非它是主题的创建者。成功则返回 True
func (bot *BotAPI) CloseForumTopic(config CloseForumTopicConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// CloseGeneralForumTopic 使用此方法可以关闭论坛超级群聊中打开的“常规”主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。成功则返回 True
func (bot *BotAPI) CloseGeneralForumTopic(config CloseGeneralForumTopicConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// ConvertGiftToStars 将给定的常规礼物转换为 Telegram Stars。需要 can_convert_gifts_to_stars 业务机器人权限。成功则返回 True
func (bot *BotAPI) ConvertGiftToStars(config ConvertGiftToStarsConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// CopyMessages 使用此方法复制任何类型的消息。如果无法找到或复制某些指定的消息，则会跳过它们。服务消息、付费媒体消息、赠品消息、赠品获奖者消息和发票消息无法复制。仅当机器人已知字段 Correct_option_ids 的值时，才可以复制测验投票。该方法类似于forwardMessages 方法，但复制的消息没有指向原始消息的链接。为复制的消息保留相册分组。成功后，将返回已发送消息的 MessageId 数组
func (bot *BotAPI) CopyMessages(config CopyMessagesConfig) ([]MessageID, error) {
	var result []MessageID
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// CreateChatSubscriptionInviteLink 使用此方法可为频道聊天创建订阅邀请链接。机器人必须具有 can_invite_users 管理员权限。可以使用 editChatSubscriptionInviteLink 方法编辑该链接，也可以使用 revokeChatInviteLink 方法撤销该链接。以 ChatInviteLink 对象的形式返回新的邀请链接
func (bot *BotAPI) CreateChatSubscriptionInviteLink(config CreateChatSubscriptionInviteLinkConfig) (ChatInviteLink, error) {
	var result ChatInviteLink
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// CreateForumTopic 使用此方法可以在论坛超级群聊或与用户的私人聊天中创建主题。在超级群聊天的情况下，机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。以 ForumTopic 对象的形式返回有关已创建主题的信息
func (bot *BotAPI) CreateForumTopic(config CreateForumTopicConfig) (ForumTopic, error) {
	var result ForumTopic
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// CreateInvoiceLink 使用此方法可以创建发票链接。成功时以字符串形式返回创建的发票链接
func (bot *BotAPI) CreateInvoiceLink(config CreateInvoiceLinkConfig) (string, error) {
	var result string
	resp, err := bot.Request(config)
	if err != nil {
		return "", err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// DeclineSuggestedPost 使用此方法可以拒绝直接消息聊天中的建议帖子。机器人必须在相应频道聊天中拥有“can_manage_direct_messages”管理员权限。成功则返回 True
func (bot *BotAPI) DeclineSuggestedPost(config DeclineSuggestedPostConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// DeleteAllMessageReactions 使用此方法可删除给定用户或聊天添加的群组或超级群组聊天中最多 10000 个最近的反应。机器人必须在聊天中拥有“can_delete_messages”管理员权限。成功则返回 True
func (bot *BotAPI) DeleteAllMessageReactions(config DeleteAllMessageReactionsConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// DeleteBusinessAccountGift 删除托管企业帐户拥有的普通礼物，且不会因此获得 Telegram Stars。需要 can_convert_gifts_to_stars 业务机器人权限。成功则返回 True
func (bot *BotAPI) DeleteBusinessAccountGift(config DeleteBusinessAccountGiftConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// DeleteBusinessMessages 代表企业帐户删除消息。需要 can_delete_sent_messages 业务机器人权限来删除机器人本身发送的消息，或者需要 can_delete_all_messages 业务机器人权限来删除任何消息。成功则返回 True
func (bot *BotAPI) DeleteBusinessMessages(config DeleteBusinessMessagesConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// DeleteEphemeralMessage 使用此方法删除临时消息。请注意，不保证用户会收到消息删除事件，尤其是在离线状态下。成功则返回 True
func (bot *BotAPI) DeleteEphemeralMessage(config DeleteEphemeralMessageConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// DeleteForumTopic 使用此方法可以删除论坛主题及其在论坛超级群聊或与用户的私人聊天中的所有消息。在超级群聊天的情况下，机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_delete_messages 管理员权限。成功则返回 True
func (bot *BotAPI) DeleteForumTopic(config DeleteForumTopicConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// DeleteMessageReaction 使用此方法可删除群聊或超级群聊中消息的反应。机器人必须在聊天中拥有“can_delete_messages”管理员权限。成功则返回 True
func (bot *BotAPI) DeleteMessageReaction(config DeleteMessageReactionConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// DeleteMessages 使用此方法可以同时删除多条消息。如果找不到某些指定的消息，则会跳过它们。成功则返回 True
func (bot *BotAPI) DeleteMessages(config DeleteMessagesConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// DeleteStickerSet 使用此方法可以删除机器人创建的贴纸集。成功则返回 True
func (bot *BotAPI) DeleteStickerSet(config DeleteStickerSetConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// DeleteStory 删除机器人之前代表托管企业帐户发布的故事。需要 can_manage_stories 业务机器人权限。成功则返回 True
func (bot *BotAPI) DeleteStory(config DeleteStoryConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditChatSubscriptionInviteLink 使用此方法可以编辑机器人创建的订阅邀请链接。机器人必须具有 can_invite_users 管理员权限。将编辑后的邀请链接作为 ChatInviteLink 对象返回
func (bot *BotAPI) EditChatSubscriptionInviteLink(config EditChatSubscriptionInviteLinkConfig) (ChatInviteLink, error) {
	var result ChatInviteLink
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditEphemeralMessageCaption 使用此方法可以编辑临时消息的标题。请注意，不保证用户会收到消息编辑事件，尤其是在离线状态下。成功时，返回 True
func (bot *BotAPI) EditEphemeralMessageCaption(config EditEphemeralMessageCaptionConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditEphemeralMessageMedia 使用此方法可以编辑临时消息的媒体。请注意，不保证用户会收到消息编辑事件，尤其是在离线状态下。成功时，返回 True
func (bot *BotAPI) EditEphemeralMessageMedia(config EditEphemeralMessageMediaConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditEphemeralMessageReplyMarkup 使用此方法仅编辑临时消息的回复标记。请注意，不保证用户会收到消息编辑事件，尤其是在离线状态下。成功时，返回 True
func (bot *BotAPI) EditEphemeralMessageReplyMarkup(config EditEphemeralMessageReplyMarkupConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditEphemeralMessageText 使用此方法编辑临时文本消息。请注意，不能保证用户会收到消息编辑事件，尤其是在其离线时。成功后返回 true
func (bot *BotAPI) EditEphemeralMessageText(config EditEphemeralMessageTextConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditForumTopic 使用此方法可以编辑论坛超级群聊或与用户的私人聊天中主题的名称和图标。在超级群聊天的情况下，机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限，除非它是主题的创建者。成功则返回 True
func (bot *BotAPI) EditForumTopic(config EditForumTopicConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditGeneralForumTopic 使用此方法可以编辑论坛超级群聊中“常规”主题的名称。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。成功则返回 True
func (bot *BotAPI) EditGeneralForumTopic(config EditGeneralForumTopicConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditMessageCaption 使用此方法可编辑消息的标题。成功时，如果编辑的不是内联消息，则返回编辑后的消息；否则返回 True
func (bot *BotAPI) EditMessageCaption(config EditMessageCaptionConfig) (MessageOrBool, error) {
	var result MessageOrBool
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditMessageLiveLocation 使用此方法可编辑机器人之前发送的实时位置消息。成功时，如果编辑的不是内联消息，则返回编辑后的消息；否则返回 True
func (bot *BotAPI) EditMessageLiveLocation(config EditMessageLiveLocationConfig) (MessageOrBool, error) {
	var result MessageOrBool
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditMessageMedia 使用此方法可编辑机器人之前发送的消息中的媒体。成功时，如果编辑的不是内联消息，则返回编辑后的消息；否则返回 True
func (bot *BotAPI) EditMessageMedia(config EditMessageMediaConfig) (MessageOrBool, error) {
	var result MessageOrBool
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditMessageReplyMarkup 使用此方法可编辑消息的回复标记。成功时，如果编辑的不是内联消息，则返回编辑后的消息；否则返回 True
func (bot *BotAPI) EditMessageReplyMarkup(config EditMessageReplyMarkupConfig) (MessageOrBool, error) {
	var result MessageOrBool
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditMessageText 使用此方法可编辑消息的文本。成功时，如果编辑的不是内联消息，则返回编辑后的消息；否则返回 True
func (bot *BotAPI) EditMessageText(config EditMessageTextConfig) (MessageOrBool, error) {
	var result MessageOrBool
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditMessageChecklist 使用此方法代表连接的企业帐户编辑清单。成功后，将返回编辑后的消息
func (bot *BotAPI) EditMessageChecklist(config EditMessageChecklistConfig) (Message, error) {
	var result Message
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditMessageWidgetData 使用此方法编辑机器人发送或通过机器人发送（对于内联机器人）的消息中小组件的数据。共享小组件的公共数据每秒最多只能更改一次。成功则返回 True
func (bot *BotAPI) EditMessageWidgetData(config EditMessageWidgetDataConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditSharedWidgetData 使用此方法编辑机器人创建的共享小组件的公共数据。共享小组件每秒最多只能编辑一次。成功则返回 True
func (bot *BotAPI) EditSharedWidgetData(config EditSharedWidgetDataConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditStory 编辑机器人之前代表托管企业帐户发布的故事。需要 can_manage_stories 业务机器人权限。返回成功的故事
func (bot *BotAPI) EditStory(config EditStoryConfig) (Story, error) {
	var result Story
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// EditUserStarSubscription 允许机器人取消或重新启用 Telegram Stars 中付费订阅的延期。成功则返回 True
func (bot *BotAPI) EditUserStarSubscription(config EditUserStarSubscriptionConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// ForwardMessages 使用此方法转发任何类型的多条消息。如果无法找到或转发某些指定的消息，则会跳过这些消息。无法转发服务消息和包含受保护内容的消息。为转发的消息保留相册分组。成功后，将返回已发送消息的 MessageId 数组
func (bot *BotAPI) ForwardMessages(config ForwardMessagesConfig) ([]MessageID, error) {
	var result []MessageID
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetAvailableGifts 返回机器人可以发送给用户和频道聊天的礼物列表。不需要参数。返回 Gifts 对象
func (bot *BotAPI) GetAvailableGifts(config GetAvailableGiftsConfig) (Gifts, error) {
	var result Gifts
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetBusinessAccountGifts 返回托管企业帐户收到和拥有的礼物。需要 can_view_gifts_and_stars 业务机器人权限。成功时返回 OwnedGifts
func (bot *BotAPI) GetBusinessAccountGifts(config GetBusinessAccountGiftsConfig) (OwnedGifts, error) {
	var result OwnedGifts
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetBusinessAccountStarBalance 返回托管企业帐户拥有的 Telegram Stars 数量。需要 can_view_gifts_and_stars 业务机器人权限。成功时返回 StarAmount
func (bot *BotAPI) GetBusinessAccountStarBalance(config GetBusinessAccountStarBalanceConfig) (StarAmount, error) {
	var result StarAmount
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetBusinessConnection 使用此方法获取有关机器人与企业帐户的连接的信息。成功时返回 BusinessConnection 对象
func (bot *BotAPI) GetBusinessConnection(config GetBusinessConnectionConfig) (BusinessConnection, error) {
	var result BusinessConnection
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetChatGifts 返回聊天所拥有的礼物。成功时返回 OwnedGifts
func (bot *BotAPI) GetChatGifts(config GetChatGiftsConfig) (OwnedGifts, error) {
	var result OwnedGifts
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetChatMemberCount 使用此方法可以获取聊天中的成员数量。成功时返回整数
func (bot *BotAPI) GetChatMemberCount(config GetChatMemberCountConfig) (int64, error) {
	var result int64
	resp, err := bot.Request(config)
	if err != nil {
		return 0, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetChatShareThemeBackdrops 获取可用作分享用户或聊天链接界面主题背景的背景图案列表。不需要参数。返回 ChatShareThemeBackdrops 对象
func (bot *BotAPI) GetChatShareThemeBackdrops(config GetChatShareThemeBackdropsConfig) (ChatShareThemeBackdrops, error) {
	var result ChatShareThemeBackdrops
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetCustomEmojiStickers 使用此方法可以通过标识符获取有关自定义表情符号贴纸的信息。返回 Sticker 对象的数组
func (bot *BotAPI) GetCustomEmojiStickers(config GetCustomEmojiStickersConfig) ([]Sticker, error) {
	var result []Sticker
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetForumTopicIconStickers 使用此方法可以获得自定义表情符号贴纸，任何用户都可以将其用作论坛主题图标。不需要参数。返回 Sticker 对象的数组
func (bot *BotAPI) GetForumTopicIconStickers(config GetForumTopicIconStickersConfig) ([]Sticker, error) {
	var result []Sticker
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetManagedBotAccessSettings 使用此方法获取托管机器人的访问设置。成功时返回 BotAccessSettings 对象
func (bot *BotAPI) GetManagedBotAccessSettings(config GetManagedBotAccessSettingsConfig) (BotAccessSettings, error) {
	var result BotAccessSettings
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetManagedBotToken 使用此方法获取托管机器人的令牌。成功时以字符串形式返回令牌
func (bot *BotAPI) GetManagedBotToken(config GetManagedBotTokenConfig) (string, error) {
	var result string
	resp, err := bot.Request(config)
	if err != nil {
		return "", err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetMyDescription 使用此方法获取给定用户语言的当前机器人描述。成功时返回 BotDescription
func (bot *BotAPI) GetMyDescription(config GetMyDescriptionConfig) (BotDescription, error) {
	var result BotDescription
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetMyName 使用此方法获取给定用户语言的当前机器人名称。成功时返回 BotName
func (bot *BotAPI) GetMyName(config GetMyNameConfig) (BotName, error) {
	var result BotName
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetMyShortDescription 使用此方法获取给定用户语言的当前机器人简短描述。成功时返回 BotShortDescription
func (bot *BotAPI) GetMyShortDescription(config GetMyShortDescriptionConfig) (BotShortDescription, error) {
	var result BotShortDescription
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetMyStarBalance 一种获取机器人当前 Telegram Stars 余额的方法。不需要参数。成功时，返回 StarAmount 对象
func (bot *BotAPI) GetMyStarBalance(config GetMyStarBalanceConfig) (StarAmount, error) {
	var result StarAmount
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetStarTransactions 按时间顺序返回机器人的 Telegram Star 交易。成功时，返回 StarTransactions 对象
func (bot *BotAPI) GetStarTransactions(config GetStarTransactionsConfig) (StarTransactions, error) {
	var result StarTransactions
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetUniqueGift 使用此方法按名称获取独特礼物的信息。成功时返回 UniqueGift 对象
func (bot *BotAPI) GetUniqueGift(config GetUniqueGiftConfig) (UniqueGift, error) {
	var result UniqueGift
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetUserChatBoosts 使用此方法获取用户添加到聊天中的提升列表。需要聊天中的管理员权限。返回 UserChatBoosts 对象
func (bot *BotAPI) GetUserChatBoosts(config GetUserChatBoostsConfig) (UserChatBoosts, error) {
	var result UserChatBoosts
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetUserGifts 返回用户拥有和托管的礼物。成功时返回 OwnedGifts
func (bot *BotAPI) GetUserGifts(config GetUserGiftsConfig) (OwnedGifts, error) {
	var result OwnedGifts
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetUserPersonalChatMessages 使用此方法可从给定用户的个人聊天（即当前添加到其个人资料中的聊天）获取最后一条消息。成功时，将返回 Message 对象数组
func (bot *BotAPI) GetUserPersonalChatMessages(config GetUserPersonalChatMessagesConfig) ([]Message, error) {
	var result []Message
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GetUserProfileAudios 使用此方法获取用户的配置文件音频列表。返回 UserProfileAudios 对象
func (bot *BotAPI) GetUserProfileAudios(config GetUserProfileAudiosConfig) (UserProfileAudios, error) {
	var result UserProfileAudios
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// GiftPremiumSubscription 向指定用户赠送 Telegram Premium 订阅。成功则返回 True
func (bot *BotAPI) GiftPremiumSubscription(config GiftPremiumSubscriptionConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// HideGeneralForumTopic 使用此方法可以隐藏论坛超级群聊中的“常规”主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。如果该主题已打开，该主题将自动关闭。成功则返回 True
func (bot *BotAPI) HideGeneralForumTopic(config HideGeneralForumTopicConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// PostStory 代表托管企业帐户发布故事。需要 can_manage_stories 业务机器人权限。返回成功的故事
func (bot *BotAPI) PostStory(config PostStoryConfig) (Story, error) {
	var result Story
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// ReadBusinessMessage 将传入消息标记为代表企业帐户已读。需要 can_read_messages 业务机器人权限。成功则返回 True
func (bot *BotAPI) ReadBusinessMessage(config ReadBusinessMessageConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// RefundStarPayment Telegram Stars 中成功付款的退款。成功则返回 True
func (bot *BotAPI) RefundStarPayment(config RefundStarPaymentConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// RemoveBusinessAccountProfilePhoto 删除托管企业帐户的当前个人资料照片。需要 can_edit_profile_photo 业务机器人权限。成功则返回 True
func (bot *BotAPI) RemoveBusinessAccountProfilePhoto(config RemoveBusinessAccountProfilePhotoConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// RemoveChatVerification 从当前代表机器人代表的组织验证的聊天中删除验证。成功则返回 True
func (bot *BotAPI) RemoveChatVerification(config RemoveChatVerificationConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// RemoveMyProfilePhoto 删除机器人的个人资料照片。不需要参数。成功则返回 True
func (bot *BotAPI) RemoveMyProfilePhoto(config RemoveMyProfilePhotoConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// RemoveUserVerification 删除当前代表机器人代表的组织进行验证的用户的验证。成功则返回 True
func (bot *BotAPI) RemoveUserVerification(config RemoveUserVerificationConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// ReopenForumTopic 使用此方法可以重新打开论坛超级群聊中已关闭的主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限，除非它是主题的创建者。成功则返回 True
func (bot *BotAPI) ReopenForumTopic(config ReopenForumTopicConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// ReopenGeneralForumTopic 使用此方法可以在论坛超级群聊天中重新打开已关闭的“常规”主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。如果主题已隐藏，则该主题将自动取消隐藏。成功则返回 True
func (bot *BotAPI) ReopenGeneralForumTopic(config ReopenGeneralForumTopicConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// ReplaceManagedBotToken 使用此方法可撤销托管机器人的当前令牌并生成新令牌。成功时以字符串形式返回新令牌
func (bot *BotAPI) ReplaceManagedBotToken(config ReplaceManagedBotTokenConfig) (string, error) {
	var result string
	resp, err := bot.Request(config)
	if err != nil {
		return "", err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// ReplaceStickerInSet 使用此方法可将贴纸集中的现有贴纸替换为新贴纸。该方法相当于先调用deleteStickerFromSet，然后调用addStickerToSet，然后调用setStickerPositionInSet。成功则返回 True
func (bot *BotAPI) ReplaceStickerInSet(config ReplaceStickerInSetConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// RepostStory 代表企业帐户从另一个企业帐户重新发布故事。两个企业帐户必须由同一机器人管理，并且源帐户上的故事必须由机器人发布（或重新发布）。需要两个企业账户都拥有 can_manage_stories 业务机器人权限。返回成功的故事
func (bot *BotAPI) RepostStory(config RepostStoryConfig) (Story, error) {
	var result Story
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SavePreparedInlineMessage 存储小程序用户可以发送的消息。返回一个PreparedInlineMessage对象
func (bot *BotAPI) SavePreparedInlineMessage(config SavePreparedInlineMessageConfig) (PreparedInlineMessage, error) {
	var result PreparedInlineMessage
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SavePreparedKeyboardButton 存储用户可以在迷你应用程序中使用的键盘按钮。返回一个PreparedKeyboardButton 对象
func (bot *BotAPI) SavePreparedKeyboardButton(config SavePreparedKeyboardButtonConfig) (PreparedKeyboardButton, error) {
	var result PreparedKeyboardButton
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SendChatJoinRequestWebApp 使用此方法通过在决定结果之前向用户显示迷你应用程序来处理收到的聊天加入请求查询。调用answerChatJoinRequestQuery根据用户与小应用的交互来解析加入请求查询。成功则返回 True
func (bot *BotAPI) SendChatJoinRequestWebApp(config SendChatJoinRequestWebAppConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SendChecklist 使用此方法代表连接的企业帐户发送清单。成功后，将返回发送的消息
func (bot *BotAPI) SendChecklist(config SendChecklistConfig) (Message, error) {
	var result Message
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SendGift 向给定用户或频道聊天发送礼物。接收者无法将礼物转换为 Telegram Stars。成功则返回 True
func (bot *BotAPI) SendGift(config SendGiftConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SendLivePhoto 使用此方法发送实时照片。成功后，将返回发送的消息
func (bot *BotAPI) SendLivePhoto(config SendLivePhotoConfig) (Message, error) {
	var result Message
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SendMessageDraft 使用此方法可以在生成消息时将部分消息流式传输给用户。请注意，流式传输的草稿是短暂的，并且充当临时的 30 秒预览 - 一旦输出最终确定，您必须使用完整的消息调用 sendMessage 才能将其保留在用户的聊天中。成功则返回 True
func (bot *BotAPI) SendMessageDraft(config SendMessageDraftConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SendPaidMedia 使用此方法发送付费媒体。成功后，将返回发送的消息
func (bot *BotAPI) SendPaidMedia(config SendPaidMediaConfig) (Message, error) {
	var result Message
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SendRichMessage 使用此方法发送丰富的消息。如果消息包含带有媒体元素的块，则机器人必须有权将媒体发送到聊天。成功后，将返回发送的消息
func (bot *BotAPI) SendRichMessage(config SendRichMessageConfig) (Message, error) {
	var result Message
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SendRichMessageDraft 使用此方法在生成消息时将部分丰富消息流式传输给用户。请注意，流式传输的草稿是短暂的，并且充当临时的 30 秒预览 - 一旦输出最终确定，您必须使用完整的消息调用 sendRichMessage 才能将其保留在用户的聊天中。成功则返回 True
func (bot *BotAPI) SendRichMessageDraft(config SendRichMessageDraftConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SendSharedWidget 使用此方法再次发送机器人创建的共享小组件。目前在生产环境中，小组件只能发送到私人聊天，并且发送的小组件会自动受内容保护。成功后，将返回发送的消息
func (bot *BotAPI) SendSharedWidget(config SendSharedWidgetConfig) (Message, error) {
	var result Message
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SendWidget 使用此方法发送带有 HTML 小组件的消息。目前在生产环境中，小组件只能发送到私人聊天，并且发送的小组件会自动受内容保护。成功后，将返回发送的消息
func (bot *BotAPI) SendWidget(config SendWidgetConfig) (Message, error) {
	var result Message
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetBusinessAccountBio 更改托管企业帐户的简介。需要 can_change_bio 业务机器人权限。成功则返回 True
func (bot *BotAPI) SetBusinessAccountBio(config SetBusinessAccountBioConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetBusinessAccountGiftSettings 更改与托管企业帐户中收到的礼物相关的隐私设置。需要 can_change_gift_settings 业务机器人权限。成功则返回 True
func (bot *BotAPI) SetBusinessAccountGiftSettings(config SetBusinessAccountGiftSettingsConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetBusinessAccountName 更改托管企业帐户的名字和姓氏。需要 can_change_name 业务机器人权限。成功则返回 True
func (bot *BotAPI) SetBusinessAccountName(config SetBusinessAccountNameConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetBusinessAccountProfilePhoto 更改托管企业帐户的个人资料照片。需要 can_edit_profile_photo 业务机器人权限。成功则返回 True
func (bot *BotAPI) SetBusinessAccountProfilePhoto(config SetBusinessAccountProfilePhotoConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetBusinessAccountUsername 更改托管企业帐户的用户名。需要 can_change_username 业务机器人权限。成功则返回 True
func (bot *BotAPI) SetBusinessAccountUsername(config SetBusinessAccountUsernameConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetCustomEmojiStickerSetThumbnail 使用此方法设置自定义表情符号贴纸集的缩略图。成功则返回 True
func (bot *BotAPI) SetCustomEmojiStickerSetThumbnail(config SetCustomEmojiStickerSetThumbnailConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetGameScore 使用此方法可设置指定游戏的分数。成功时，如果编辑的不是内联消息，则返回编辑后的消息；否则返回 True
func (bot *BotAPI) SetGameScore(config SetGameScoreConfig) (MessageOrBool, error) {
	var result MessageOrBool
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetManagedBotAccessSettings 使用此方法更改托管机器人的访问设置。成功则返回 True
func (bot *BotAPI) SetManagedBotAccessSettings(config SetManagedBotAccessSettingsConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetMessageReaction 使用此方法可以更改对消息的所选反应。无法响应某些类型的服务消息。从频道自动转发到其讨论组的消息与频道中的消息具有相同的可用反应。机器人不能使用付费反应。成功则返回 True
func (bot *BotAPI) SetMessageReaction(config SetMessageReactionConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetMyDescription 使用此方法更改机器人的描述，如果聊天为空，则该描述会显示在与机器人的聊天中。成功则返回 True
func (bot *BotAPI) SetMyDescription(config SetMyDescriptionConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetMyName 使用此方法更改机器人的名称。成功则返回 True
func (bot *BotAPI) SetMyName(config SetMyNameConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetMyProfilePhoto 更改机器人的个人资料照片。成功则返回 True
func (bot *BotAPI) SetMyProfilePhoto(config SetMyProfilePhotoConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetMySettings 使用此方法更改机器人的设置，包括内联模式、隐私模式、能否被添加到群组、私人聊天中的论坛主题模式以及接收回调查询的模式。未指定的设置保持不变。成功则返回 True
func (bot *BotAPI) SetMySettings(config SetMySettingsConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetMyShortDescription 使用此方法更改机器人的简短描述，该描述显示在机器人的个人资料页面上，并在用户共享机器人时与链接一起发送。成功则返回 True
func (bot *BotAPI) SetMyShortDescription(config SetMyShortDescriptionConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetPassportDataErrors 通知用户他们提供的某些 Telegram Passport 元素包含错误。在错误得到修复之前，用户将无法重新向您提交护照（您返回错误的字段的内容必须更改）。成功则返回 True
func (bot *BotAPI) SetPassportDataErrors(config SetPassportDataErrorsConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetStickerEmojiList 使用此方法可以更改分配给常规或自定义表情符号贴纸的表情符号列表。该贴纸必须属于机器人创建的贴纸集。成功则返回 True
func (bot *BotAPI) SetStickerEmojiList(config SetStickerEmojiListConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetStickerKeywords 使用此方法可以更改分配给常规或自定义表情符号贴纸的搜索关键字。该贴纸必须属于机器人创建的贴纸集。成功则返回 True
func (bot *BotAPI) SetStickerKeywords(config SetStickerKeywordsConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetStickerMaskPosition 使用此方法可以更改蒙版贴纸的蒙版位置。该贴纸必须属于机器人创建的贴纸集。成功则返回 True
func (bot *BotAPI) SetStickerMaskPosition(config SetStickerMaskPositionConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetStickerSetThumbnail 使用此方法设置常规或蒙版贴纸集的缩略图。缩略图文件的格式必须与集合中贴纸的格式匹配。成功则返回 True
func (bot *BotAPI) SetStickerSetThumbnail(config SetStickerSetThumbnailConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetStickerSetTitle 使用此方法设置创建的贴纸集的标题。成功则返回 True
func (bot *BotAPI) SetStickerSetTitle(config SetStickerSetTitleConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// SetUserEmojiStatus 更改给定用户的表情符号状态，该用户之前允许机器人通过迷你应用程序方法 requestEmojiStatusAccess 管理其表情符号状态。成功则返回 True
func (bot *BotAPI) SetUserEmojiStatus(config SetUserEmojiStatusConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// StopMessageLiveLocation 使用此方法可停止机器人之前发送的实时位置消息的更新。成功时，如果编辑的不是内联消息，则返回编辑后的消息；否则返回 True
func (bot *BotAPI) StopMessageLiveLocation(config StopMessageLiveLocationConfig) (MessageOrBool, error) {
	var result MessageOrBool
	resp, err := bot.Request(config)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// TransferBusinessAccountStars 将 Telegram Stars 从企业帐户余额转移到机器人的余额。需要 can_transfer_stars 业务机器人权限。成功则返回 True
func (bot *BotAPI) TransferBusinessAccountStars(config TransferBusinessAccountStarsConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// TransferGift 将拥有的独特礼物转让给其他用户。需要 can_transfer_and_upgrade_gifts 业务机器人权限。如果转账已付款，则需要 can_transfer_stars 业务机器人权限。成功则返回 True
func (bot *BotAPI) TransferGift(config TransferGiftConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// UnhideGeneralForumTopic 使用此方法可以取消隐藏论坛超级群聊中的“常规”主题。机器人必须是聊天中的管理员才能正常工作，并且必须具有 can_manage_topics 管理员权限。成功则返回 True
func (bot *BotAPI) UnhideGeneralForumTopic(config UnhideGeneralForumTopicConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// UnpinAllForumTopicMessages 使用此方法可清除论坛超级群聊或与用户的私人聊天中论坛主题中的固定消息列表。在超级群聊天的情况下，机器人必须是聊天中的管理员才能正常工作，并且必须在超级群中拥有 can_pin_messages 管理员权限。成功则返回 True
func (bot *BotAPI) UnpinAllForumTopicMessages(config UnpinAllForumTopicMessagesConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// UnpinAllGeneralForumTopicMessages 使用此方法可以清除常规论坛主题中固定消息的列表。机器人必须是聊天中的管理员才能正常工作，并且必须在超级群中拥有 can_pin_messages 管理员权限。成功则返回 True
func (bot *BotAPI) UnpinAllGeneralForumTopicMessages(config UnpinAllGeneralForumTopicMessagesConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// UpgradeGift 将给定的常规礼物升级为独特的礼物。需要 can_transfer_and_upgrade_gifts 业务机器人权限。如果升级已付费，还需要 can_transfer_stars 业务机器人。成功则返回 True
func (bot *BotAPI) UpgradeGift(config UpgradeGiftConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// VerifyChat 代表机器人所代表的组织验证聊天。成功则返回 True
func (bot *BotAPI) VerifyChat(config VerifyChatConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// VerifyUser 代表机器人所代表的组织验证用户。成功则返回 True
func (bot *BotAPI) VerifyUser(config VerifyUserConfig) (bool, error) {
	var result bool
	resp, err := bot.Request(config)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(resp.Result, &result)
	return result, err
}

// defaultResponseHeaderTimeout 是默认 HTTP 客户端等待响应头的上限。
// 它从请求体发送完毕后开始计时，因此不会限制大文件上传本身的耗时；
// 只需要大于长轮询的 timeout，即可防止网络异常时请求永久挂起。
const defaultResponseHeaderTimeout = 2 * time.Minute

func newDefaultHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = defaultResponseHeaderTimeout
	return &http.Client{Transport: transport}
}

// redactError 把错误信息里的机器人 token 替换掉，避免网络错误（*url.Error 会带上完整 URL）把 token 打进日志。
func (bot *BotAPI) redactError(err error) error {
	if err == nil || bot.Token == "" || !strings.Contains(err.Error(), bot.Token) {
		return err
	}
	return &redactedError{msg: strings.ReplaceAll(err.Error(), bot.Token, "<token>"), err: err}
}

type redactedError struct {
	msg string
	err error
}

func (e *redactedError) Error() string { return e.msg }
func (e *redactedError) Unwrap() error { return e.err }
