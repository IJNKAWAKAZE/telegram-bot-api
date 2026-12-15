package tgbotapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func chatUpdate(id int, chatID int64, text string) Update {
	return Update{
		UpdateID: int64(id),
		Message: &Message{
			MessageID: int64(id),
			Date:      time.Now().Add(time.Minute).Unix(),
			Chat:      &Chat{ID: chatID, Type: "group"},
			From:      &User{ID: chatID},
			Text:      text,
		},
	}
}

func TestDispatchKeepsOrderWithinChat(t *testing.T) {
	d := newDispatcher(8)
	var mu sync.Mutex
	got := map[int64][]int{}

	handle := func(u Update) {
		time.Sleep(time.Millisecond)
		mu.Lock()
		got[u.Message.Chat.ID] = append(got[u.Message.Chat.ID], int(u.UpdateID))
		mu.Unlock()
	}
	for i := 0; i < 50; i++ {
		for chat := int64(1); chat <= 4; chat++ {
			d.dispatch(chatUpdate(i, chat, ""), handle)
		}
	}
	d.wait()

	for chat := int64(1); chat <= 4; chat++ {
		if len(got[chat]) != 50 {
			t.Fatalf("chat %d: handled %d updates, want 50", chat, len(got[chat]))
		}
		for i, id := range got[chat] {
			if id != i {
				t.Fatalf("chat %d: out of order: %v", chat, got[chat])
			}
		}
	}
	if len(d.queues) != 0 {
		t.Fatalf("queues not cleaned up: %d left", len(d.queues))
	}
}

func TestDispatchRunsChatsConcurrentlyWithinLimit(t *testing.T) {
	const limit = 3
	d := newDispatcher(limit)
	var running, peak int32

	handle := func(Update) {
		n := atomic.AddInt32(&running, 1)
		for {
			p := atomic.LoadInt32(&peak)
			if n <= p || atomic.CompareAndSwapInt32(&peak, p, n) {
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
		atomic.AddInt32(&running, -1)
	}

	start := time.Now()
	for chat := int64(1); chat <= 6; chat++ {
		d.dispatch(chatUpdate(int(chat), chat, ""), handle)
	}
	d.wait()

	if peak != limit {
		t.Fatalf("peak concurrency = %d, want %d", peak, limit)
	}
	// 6 个各 50ms 的任务，并发 3：约 100ms；串行需要 300ms。
	if elapsed := time.Since(start); elapsed > 250*time.Millisecond {
		t.Fatalf("took %v, handlers do not seem to run concurrently", elapsed)
	}
}

func TestFromChatInlineCallbackWithoutMessage(t *testing.T) {
	u := Update{CallbackQuery: &CallbackQuery{ID: "1", From: &User{ID: 42}, InlineMessageID: "x"}}
	if chat := u.FromChat(); chat != nil {
		t.Fatalf("FromChat = %v, want nil", chat)
	}
	if key := updateKey(&u); key != 42 {
		t.Fatalf("updateKey = %d, want user id 42", key)
	}
}

// fakeTelegram 返回一次预设的更新，之后的 getUpdates 都返回空列表。
func fakeTelegram(t *testing.T, updates []Update) *httptest.Server {
	var served int32
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var result any = true
		switch {
		case strings.HasSuffix(r.URL.Path, "/getMe"):
			result = User{ID: 1, IsBot: true, UserName: "test_bot"}
		case strings.HasSuffix(r.URL.Path, "/getUpdates"):
			if atomic.CompareAndSwapInt32(&served, 0, 1) {
				result = updates
			} else {
				time.Sleep(20 * time.Millisecond)
				result = []Update{}
			}
		}
		raw, _ := json.Marshal(result)
		fmt.Fprintf(w, `{"ok":true,"result":%s}`, raw)
	}))
}

