package tgbotapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type recordedCall struct {
	method string
	form   url.Values
}

// recorder 是一个记录所有请求的假 Telegram 服务器。
type recorder struct {
	t      *testing.T
	mu     sync.Mutex
	calls  []recordedCall
	status string // getChatMember 返回的身份；为 "error" 时返回 API 错误
	srv    *httptest.Server
}

func newRecorder(t *testing.T) *recorder {
	r := &recorder{t: t, status: "member"}
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_ = req.ParseForm()
		method := req.URL.Path[strings.LastIndex(req.URL.Path, "/")+1:]
		r.mu.Lock()
		r.calls = append(r.calls, recordedCall{method: method, form: req.PostForm})
		status := r.status
		r.mu.Unlock()

		var result any = true
		switch method {
		case "getMe":
			result = map[string]any{"id": 1, "is_bot": true, "first_name": "Test", "username": "test_bot"}
		case "sendMessage", "sendPhoto", "sendDocument":
			chatID := req.PostForm.Get("chat_id")
			result = json.RawMessage(fmt.Sprintf(`{"message_id":99,"date":0,"chat":{"id":%s,"type":"group"}}`, chatID))
		case "sendMediaGroup":
			result = json.RawMessage(`[{"message_id":100,"date":0},{"message_id":101,"date":0}]`)
		case "getChatMember":
			if status == "error" {
				fmt.Fprint(w, `{"ok":false,"error_code":400,"description":"Bad Request: network-ish"}`)
				return
			}
			result = map[string]any{"status": status, "user": map[string]any{"id": 5}}
		case "getUpdates":
			time.Sleep(20 * time.Millisecond)
			result = []Update{}
		}
		raw, _ := json.Marshal(result)
		fmt.Fprintf(w, `{"ok":true,"result":%s}`, raw)
	}))
	t.Cleanup(r.srv.Close)
	return r
}

func (r *recorder) bot() *Bot {
	api, err := NewBotAPIWithAPIEndpoint("token", r.srv.URL+"/bot%s/%s")
	if err != nil {
		r.t.Fatal(err)
	}
	return api.AddHandle()
}

func (r *recorder) find(method string) []recordedCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []recordedCall
	for _, c := range r.calls {
		if c.method == method {
			out = append(out, c)
		}
	}
	return out
}

func textUpdate(chatID int64, chatType, text string, fromID int64) Update {
	u := chatUpdate(1, chatID, text)
	u.Message.Chat.Type = chatType
	u.Message.From = &User{ID: fromID, FirstName: "U"}
	if strings.HasPrefix(text, "/") {
		first, _, _ := strings.Cut(text, " ")
		u.Message.Entities = []MessageEntity{{Type: "bot_command", Offset: 0, Length: len(first)}}
	}
	return u
}

func callbackUpdate(chatID, fromID int64, data string) Update {
	return Update{CallbackQuery: &CallbackQuery{
		ID:   "cq1",
		From: &User{ID: fromID},
		Data: data,
		Message: &Message{
			MessageID: 10,
			Chat:      &Chat{ID: chatID, Type: "group"},
		},
	}}
}

func TestContextCommandArgsAndReply(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()

	var args []string
	b.Command("/box", func(c *Context) error {
		args = c.Args()
		_, err := c.Reply("ok", WithMarkdownV2())
		return err
	})
	b.handleUpdate(textUpdate(-100, "supergroup", "/box@test_bot 6 star", 5))

	if strings.Join(args, "|") != "6|star" {
		t.Fatalf("args = %v", args)
	}
	sent := r.find("sendMessage")
	if len(sent) != 1 {
		t.Fatalf("sendMessage calls = %d", len(sent))
	}
	f := sent[0].form
	if f.Get("chat_id") != "-100" || f.Get("reply_parameters") != `{"message_id":1}` || f.Get("parse_mode") != ModeMarkdownV2 || f.Get("text") != "ok" {
		t.Fatalf("unexpected sendMessage params: %v", f)
	}
}

func TestCommandForOtherBotIsIgnored(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	called := 0
	b.Command("help", func(c *Context) error { called++; return nil })

	b.handleUpdate(textUpdate(-100, "group", "/help@other_bot", 5))
	if called != 0 {
		t.Fatal("command addressed to another bot was handled")
	}
	b.handleUpdate(textUpdate(-100, "group", "/help@Test_Bot", 5))
	if called != 1 {
		t.Fatal("command addressed to this bot was not handled")
	}
}

