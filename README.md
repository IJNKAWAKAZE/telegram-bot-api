# telegram-bot-api

一个面向 Go 的 Telegram Bot API SDK，模块路径为：

```text
github.com/ijnkawakaze/telegram-bot-api
```

它在标准 `BotAPI` 之上增加了一层 `Bot` 处理器，适合快速编写轮询机器人，也保留完整的底层 Telegram API 调用能力。

## 特性

- 支持长轮询和 Webhook。
- `Context` 风格处理器：`c.Reply`、`c.ReplyPhoto`、`c.Args`、`c.Answer`、`c.Edit` 等快捷方法，不用再手动拼 chatID、messageID。
- 命令、私聊命令、回调查询、图片命令、回复命令、内联查询、入群/退群、入群申请等路由。
- 中间件和分组：`AdminOnly`、`OwnerOnly`、`PrivateOnly`、`GroupOnly`，也可以自定义。
- 键盘构造器：链式构建内联键盘，按钮可以绑定给指定用户，并检查回调数据长度。
- 按聊天并发处理更新，支持优雅退出。
- 等待用户下一条消息、临时回调、延迟删除，存储可替换为 Redis 等持久化实现。
- 大部分类型和方法使用中文注释，便于阅读。
- 当前同步到 Telegram Bot API 10.5。

## 安装

```bash
go get github.com/ijnkawakaze/telegram-bot-api
```

如果你在本地修改了 SDK，并希望另一个项目直接使用本地工作区，可以在 `go.mod` 中增加：

```go
replace github.com/ijnkawakaze/telegram-bot-api => ../telegram-bot-api
```

`../telegram-bot-api` 是相对目标项目模块文件的路径，请按实际目录调整。

## 快速开始

### 轮询模式

```go
package main

import (
	"log"

	tgbotapi "github.com/ijnkawakaze/telegram-bot-api"
)

func main() {
	bot, err := tgbotapi.NewBotAPI("YOUR_BOT_TOKEN")
	if err != nil {
		log.Fatal(err)
	}

	handler := bot.AddHandle()

	handler.Command("start", func(c *tgbotapi.Context) error {
		_, err := c.Reply("你好，我是机器人")
		return err
	})

	handler.Run()
}
```

`NewBotAPI` 会立即调用 `getMe` 获取机器人信息；失败时返回错误，可以提前发现 token 或网络问题。

从 Bot API 10.5 起，`getMe` 返回 `BotFullInfo`，`bot.Self` 也是 `BotFullInfo`。`bot.Self.ID`、`bot.Self.UserName` 等常用字段用法不变；`CanJoinGroups`、`SupportsInlineQueries` 等只属于机器人的字段已从 `User` 移到 `BotFullInfo`。

## 核心概念

### `BotAPI`

`BotAPI` 是最底层的 Telegram API 客户端：

```go
bot, err := tgbotapi.NewBotAPI("TOKEN")
```

它负责：

- 发送请求：`bot.Send(config)`
- 原始请求：`bot.Request(config)`
- 获取更新：`bot.GetUpdatesChan(config)`
- 文件下载：`bot.GetFileDirectURL(fileID)`

### `Bot`

`Bot` 是处理器和状态层：

```go
handler := bot.AddHandle()
```

`Bot` 内嵌了 `*BotAPI`，所以 `handler` 也可以直接调用 `Send`、`SendText` 等 API 方法：

```go
handler.SendText(chatID, "hello")
```

推荐做法是：

- 用 `bot` 处理 Telegram API 调用。
- 用 `handler` 注册命令、回调和等待状态。
- 最后调用 `handler.Run()` 启动长轮询。

## 并发与退出

`Run` / `RunContext` 会按聊天分发更新：

