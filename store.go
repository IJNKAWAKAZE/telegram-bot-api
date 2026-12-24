package tgbotapi

import (
	"context"
	"sort"
	"sync"
	"time"
)

// WaitState 是"等待用户下一条消息"的状态。
type WaitState struct {
	Key  string // 等待处理器的注册名称。
	Data any    // 可选。传给处理器的附带数据；持久化存储需要自行决定如何序列化。
	// ExpiresAt 是过期时间，零值表示不过期。过期与否由 Bot 判断，存储只需原样保存；
	// Redis 等实现可以用它设置键的 TTL，让过期状态自动清除。
	ExpiresAt time.Time
}

// Expired 返回等待状态在 now 时是否已经过期。
func (s WaitState) Expired(now time.Time) bool {
	return !s.ExpiresAt.IsZero() && !now.Before(s.ExpiresAt)
}

// WaitStore 保存每个用户的等待状态。默认使用内存实现；
// 需要在重启后保留时，可以基于 Redis 或数据库实现此接口并赋给 Bot.WaitStore。
type WaitStore interface {
	Set(userID int64, state WaitState) error
	Get(userID int64) (WaitState, bool, error)
	// Take 原子地取出并删除等待状态。
	Take(userID int64) (WaitState, bool, error)
	Delete(userID int64) error
}

// MemoryWaitStore 是 WaitStore 的内存实现。
type MemoryWaitStore struct {
	mu     sync.Mutex
	states map[int64]WaitState
}

// NewMemoryWaitStore 创建内存等待状态存储。
func NewMemoryWaitStore() *MemoryWaitStore {
	return &MemoryWaitStore{states: make(map[int64]WaitState)}
}

func (s *MemoryWaitStore) Set(userID int64, state WaitState) error {
	s.mu.Lock()
	// 顺便清掉已过期的状态，避免用户一直不回复时越积越多。
	now := time.Now()
	for id, old := range s.states {
		if old.Expired(now) {
			delete(s.states, id)
		}
	}
	s.states[userID] = state
	s.mu.Unlock()
	return nil
}

func (s *MemoryWaitStore) Get(userID int64) (WaitState, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.states[userID]
	return state, ok, nil
}

func (s *MemoryWaitStore) Take(userID int64) (WaitState, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.states[userID]
	if ok {
		delete(s.states, userID)
	}
	return state, ok, nil
}

func (s *MemoryWaitStore) Delete(userID int64) error {
	s.mu.Lock()
	delete(s.states, userID)
	s.mu.Unlock()
	return nil
}

// ScheduledDelete 是一条待删除的消息。
type ScheduledDelete struct {
	ChatID    int64
	MessageID int64
	At        time.Time
	Attempts  int // 已经失败的次数，由 Bot 在重试时填写
}

// DeleteStore 保存延迟删除任务。默认使用内存实现；
// 需要在重启后继续删除时，可以基于 Redis 有序集合或数据库实现此接口并赋给 Bot.DeleteStore。
type DeleteStore interface {
	Add(task ScheduledDelete) error
	// PopDue 取出并删除所有 At 不晚于 now 的任务。
	PopDue(now time.Time) ([]ScheduledDelete, error)
}

// MemoryDeleteStore 是 DeleteStore 的内存实现。
type MemoryDeleteStore struct {
	mu    sync.Mutex
	tasks []ScheduledDelete // 按 At 升序
}

// NewMemoryDeleteStore 创建内存延迟删除存储。
func NewMemoryDeleteStore() *MemoryDeleteStore {
	return &MemoryDeleteStore{}
}

func (s *MemoryDeleteStore) Add(task ScheduledDelete) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := sort.Search(len(s.tasks), func(i int) bool { return s.tasks[i].At.After(task.At) })
	s.tasks = append(s.tasks, ScheduledDelete{})
	copy(s.tasks[i+1:], s.tasks[i:])
	s.tasks[i] = task
	return nil
}

func (s *MemoryDeleteStore) PopDue(now time.Time) ([]ScheduledDelete, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := sort.Search(len(s.tasks), func(i int) bool { return s.tasks[i].At.After(now) })
	if n == 0 {
		return nil, nil
	}
	due := append([]ScheduledDelete(nil), s.tasks[:n]...)
	s.tasks = append(s.tasks[:0], s.tasks[n:]...)
	return due, nil
}

const (
	// deleteTick 是检查到期删除任务的间隔。
	deleteTick = time.Second
	// 删除因为网络等临时原因失败时，隔 deleteRetryDelay 再试，一共试 maxDeleteAttempts 次。
	deleteRetryDelay  = 30 * time.Second
	maxDeleteAttempts = 5
)

// DeleteLater 安排在 d 之后删除消息。任务保存在 Bot.DeleteStore 中，
// 由 Run/Serve 在后台执行；使用持久化存储时，重启后未完成的任务会继续执行。
func (b *Bot) DeleteLater(chatID, messageID int64, d time.Duration) {
	b.InitMap()
	if d < 0 {
		d = 0
	}
	task := ScheduledDelete{ChatID: chatID, MessageID: messageID, At: time.Now().Add(d)}
	if err := b.DeleteStore.Add(task); err != nil {
		log.Printf("tgbotapi: schedule delete failed: %v\n", err)
	}
}

func (b *Bot) runDeleter(ctx context.Context) {
	ticker := time.NewTicker(deleteTick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			due, err := b.DeleteStore.PopDue(now)
			if err != nil {
				log.Printf("tgbotapi: load scheduled deletes failed: %v\n", err)
				continue
			}
			for _, task := range due {
				b.deleteScheduled(task)
			}
		}
	}
}

// deleteScheduled 执行一条延迟删除。消息已经不在或不能再删时直接结束；其他失败放回存储稍后重试。
func (b *Bot) deleteScheduled(task ScheduledDelete) {
	_, err := b.Request(NewDeleteMessage(task.ChatID, task.MessageID))
	if err == nil || IsMessageCantBeDeleted(err) {
		return
	}
	task.Attempts++
	if task.Attempts >= maxDeleteAttempts {
		log.Printf("tgbotapi: give up deleting message %d/%d: %v\n", task.ChatID, task.MessageID, err)
		return
	}
	task.At = time.Now().Add(deleteRetryDelay)
	if err := b.DeleteStore.Add(task); err != nil {
		log.Printf("tgbotapi: reschedule delete failed: %v\n", err)
	}
}