func TestCommandsTakePriorityOverWaitState(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	var got []string
	b.Command("help", func(c *Context) error { got = append(got, "help"); return nil })
	b.Wait("token", func(c *Context) error {
		got = append(got, "wait:"+c.Text()+":"+fmt.Sprint(c.WaitData()))
		return nil
	})

	b.SetWaitMessage(7, "token", 42)
	b.handleUpdate(textUpdate(7, "private", "/help", 7))
	b.handleUpdate(textUpdate(7, "private", "abc", 7))

	if strings.Join(got, ",") != "help,wait:abc:42" {
		t.Fatalf("got %v", got)
	}
}

func TestPhotoCommandAcceptsSlashOrNot(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	called := 0
	b.PhotoCommand("/recruit", func(*Context) error { called++; return nil })

	u := textUpdate(-100, "group", "", 5)
	u.Message.Photo = []PhotoSize{{FileID: "x"}}
	u.Message.Caption = "/recruit@test_bot please"
	b.handleUpdate(u)
	if called != 1 {
		t.Fatal("photo command with @bot suffix and args was not handled")
	}
}

func TestOwnedButtons(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()

	kb := NewKeyboard().Row(Btn("签到", "sign", "uid1").For(5))
	markup, err := kb.Build()
	if err != nil {
		t.Fatal(err)
	}
	data := *markup.InlineKeyboard[0][0].CallbackData

	var args []string
	b.Callback("sign", func(c *Context) error {
		args = c.Args()
		return nil // 不手动应答，交给自动应答
	})

	// 其他人点击：弹窗拒绝，不进入处理器。
	b.handleUpdate(callbackUpdate(-100, 6, data))
	if args != nil {
		t.Fatal("handler ran for a user who does not own the button")
	}
	answers := r.find("answerCallbackQuery")
	if len(answers) != 1 || answers[0].form.Get("show_alert") != "true" || answers[0].form.Get("text") != DefaultDeniedText(DeniedNotButtonOwner) {
		t.Fatalf("unexpected deny answer: %+v", answers)
	}

	// 按钮所有者点击：进入处理器，参数不含所属用户段，并自动应答。
	b.handleUpdate(callbackUpdate(-100, 5, data))
	if strings.Join(args, "|") != "uid1" {
		t.Fatalf("args = %v", args)
	}
	if n := len(r.find("answerCallbackQuery")); n != 2 {
		t.Fatalf("expected an automatic answer, answerCallbackQuery calls = %d", n)
	}
}

func TestKeyboardValidation(t *testing.T) {
	if _, err := NewKeyboard().Row(Btn("a", "x,y")).Build(); err == nil {
		t.Fatal("expected error for comma in callback data")
	}
	if _, err := NewKeyboard().Row(Btn("a", strings.Repeat("x", 65))).Build(); err == nil {
		t.Fatal("expected error for callback data over 64 bytes")
	}
	markup, err := NewKeyboard().Grid(2, Btn("1", "n", 1), Btn("2", "n", 2), Btn("3", "n", 3), URLBtn("site", "https://example.com")).Build()
	if err != nil {
		t.Fatal(err)
	}
	if len(markup.InlineKeyboard) != 2 || len(markup.InlineKeyboard[1]) != 2 || *markup.InlineKeyboard[1][1].URL != "https://example.com" {
		t.Fatalf("unexpected grid: %+v", markup.InlineKeyboard)
	}
}

func TestMiddlewareOrderAndGroups(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	var trace []string
	mark := func(name string) Middleware {
		return func(next HandlerFunc) HandlerFunc {
			return func(c *Context) error {
				trace = append(trace, name)
				return next(c)
			}
		}
	}
	b.Use(mark("global"))
	g := b.Group(mark("group"))
	g.Group(mark("sub")).Command("x", func(c *Context) error { trace = append(trace, "handler"); return nil })
	b.Command("plain", func(*Context) error { trace = append(trace, "plain"); return nil })

	b.handleUpdate(textUpdate(-1, "group", "/x", 5))
	b.handleUpdate(textUpdate(-1, "group", "/plain", 5))
	if got := strings.Join(trace, ","); got != "global,group,sub,handler,global,plain" {
		t.Fatalf("trace = %s", got)
	}
}