- 同一个聊天（私聊按用户）里的更新严格按到达顺序逐条处理，所以"等待下一条消息"之类的状态不会乱序。
- 不同聊天之间并发处理，一个慢处理器不会卡住其他群。
- 同时执行的处理器数量默认最多 `DefaultMaxConcurrency`（64），可以通过 `handler.MaxConcurrency` 调整；设为 `1` 则恢复为所有更新串行处理。

开启并发后，处理器里如果读写跨聊天共享的全局变量（map、切片、计数器等），需要自己加锁。

`NewBotAPI` 创建的默认 HTTP 客户端在请求发出后最多等待 2 分钟响应头，网络异常时长轮询不会永久卡住；需要自定义代理或超时可以用 `NewBotAPIWithClient`。网络错误信息里的 token 会被替换为 `<token>`，可以放心打印到日志。

需要优雅退出时使用 `RunContext`：取消 `ctx` 后会停止拉取更新，并等待正在执行的处理器结束后再返回。

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

if err := handler.RunContext(ctx); err != nil && !errors.Is(err, context.Canceled) {
	log.Println(err)
}
```

## 发送消息

### 普通文本

```go
message := tgbotapi.NewMessage(chatID, "hello")
message.ParseMode = tgbotapi.ModeMarkdownV2
bot.Send(message)
```

也可以使用快捷方法：

```go
bot.SendText(chatID, "hello")
bot.SendMarkdownV2(chatID, "**hello**", messageID)
bot.ReplyText(chatID, messageID, "回复这条消息")
```

### 图片和文件

```go
data, _ := os.ReadFile("photo.jpg")
bot.SendPhotoBytes(chatID, data, "photo.jpg")
```

```go
doc := tgbotapi.NewDocument(chatID, tgbotapi.FilePath("./report.pdf"))
doc.Caption = "报告"
bot.Send(doc)
```

常用的文件表示：

- `tgbotapi.FileBytes{Name: "x.jpg", Bytes: data}`
- `tgbotapi.FileReader{Name: "x.jpg", Reader: reader}`
- `tgbotapi.FilePath("path/to/file")`
- `tgbotapi.FileURL("https://example.com/file.jpg")`

### 媒体组

```go
photo := tgbotapi.NewInputMediaPhoto(tgbotapi.FilePath("1.jpg"))
video := tgbotapi.NewInputMediaVideo(tgbotapi.FileURL("https://example.com/v.mp4"))
mediaGroup := tgbotapi.NewMediaGroup(chatID, []interface{}{photo, video})
bot.SendMediaGroup(mediaGroup)
```

## 处理器

处理器的签名是 `func(c *tgbotapi.Context) error`。`Context` 内嵌了 `Update`，所以 `c.Message`、`c.CallbackQuery`、`c.ChatID()`、`c.UserID()` 都可以直接用。

### 注册

```go
handler.Command("help", h)          // 私聊和群组都响应，"help" 和 "/help" 等价
handler.PrivateCommand("bind", h)   // 只在私聊响应
handler.PhotoCommand("recruit", h)  // 图片说明文字以 /recruit 开头
handler.ReplyCommand("recruit", h)  // 回复某条消息时使用 /recruit
handler.Callback("sign", h)         // 回调数据第一段为 sign
handler.Inline("干员", h)            // 内联查询前缀
handler.Wait("setToken", h)         // 等待用户下一条私聊消息
handler.OnNewMember(h)
handler.OnLeftMember(h)
handler.OnJoinRequest(h)
handler.Handle(matchFunc, h)        // 自定义匹配，优先级最高
handler.Observe(matchFunc, h)       // 只观察，不影响后续路由
```

路由规则：

- `/cmd@其他机器人` 会被忽略，只处理发给本机器人或没有 @ 后缀的命令。
- 私聊中命令优先于等待状态，用户在等待状态下发送 `/help` 不会被当作等待的回复。
- `Callback` 注册的处理器返回后，如果没有调用过 `Answer` 或 `Alert`，会自动发送空应答，消除按钮的加载状态。

### `Context` 常用方法

```go
c.Command()        // 命令名（不含 / 和 @）
c.Args()           // 命令参数；回调查询时为回调数据第一段之后的各段
c.Arg(0)           // 第 0 个参数，越界返回 ""
c.Text()           // 文本，媒体消息为说明文字，内联查询为查询文本
c.Msg()            // 相关消息，回调查询时为按钮所在的消息
c.Data()           // 解析后的回调数据