func TestRunContextWaitsForHandlersOnShutdown(t *testing.T) {
	srv := fakeTelegram(t, []Update{chatUpdate(1, -100, "slow")})
	defer srv.Close()

	api, err := NewBotAPIWithAPIEndpoint("token", srv.URL+"/bot%s/%s")
	if err != nil {
		t.Fatal(err)
	}
	bot := api.AddHandle()

	started := make(chan struct{})
	var finished atomic.Bool
	bot.NewProcessor(func(u Update) bool { return u.Message != nil && u.Message.Text == "slow" }, func(Update) error {
		close(started)
		time.Sleep(200 * time.Millisecond)
		finished.Store(true)
		return nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- bot.RunContext(ctx) }()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("handler never started")
	}
	cancel()

	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("RunContext returned %v, want context.Canceled", err)
		}
		if !finished.Load() {
			t.Fatal("RunContext returned before the running handler finished")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("RunContext did not return after cancel")
	}

	// 再次停止不应 panic。
	bot.StopReceivingUpdates()
}

func TestWaitMessageSeenByNextMessageInSameChat(t *testing.T) {
	// 第一条私聊消息设置等待状态，紧随其后的第二条必须进入等待处理器，
	// 即使两条更新在同一批里到达。
	private := func(id int, text string) Update {
		u := chatUpdate(id, 7, text)
		u.Message.Chat.Type = "private"
		return u
	}
	srv := fakeTelegram(t, []Update{private(1, "start"), private(2, "answer")})
	defer srv.Close()

	api, err := NewBotAPIWithAPIEndpoint("token", srv.URL+"/bot%s/%s")
	if err != nil {
		t.Fatal(err)
	}
	bot := api.AddHandle()

	bot.NewProcessor(func(u Update) bool { return u.Message != nil && u.Message.Text == "start" }, func(u Update) error {
		time.Sleep(50 * time.Millisecond) // 模拟慢处理器
		bot.SetWaitMessage(u.Message.From.ID, "ask")
		return nil
	})
	got := make(chan string, 1)
	bot.NewWaitMessageProcessor("ask", func(u Update) error {
		got <- u.Message.Text
		return nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go bot.RunContext(ctx)

	select {
	case text := <-got:
		if text != "answer" {
			t.Fatalf("wait processor got %q", text)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("wait processor never ran")
	}
}

func TestNetworkErrorsDoNotLeakToken(t *testing.T) {
	srv := fakeTelegram(t, nil)
	api, err := NewBotAPIWithAPIEndpoint("123456:SECRET", srv.URL+"/bot%s/%s")
	if err != nil {
		t.Fatal(err)
	}
	srv.Close() // 之后的请求都会遇到连接错误

	_, err = api.GetMe()
	if err == nil {
		t.Fatal("expected a network error")
	}
	if strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("token leaked in error: %v", err)
	}
	if !strings.Contains(err.Error(), "<token>") {
		t.Fatalf("expected redacted URL in error, got: %v", err)
	}
}

func TestServeHandlesExternalChannel(t *testing.T) {
	srv := fakeTelegram(t, nil)
	defer srv.Close()
	api, err := NewBotAPIWithAPIEndpoint("token", srv.URL+"/bot%s/%s")
	if err != nil {
		t.Fatal(err)
	}
	bot := api.AddHandle()

	var handled atomic.Int32
	bot.NewProcessor(func(u Update) bool { return u.Message != nil }, func(Update) error {
		handled.Add(1)
		return nil
	})

	updates := make(chan Update, 3)
	updates <- chatUpdate(1, 1, "a")
	updates <- chatUpdate(2, 2, "b")
	// 与启动处于同一秒的消息不应被当作积压消息丢弃。
	sameSecond := chatUpdate(3, 3, "c")
	sameSecond.Message.Date = time.Now().Unix()
	updates <- sameSecond
	close(updates)

	if err := bot.Serve(context.Background(), updates); err != nil {
		t.Fatalf("Serve returned %v", err)
	}
	if n := handled.Load(); n != 3 {
		t.Fatalf("handled %d updates, want 3", n)
	}
}