func TestAdminOnly(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	var errs []error
	b.OnError = func(c *Context, err error) { errs = append(errs, err) }
	ran := 0
	b.Group(AdminOnly(AdminCanRestrictMembers)).Command("ban", func(c *Context) error { ran++; return nil })

	r.status = "member"
	b.handleUpdate(textUpdate(-1, "group", "/ban", 5))
	if ran != 0 || len(r.find("sendMessage")) != 1 {
		t.Fatalf("member should be denied with a reply (ran=%d)", ran)
	}

	r.status = "creator"
	b.handleUpdate(textUpdate(-1, "group", "/ban", 5))
	if ran != 1 {
		t.Fatal("creator should be allowed")
	}

	r.status = "error"
	b.handleUpdate(textUpdate(-1, "group", "/ban", 5))
	if ran != 1 || len(errs) != 1 || len(r.find("sendMessage")) != 1 {
		t.Fatalf("lookup failure should go to OnError without a denial reply (errs=%v)", errs)
	}
}

func TestPanicsGoToOnError(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	var errs []error
	b.OnError = func(c *Context, err error) { errs = append(errs, err) }
	b.Command("boom", func(c *Context) error { panic("kaboom") })
	b.Command("fail", func(c *Context) error { return errors.New("failed") })

	b.handleUpdate(textUpdate(-1, "group", "/boom", 5))
	b.handleUpdate(textUpdate(-1, "group", "/fail", 5))
	if len(errs) != 2 || !strings.Contains(errs[0].Error(), "kaboom") || errs[1].Error() != "failed" {
		t.Fatalf("errs = %v", errs)
	}
}

func TestDeleteAfterRunsInServe(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()
	b.Command("tmp", func(c *Context) error {
		_, err := c.Reply("bye", DeleteAfter(10*time.Millisecond))
		return err
	})

	updates := make(chan Update, 1)
	updates <- textUpdate(-1, "group", "/tmp", 5)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = b.Serve(ctx, updates); close(done) }()

	deadline := time.Now().Add(5 * time.Second)
	for len(r.find("deleteMessage")) == 0 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	<-done

	del := r.find("deleteMessage")
	if len(del) != 1 || del[0].form.Get("message_id") != "99" || del[0].form.Get("chat_id") != "-1" {
		t.Fatalf("deleteMessage calls = %+v", del)
	}
}

func TestMemoryDeleteStoreOrdering(t *testing.T) {
	s := NewMemoryDeleteStore()
	base := time.Now()
	for _, offset := range []int{3, 1, 2} {
		_ = s.Add(ScheduledDelete{MessageID: int64(offset), At: base.Add(time.Duration(offset) * time.Second)})
	}
	due, _ := s.PopDue(base.Add(2 * time.Second))
	if len(due) != 2 || due[0].MessageID != 1 || due[1].MessageID != 2 {
		t.Fatalf("due = %+v", due)
	}
	due, _ = s.PopDue(base.Add(time.Hour))
	if len(due) != 1 || due[0].MessageID != 3 {
		t.Fatalf("due = %+v", due)
	}
}

func TestCallbackAutoAnswerWaitsForAsyncMiddleware(t *testing.T) {
	r := newRecorder(t)
	b := r.bot()

	var wg sync.WaitGroup
	async := func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = next(c)
			}()
			return nil
		}
	}
	b.Group(async).Callback("slow", func(c *Context) error {
		time.Sleep(20 * time.Millisecond)
		return c.Alert("done")
	})
	b.Group(async).Callback("quiet", func(c *Context) error { return nil })

	b.handleUpdate(callbackUpdate(-1, 5, "slow"))
	b.handleUpdate(callbackUpdate(-1, 5, "quiet"))
	wg.Wait()

	answers := r.find("answerCallbackQuery")
	if len(answers) != 2 {
		t.Fatalf("answerCallbackQuery calls = %d, want 2 (alert + auto answer)", len(answers))
	}
	var alerts int
	for _, a := range answers {
		if a.form.Get("text") == "done" && a.form.Get("show_alert") == "true" {
			alerts++
		}
	}
	if alerts != 1 {
		t.Fatalf("expected the handler's alert to be the only answer for the slow callback: %+v", answers)
	}
}
