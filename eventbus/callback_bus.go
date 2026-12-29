package eventbus

import (
    "sync"
    "sync/atomic"
)

// CallbackBus 基于回调的事件总线实现
// 每个订阅直接注册回调, 发布时异步并发调用
type CallbackBus struct {
    mu          sync.RWMutex
    nextID      uint64
    subscribers map[uint64]*callbackSubscriber
}

type callbackSubscriber struct {
    pattern string
    fn      func(topic string, evt any)
}

var _ EventBus = (*CallbackBus)(nil)

func NewCallbackBus() *CallbackBus {
    return &CallbackBus{
        subscribers: make(map[uint64]*callbackSubscriber),
    }
}

// Subscribe 订阅 topic 或通配 pattern(如 order.*), 返回订阅ID
// CallbackBus 无缓冲语义, 忽略 opts
func (b *CallbackBus) Subscribe(pattern string, fn func(topic string, evt any), _ ...SubscribeOption) uint64 {
    if fn == nil {
        return 0
    }
    id := atomic.AddUint64(&b.nextID, 1)
    b.mu.Lock()
    defer b.mu.Unlock()
    b.subscribers[id] = &callbackSubscriber{
        pattern: pattern,
        fn:      fn,
    }
    return id
}

// Unsubscribe 取消订阅
func (b *CallbackBus) Unsubscribe(id uint64) {
    if id == 0 {
        return
    }
    b.mu.Lock()
    defer b.mu.Unlock()
    delete(b.subscribers, id)
}

// Publish 向指定 topic 发布事件, 异步回调所有匹配的订阅
func (b *CallbackBus) Publish(topic string, evt any) {
    b.mu.RLock()
    defer b.mu.RUnlock()
    for _, sub := range b.subscribers {
        if !matchTopic(sub.pattern, topic) {
            continue
        }
        go sub.fn(topic, evt)
    }
}
