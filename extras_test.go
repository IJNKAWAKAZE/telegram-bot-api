package tgbotapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf16"
)

func TestEscapeText(t *testing.T) {
	if got := EscapeMarkdownV2(`a\b_c.`); got != `a\\b\_c\.` {
		t.Fatalf("MarkdownV2 = %q", got)
	}
	if got := EscapeText(ModeHTML, `<a&"b">`); got != `&lt;a&amp;&quot;b&quot;&gt;` {
		t.Fatalf("HTML = %q", got)
	}
	if got := EscapeText("", "plain_text"); got != "plain_text" {
		t.Fatalf("unknown mode must keep text, got %q", got)
	}
}

func TestMention(t *testing.T) {
	u := &User{ID: 7, FirstName: "A_b", LastName: "<c>"}
	if got := u.Mention(ModeMarkdownV2); got != `[A\_b <c\>](tg://user?id=7)` {
		t.Fatalf("MarkdownV2 = %q", got)
	}
	if got := u.Mention(ModeHTML); got != `<a href="tg://user?id=7">A_b &lt;c&gt;</a>` {
		t.Fatalf("HTML = %q", got)
	}
	if got := u.Mention(""); got != "A_b <c>" {
		t.Fatalf("plain = %q", got)
	}
}

func TestSplitText(t *testing.T) {
	units := func(s string) int { return len(utf16.Encode([]rune(s))) }
	check := func(name, text string, limit int) []string {
		t.Helper()
		chunks := SplitText(text, limit)
		if strings.Join(chunks, "") != text {
			t.Fatalf("%s: chunks do not join back to the original", name)
		}
		for i, c := range chunks {
			if units(c) > limit {
				t.Fatalf("%s: chunk %d has %d units, limit %d", name, i, units(c), limit)
			}
			if c == "" {
				t.Fatalf("%s: empty chunk", name)
			}
		}
		return chunks
	}

	if got := SplitText("short", 0); len(got) != 1 || got[0] != "short" {
		t.Fatalf("short = %q", got)
	}
	if got := SplitText("", 0); len(got) != 0 {
		t.Fatalf("empty = %q", got)
	}
	// 优先在换行处切开
	chunks := check("newline", "aaaaaaa\nbbbbbbb\nccccccc", 10)
	if chunks[0] != "aaaaaaa\n" {
		t.Fatalf("newline split = %q", chunks)
	}
	// 表情占两个码元
	check("emoji", strings.Repeat("😀", 9), 4)
	// 不切开转义序列
	for _, c := range check("escape", strings.Repeat(`\.`, 20), 7) {
		if trailing := len(c) - len(strings.TrimRight(c, `\`)); trailing%2 == 1 {
			t.Fatalf("chunk ends inside an escape sequence: %q", c)
		}
	}
	check("long", strings.Repeat("字", 9000), MaxMessageLength)
}

func TestSendAcceptsNonMessageResult(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	if _, err := b.Send(NewDeleteMessage(1, 2)); err != nil {
		t.Fatalf("Send(deleteMessage) = %v", err)
	}
	if _, err := b.Send(NewChatAction(1, ChatTyping)); err != nil {
		t.Fatalf("Send(sendChatAction) = %v", err)
	}
	msg, err := b.Send(NewMessage(1, "hi"))
	if err != nil || msg.MessageID != 99 {
		t.Fatalf("Send(sendMessage) = %+v, %v", msg, err)
	}
}

func TestSendToSplitsLongText(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	kb, _ := NewKeyboard().Row(Btn("ok", "ok")).Build()
	text := strings.Repeat("一行文字\n", 2000) // 10000 个码元
	if _, err := b.SendTo(1, text, WithReplyTo(5), WithKeyboard(kb)); err != nil {
		t.Fatal(err)
	}
	calls := r.find("sendMessage")
	if len(calls) != 3 {
		t.Fatalf("want 3 messages, got %d", len(calls))
	}
	var joined string
	for i, call := range calls {
		joined += call.form.Get("text")
		hasReply := call.form.Get("reply_parameters") != "" || call.form.Get("reply_to_message_id") != ""
		if hasReply != (i == 0) {
			t.Fatalf("message %d reply = %v", i, hasReply)
		}
		if hasMarkup := call.form.Get("reply_markup") != ""; hasMarkup != (i == len(calls)-1) {
			t.Fatalf("message %d markup = %v", i, hasMarkup)
		}
	}
	if joined != text {
		t.Fatal("split messages do not join back to the original text")
	}
}

func TestSendAlbumChunks(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	files := make([]RequestFileData, 11)
	for i := range files {
		files[i] = FileID(fmt.Sprintf("f%d", i))
	}
	if _, err := b.SendAlbumTo(1, files, WithCaption("标题"), WithReplyTo(5)); err != nil {
		t.Fatal(err)
	}
	groups := r.find("sendMediaGroup")
	if len(groups) != 1 {
		t.Fatalf("want 1 media group, got %d", len(groups))
	}
	media := groups[0].form.Get("media")
	if strings.Count(media, `"type":"photo"`) != 10 || strings.Count(media, "标题") != 1 {
		t.Fatalf("media = %s", media)
	}
	// 落单的第 11 张按普通图片发送，不带说明文字和引用
	photos := r.find("sendPhoto")
	if len(photos) != 1 || photos[0].form.Get("photo") != "f10" || photos[0].form.Get("caption") != "" {
		t.Fatalf("photos = %+v", photos)
	}
	if photos[0].form.Get("reply_parameters") != "" || photos[0].form.Get("reply_to_message_id") != "" {
		t.Fatal("only the first album should reply")
	}
	if _, err := b.SendAlbumTo(1, nil); err == nil {
		t.Fatal("empty album must fail")
	}
}

func TestEditUsesCaptionForMediaMessage(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	photo := Update{CallbackQuery: &CallbackQuery{ID: "q", From: &User{ID: 5}, Message: &Message{
		MessageID: 3, Chat: &Chat{ID: -1, Type: "group"}, Photo: []PhotoSize{{FileID: "x"}}, Caption: "old",
	}}}
	if err := b.newContext(photo).Edit("new"); err != nil {
		t.Fatal(err)
	}
	if got := r.find("editMessageCaption"); len(got) != 1 || got[0].form.Get("caption") != "new" {
		t.Fatalf("editMessageCaption = %+v", got)
	}
	text := Update{CallbackQuery: &CallbackQuery{ID: "q", From: &User{ID: 5}, Message: &Message{
		MessageID: 3, Chat: &Chat{ID: -1, Type: "group"}, Text: "old",
	}}}
	if err := b.newContext(text).Edit("new"); err != nil {
		t.Fatal(err)
	}
	if got := r.find("editMessageText"); len(got) != 1 {
		t.Fatalf("editMessageText = %+v", got)
	}
}

// flakyServer 前 fail 次请求返回 fail 指定的错误，之后成功。
func flakyServer(t *testing.T, fails int32, body string) (*BotAPI, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if strings.HasSuffix(req.URL.Path, "/getMe") {
			fmt.Fprint(w, `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"T","username":"test_bot"}}`)
			return
		}
		if hits.Add(1) <= fails {
			fmt.Fprint(w, body)
			return
		}
		fmt.Fprint(w, `{"ok":true,"result":true}`)
	}))
	t.Cleanup(srv.Close)
	api, err := NewBotAPIWithAPIEndpoint("token", srv.URL+"/bot%s/%s")
	if err != nil {
		t.Fatal(err)
	}
	return api, &hits
}

const rateLimited = `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 1","parameters":{"retry_after":1}}`

func TestRequestRetriesWhenRateLimited(t *testing.T) {
	api, hits := flakyServer(t, 1, rateLimited)
	start := time.Now()
	if _, err := api.Request(NewDeleteMessage(1, 2)); err != nil {
		t.Fatalf("want success after retry, got %v", err)
	}
	if hits.Load() != 2 || time.Since(start) < time.Second {
		t.Fatalf("hits = %d, elapsed = %s", hits.Load(), time.Since(start))
	}
}

func TestRequestRetryLimits(t *testing.T) {
	// 关闭重试
	api, hits := flakyServer(t, 1, rateLimited)
	api.MaxRetries = 0
	_, err := api.Request(NewDeleteMessage(1, 2))
	if RetryAfter(err) != time.Second || hits.Load() != 1 {
		t.Fatalf("err = %v, hits = %d", err, hits.Load())
	}

	// 要求等待的时间超过上限时直接返回错误
	api, hits = flakyServer(t, 1, rateLimited)
	api.MaxRetryWait = 100 * time.Millisecond
	if _, err := api.Request(NewDeleteMessage(1, 2)); err == nil || hits.Load() != 1 {
		t.Fatalf("err = %v, hits = %d", err, hits.Load())
	}

	// 其他错误不重试
	api, hits = flakyServer(t, 1, `{"ok":false,"error_code":400,"description":"Bad Request: message to delete not found"}`)
	_, err = api.Request(NewDeleteMessage(1, 2))
	if !IsMessageNotFound(err) || !IsMessageCantBeDeleted(err) || IsForbidden(err) || hits.Load() != 1 {
		t.Fatalf("err = %v, hits = %d", err, hits.Load())
	}
}

func TestEditIgnoresNotModified(t *testing.T) {
	api, _ := flakyServer(t, 1, `{"ok":false,"error_code":400,"description":"Bad Request: message is not modified: specified new message content and reply markup are exactly the same"}`)
	b := api.AddHandle()
	u := Update{CallbackQuery: &CallbackQuery{ID: "q", From: &User{ID: 5}, Message: &Message{
		MessageID: 3, Chat: &Chat{ID: -1, Type: "group"}, Text: "same",
	}}}
	if err := b.newContext(u).Edit("same"); err != nil {
		t.Fatalf("not modified should be ignored, got %v", err)
	}
}

func TestKeepChatAction(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	stop := b.KeepChatAction(1, ChatTyping)
	deadline := time.Now().Add(2 * time.Second)
	for len(r.find("sendChatAction")) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	stop()
	stop() // 重复调用不应 panic
	if got := r.find("sendChatAction"); len(got) != 1 || got[0].form.Get("action") != ChatTyping {
		t.Fatalf("sendChatAction = %+v", got)
	}
}

func TestInlineAnswerAlwaysSendsCacheTime(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	c := b.newContext(Update{InlineQuery: &InlineQuery{ID: "iq", From: &User{ID: 5}}})
	if err := c.AnswerInline(NewInlineQueryResultArticle("1", "t", "m")); err != nil {
		t.Fatal(err)
	}
	got := r.find("answerInlineQuery")
	if len(got) != 1 || got[0].form.Get("cache_time") != "0" {
		t.Fatalf("answerInlineQuery = %+v", got)
	}
}

func TestWaitStateExpires(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	var got []string
	b.Wait("token", func(c *Context) error { got = append(got, "wait:"+c.Text()); return nil })
	b.Handle(func(c *Context) bool { return false }, func(*Context) error { return nil })

	// 过期后用户的消息不再进入等待处理器
	b.SetWaitMessageFor(7, "token", 30*time.Millisecond)
	if !b.HasWaitMessage(7) {
		t.Fatal("wait state should exist before it expires")
	}
	time.Sleep(60 * time.Millisecond)
	if b.HasWaitMessage(7) {
		t.Fatal("wait state should be gone after it expires")
	}
	b.SetWaitMessageFor(7, "token", 30*time.Millisecond)
	time.Sleep(60 * time.Millisecond)
	b.handleUpdate(textUpdate(7, "private", "late", 7))
	if len(got) != 0 {
		t.Fatalf("expired wait was handled: %v", got)
	}

	// 默认有效期内正常进入；负数表示永不过期
	b.SetWaitMessage(7, "token")
	if state, ok, _ := b.WaitStore.Get(7); !ok || time.Until(state.ExpiresAt) < DefaultWaitTTL-time.Minute {
		t.Fatalf("default ttl not applied: %+v", state)
	}
	b.handleUpdate(textUpdate(7, "private", "in time", 7))
	b.SetWaitMessageFor(7, "token", -1)
	if state, _, _ := b.WaitStore.Get(7); !state.ExpiresAt.IsZero() {
		t.Fatalf("negative ttl must never expire: %+v", state)
	}
	b.handleUpdate(textUpdate(7, "private", "forever", 7))
	if strings.Join(got, ",") != "wait:in time,wait:forever" {
		t.Fatalf("got %v", got)
	}

	// Bot.WaitTTL 作为默认值，内存存储在写入时清掉过期状态
	b.WaitTTL = 20 * time.Millisecond
	b.SetWaitMessage(8, "token")
	time.Sleep(40 * time.Millisecond)
	b.SetWaitMessage(9, "token")
	if _, ok, _ := b.WaitStore.Get(8); ok {
		t.Fatal("expired state should be swept on Set")
	}
}

// connectServer 前 fails 次 getMe 返回 body（为空时直接断开连接），之后成功。
func connectServer(t *testing.T, fails int32, status int, body string) (string, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if hits.Add(1) <= fails {
			if body == "" {
				conn, _, _ := w.(http.Hijacker).Hijack()
				conn.Close()
				return
			}
			w.WriteHeader(status)
			fmt.Fprint(w, body)
			return
		}
		fmt.Fprint(w, `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"T","username":"test_bot"}}`)
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/bot%s/%s", &hits
}

func TestConnectRetries(t *testing.T) {
	fast := func(endpoint string) ConnectOptions {
		return ConnectOptions{APIEndpoint: endpoint, Interval: 10 * time.Millisecond}
	}

	// 网络错误和网关返回的非 JSON 响应会重试
	endpoint, hits := connectServer(t, 2, 0, "")
	api, err := Connect("token", fast(endpoint))
	if err != nil || api.Self.UserName != "test_bot" || hits.Load() != 3 {
		t.Fatalf("network error: api = %v, err = %v, hits = %d", api, err, hits.Load())
	}
	endpoint, hits = connectServer(t, 1, 502, "<html>Bad Gateway</html>")
	if _, err := Connect("token", fast(endpoint)); err != nil || hits.Load() != 2 {
		t.Fatalf("bad gateway: err = %v, hits = %d", err, hits.Load())
	}

	// token 无效立即返回，不重试
	endpoint, hits = connectServer(t, 99, 401, `{"ok":false,"error_code":401,"description":"Unauthorized"}`)
	if _, err := Connect("token", fast(endpoint)); err == nil || hits.Load() != 1 {
		t.Fatalf("unauthorized: err = %v, hits = %d", err, hits.Load())
	}

	// 次数用尽后返回最后一次的错误
	endpoint, hits = connectServer(t, 99, 0, "")
	o := fast(endpoint)
	o.Attempts = 3
	if _, err := Connect("token", o); err == nil || hits.Load() != 3 {
		t.Fatalf("exhausted: err = %v, hits = %d", err, hits.Load())
	}
}

func TestUnrestrictMemberLiftsAllRestrictions(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	if _, err := b.UnrestrictMember(-1, 5); err != nil {
		t.Fatal(err)
	}
	if len(r.find("getChat")) != 0 {
		t.Fatal("unrestrict should not need getChat")
	}
	got := r.find("restrictChatMember")
	if len(got) != 1 {
		t.Fatalf("restrictChatMember = %+v", got)
	}
	permissions := got[0].form.Get("permissions")
	if strings.Contains(permissions, "false") || strings.Count(permissions, "true") != 16 {
		t.Fatalf("permissions = %s", permissions)
	}
}

func TestScheduledDeleteRetries(t *testing.T) {
	// 临时失败：放回存储稍后重试，并记下失败次数
	api, hits := flakyServer(t, 99, `{"ok":false,"error_code":500,"description":"Internal Server Error"}`)
	b := api.AddHandle()
	b.deleteScheduled(ScheduledDelete{ChatID: 1, MessageID: 2})
	due, _ := b.DeleteStore.PopDue(time.Now().Add(time.Hour))
	if hits.Load() != 1 || len(due) != 1 || due[0].Attempts != 1 || time.Until(due[0].At) < deleteRetryDelay-time.Second {
		t.Fatalf("hits = %d, rescheduled = %+v", hits.Load(), due)
	}
	// 试够次数后放弃
	b.deleteScheduled(ScheduledDelete{ChatID: 1, MessageID: 2, Attempts: maxDeleteAttempts - 1})
	if due, _ := b.DeleteStore.PopDue(time.Now().Add(time.Hour)); len(due) != 0 {
		t.Fatalf("should give up, got %+v", due)
	}

	// 消息已经不在：不再重试
	api, _ = flakyServer(t, 99, `{"ok":false,"error_code":400,"description":"Bad Request: message to delete not found"}`)
	b = api.AddHandle()
	b.deleteScheduled(ScheduledDelete{ChatID: 1, MessageID: 2})
	if due, _ := b.DeleteStore.PopDue(time.Now().Add(time.Hour)); len(due) != 0 {
		t.Fatalf("gone message should not be retried, got %+v", due)
	}
}