c.Send("文本")                                  // 发到当前聊天
c.Reply("文本", tgbotapi.WithMarkdownV2())      // 回复当前消息
c.ReplyPhoto(tgbotapi.FileBytes{Name: "a.png", Bytes: pic},
	tgbotapi.WithCaption("说明"), tgbotapi.WithKeyboard(kb), tgbotapi.DeleteAfter(10*time.Minute))
c.ReplyDocument(file)

c.Answer("")              // 应答回调查询
c.Alert("这不是你的角色！")  // 弹窗应答
c.Edit("新文本", tgbotapi.WithKeyboard(kb))   // 修改按钮所在消息
c.EditKeyboard(nil)       // 移除键盘
c.Delete()                // 删除当前消息
c.DeleteAfter(time.Minute)

c.Wait("setToken", data)  // 让该用户的下一条私聊消息进入 Wait("setToken") 处理器
c.WaitData()              // 在 Wait 处理器中取回 data

c.Set("account", acc)     // 中间件向处理器传值
c.Get("account")
c.API()                   // 底层 *BotAPI
```

发送选项：`WithReplyTo`、`WithoutReply`、`WithKeyboard`、`WithMarkdownV2`、`WithHTML`、`WithParseMode`、`WithCaption`、`Silent`、`Protected`、`DeleteAfter`。没有 `Context` 时可以用 `handler.SendTo(chatID, text, opts...)`、`handler.SendPhotoTo`、`handler.SendDocumentTo`。

### 键盘

```go
kb := tgbotapi.NewKeyboard().
	Row(tgbotapi.Btn("签到", "sign", player.Uid).For(userID)).
	Grid(2, buttons...).
	Row(tgbotapi.URLBtn("官网", "https://example.com"))

c.Reply("选择角色", tgbotapi.WithKeyboard(kb))

handler.Callback("sign", func(c *tgbotapi.Context) error {
	uid := c.Arg(0) // player.Uid
	...
})
```

- `Btn(text, parts...)` 把各段用逗号拼成回调数据，第一段就是 `Callback` 的前缀。
- `.For(userID)` 把按钮绑定给某个用户。其他人点击时不会进入处理器，而是弹窗提示"这不是你的按钮！"。`c.Args()` 和 `c.Data()` 不会包含这一段。
- 某一段含逗号，或者总长度超过 64 字节时，发送会返回错误，不会等到 Telegram 报错。
- 其他按钮类型（Web App、登录等）用 `RawBtn(tgbotapi.InlineKeyboardButton{...})`。

一次性按钮：处理器不需要预先注册，用完即失效，适合确认对话框。

```go
id, err := handler.RegisterEphemeral(func(c *tgbotapi.Context) error {
	return c.Edit("已确认")
}, tgbotapi.DefaultEphemeralCallbackTTL, c.UserID())
kb := tgbotapi.NewKeyboard().Row(tgbotapi.Btn("确认", id))
```

### 中间件和分组

```go
handler.Use(logging) // 全局中间件，作用于所有处理器（包括旧版 NewXxxProcessor）

admin := handler.Group(tgbotapi.GroupOnly(), tgbotapi.AdminOnly(tgbotapi.AdminCanRestrictMembers))
admin.Command("ban", banHandle)
admin.Command("mute", muteHandle)

