package eventbus

import (
    "sync"
    "sync/atomic"
)

// ChanBus 基于带缓冲 channel 的事件总线实现
// 每个订阅独立 channel + 消费 goroutine, 消费慢时按丢弃策略处理
type ChanBus struct {
    mu          sync.RWMutex
    nextID      uint64
    subscribers map[uint64]*chanSubscriber
    // 统计丢失数
    dropCounter uint64
    // onDrop 队列满了回调, 可打印日志
    onDrop func(topic string, evt any)
    hooks  hookList
}

type chanEvent struct {
    topic string
    evt   any
}

type chanSubscriber struct {
    pattern string
    ch      chan chanEvent
}

var (
    _ EventBus = (*ChanBus)(nil)
    _ Hookable = (*ChanBus)(nil)
)

// NewChanBus 创建 ChanBus; onDrop 可空
func NewChanBus(onDrop func(topic string, evt any)) *ChanBus {
    return &ChanBus{
        subscribers: make(map[uint64]*chanSubscriber),
        onDrop:      onDrop,
    }
}

// AddHooks 挂载订阅生命周期事件函数
func (b *ChanBus) AddHooks(hooks EventHooks) {
    b.hooks.add(hooks)
}

// Subscribe 订阅 topic 或通配 pattern(如 order.*), 返回订阅ID
// 可通过 WithBufferSize 指定该订阅的缓冲大小, 默认 defaultBufSize
func (b *ChanBus) Subscribe(pattern string, fn func(topic string, evt any), opts ...SubscribeOption) uint64 {
    if fn == nil {
        return 0
    }
    cfg := resolveSubConfig(opts...)
    id := atomic.AddUint64(&b.nextID, 1)
    sub := &chanSubscriber{
        pattern: pattern,
        ch:      make(chan chanEvent, cfg.bufSize),
    }

    b.mu.Lock()
    b.subscribers[id] = sub
    b.mu.Unlock()

    b.hooks.emitSubscribe(newSubscriberInfo(id, cfg, fn, pattern))

    go func() {
        for e := range sub.ch {
            fn(e.topic, e.evt)
        }
    }()
    return id
}

// Unsubscribe 取消订阅
func (b *ChanBus) Unsubscribe(id uint64) {
    if id == 0 {
        return
    }
    b.mu.Lock()
    sub, ok := b.subscribers[id]
    if !ok {
        b.mu.Unlock()
        return
    }
    delete(b.subscribers, id)
    b.mu.Unlock()
    close(sub.ch)
    b.hooks.emitUnsubscribe(id)
}

// DropCount 返回因 channel 满而丢弃的事件数
func (b *ChanBus) DropCount() uint64 {
    return atomic.LoadUint64(&b.dropCounter)
}

// Publish 向指定 topic 发布事件
func (b *ChanBus) Publish(topic string, evt any) {
    b.mu.RLock()
    defer b.mu.RUnlock()
    for _, sub := range b.subscribers {
        if !matchTopic(sub.pattern, topic) {
            continue
        }
        select {
        case sub.ch <- chanEvent{topic: topic, evt: evt}:
        default:
            // 消息丢弃
            atomic.AddUint64(&b.dropCounter, 1)
            if b.onDrop != nil {
                go b.onDrop(topic, evt)
            }
        }
    }
}
