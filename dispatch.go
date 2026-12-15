package tgbotapi

import (
	"sync"
)

// DefaultMaxConcurrency 是 Bot.MaxConcurrency 未设置时同时执行的处理器上限。
const DefaultMaxConcurrency = 64

// dispatcher 按聊天把更新分到不同队列：同一聊天内的更新按到达顺序逐个处理，
// 不同聊天之间并发处理，总并发数受信号量限制。
type dispatcher struct {
	mu     sync.Mutex
	queues map[int64]*updateQueue
	sem    chan struct{}
	wg     sync.WaitGroup
}

type updateQueue struct {
	pending []Update
}

func newDispatcher(maxConcurrency int) *dispatcher {
	if maxConcurrency <= 0 {
		maxConcurrency = DefaultMaxConcurrency
	}
	return &dispatcher{
		queues: make(map[int64]*updateQueue),
		sem:    make(chan struct{}, maxConcurrency),
	}
}

// updateKey 返回更新所属的串行队列：优先按聊天，其次按用户，都没有时归入 0 号队列。
// 私聊的聊天 ID 等于用户 ID，所以同一用户的私聊消息、内联查询和等待消息状态共用一个队列。
func updateKey(u *Update) int64 {
	if chat := u.FromChat(); chat != nil {
		return chat.ID
	}
	if user := u.SentFrom(); user != nil {
		return user.ID
	}
	return 0
}

// dispatch 把更新放进它所属聊天的队列；队列空闲时启动一个 goroutine 处理它。
func (d *dispatcher) dispatch(u Update, handle func(Update)) {
	key := updateKey(&u)

	d.mu.Lock()
	if q, ok := d.queues[key]; ok {
		q.pending = append(q.pending, u)
		d.mu.Unlock()
		return
	}
	q := &updateQueue{}
	d.queues[key] = q
	d.wg.Add(1)
	d.mu.Unlock()

	go d.drain(key, q, u, handle)
}

func (d *dispatcher) drain(key int64, q *updateQueue, u Update, handle func(Update)) {
	defer d.wg.Done()
	for {
		d.sem <- struct{}{}
		handle(u)
		<-d.sem

		d.mu.Lock()
		if len(q.pending) == 0 {
			delete(d.queues, key)
			d.mu.Unlock()
			return
		}
		u = q.pending[0]
		q.pending[0] = Update{}
		q.pending = q.pending[1:]
		d.mu.Unlock()
	}
}

// wait 等待所有已分发的更新处理完毕。
func (d *dispatcher) wait() {
	d.wg.Wait()
}