handler.Group(tgbotapi.OwnerOnly()).PrivateCommand("broadcast", broadcastHandle)
```

中间件的类型是 `func(next tgbotapi.HandlerFunc) tgbotapi.HandlerFunc`，按添加顺序由外到内执行：

```go
func logging(next tgbotapi.HandlerFunc) tgbotapi.HandlerFunc {
	return func(c *tgbotapi.Context) error {
		start := time.Now()
		err := next(c)
		log.Println(c.Command(), time.Since(start), err)
		return err
	}
}
```

- `AdminOnly(permissions)`：只允许群创建者或管理员。`permissions` 是 `AdminCanXxx` 的组合，传 0 表示不检查具体权限。查询管理员信息失败时会把错误交给 `OnError`，不会误判为"无权限"。
- `OwnerOnly()`：只允许 `handler.OwnerID`（或 `SetOwnerID`）对应的用户。
- `PrivateOnly()`、`GroupOnly()`：限制聊天类型。

### 错误、拒绝提示和日志

```go
handler.OnError = func(c *tgbotapi.Context, err error) {
	// 处理器返回的错误和 panic 都会到这里，默认打印日志
}
handler.OnDenied = func(c *tgbotapi.Context, reason tgbotapi.Denial) {
	// 权限中间件拒绝时调用；默认回调查询弹窗、消息则回复 tgbotapi.DefaultDeniedText(reason)
}
handler.LogCommands = true // 打印"用户 X 执行了 Y 操作"，默认关闭
```

### 等待状态和延迟删除的存储

等待状态（`Wait`/`SetWaitMessage`）和延迟删除（`DeleteAfter`/`DeleteLater`）默认存在内存里，重启后会丢失。需要持久化时，实现下面的接口并在 `Run` 之前赋值：

```go
handler.WaitStore = myRedisWaitStore   // tgbotapi.WaitStore: Set / Get / Take / Delete
handler.DeleteStore = myRedisDeleteStore // tgbotapi.DeleteStore: Add / PopDue
```

延迟删除由 `Run`/`Serve` 在后台每秒检查一次。使用持久化存储时，重启后到期的任务会继续执行。

### 旧版写法

`NewCommandProcessor`、`NewCallBackProcessor`、`NewWaitMessageProcessor`、`NewAdminCommandProcessor`、`RequireAdmin` 等 `func(update tgbotapi.Update) error` 签名的方法仍然可用，内部会转换成新的路由。它们和新写法可以混用，也同样受全局中间件影响。区别是旧版 `NewCallBackProcessor` 不会自动应答回调查询。

## 群成员相关

入群、退群、入群申请见上面的 `OnNewMember`、`OnLeftMember`、`OnJoinRequest`。

底层管理能力：

```go
ok, err := bot.CheckAdmin(chatID, userID, tgbotapi.AdminCanRestrictMembers) // 区分"不是管理员"和"查询失败"
bot.MuteMember(chatID, userID, time.Now().Add(time.Hour))                    // 禁言，零值时间表示永久
bot.RestrictMember(chatID, userID, tgbotapi.ChatPermissions{CanSendMessages: true}, time.Time{})
bot.UnrestrictMember(chatID, userID)                                         // 恢复为群默认权限
bot.RestrictChatMember(chatID, userID, tgbotapi.NoMessagesPermission)
bot.BanChatMember(chatID, userID)
bot.UnbanChatMember(chatID, userID)
bot.ApproveChatJoinRequest(chatID, userID)
bot.DeclineChatJoinRequest(chatID, userID)
```

## 下载文件

```go
body, extension, err := bot.DownloadFile(fileID)
if err != nil {
	return err
}
defer body.Close()
```

```go
data, extension, err := bot.DownloadFileBytes(fileID)
```

## 删除消息

### 立即删除

```go
update.Message.Delete(bot)
update.CallbackQuery.Delete(bot)
```

### 延迟删除

推荐使用 `Bot` 的延迟删除：任务保存在 `DeleteStore` 中，由 `Run`/`Serve` 执行，可以持久化。

```go
c.Reply("10 秒后消失", tgbotapi.DeleteAfter(10*time.Second))
c.DeleteAfter(10 * time.Second)
handler.DeleteLater(chatID, messageID, 10*time.Second)
```

下面两种方式基于内存定时器，进程退出后任务丢失：

```go
update.Message.DeleteAfter(10*time.Second, bot)
```

### 批量清理器

```go
cleaner := tgbotapi.NewMessageCleaner(bot)
defer cleaner.Close()

cleaner.DeleteAfter(chatID, messageID, 5*time.Second)
```

`MessageCleaner.Close()` 会等待正在执行的删除任务结束。

## `ExpiringSet`

适合保存“待验证成员”“临时授权”等有过期时间的状态。

```go
set := tgbotapi.NewExpiringSet()
set.Add(userKey, 5*time.Minute)

if set.Contains(userKey) {
	// 尚未过期
}

if set.Pop(userKey) {
	// 取出并删除，且尚未过期
}
```

## Webhook 模式

基础用法：

```go
bot, err := tgbotapi.NewBotAPI("TOKEN")
if err != nil {
	log.Fatal(err)
}

updates := bot.ListenForWebhook("/" + bot.Token)
for update := range updates {
	// 处理 update
}

http.ListenAndServe(":8443", nil)
```

如果想在 Webhook 模式下继续使用 `Bot` 注册的命令、回调和等待处理器，把通道交给 `Serve`，调度方式与 `Run` 相同：

```go
handler := bot.AddHandle()
// handler.Command(...)

updates := bot.ListenForWebhook("/" + bot.Token)
go http.ListenAndServe(":8443", nil)

if err := handler.Serve(ctx, updates); err != nil {
	log.Println(err)
}
```

也可直接处理单个请求：

```go
update, err := bot.HandleUpdate(r)
```

Webhook 部署时还需要在 Telegram 侧设置：

```text
https://你的域名:8443/<bot_token>
```

生产环境建议使用 Nginx 或 Caddy 提供 TLS。

## 常用工具

### 转义 MarkdownV2

```go
text := tgbotapi.EscapeText(tgbotapi.ModeMarkdownV2, "hello_world")
bot.SendMarkdownV2(chatID, text)
```

### 判断消息是否发给机器人

```go
if bot.IsMessageToMe(update.Message) {
	// 处理
}
```

### 获取机器人信息

```go
me, err := bot.GetMe()
```

## 目录结构

```text
bot.go       BotAPI 客户端、HTTP 请求、轮询和 Webhook
configs.go   Telegram API 请求配置类型
types.go     Telegram API 对象类型
helpers.go   创建请求配置的构造函数
handler.go   Bot 路由、处理器注册、中间件、运行和旧版兼容方法
context.go   Context 和发送选项
keyboard.go  内联键盘构造器
store.go     等待状态与延迟删除的存储接口和内存实现
dispatch.go  按聊天并发调度
custom.go    权限、成员管理和其他快捷方法
passport.go  Telegram Passport 相关类型
params.go    HTTP 参数处理
```

## 本地开发调试

当同时开发 SDK 和业务项目时，推荐使用 `replace` 指向本地目录：

```go
// 业务项目 go.mod
replace github.com/ijnkawakaze/telegram-bot-api => ../telegram-bot-api
```

然后在业务项目中：

```go
bot, _ := tgbotapi.NewBotAPI("TOKEN")
handler := bot.AddHandle()
```

如果业务代码只需要一个变量，也可以让 `Bot` 同时承担 API 和处理器职责：

```go
bot := &tgbotapi.Bot{BotAPI: api}
```

## 参考

- [Telegram Bot API](https://core.telegram.org/bots/api)
- [BotFather](https://t.me/botfather)

## 许可证

本项目基于 [go-telegram-bot-api/telegram-bot-api](https://github.com/go-telegram-bot-api/telegram-bot-api) 修改而来，以 MIT 许可证发布，详见 [LICENSE](LICENSE)。
