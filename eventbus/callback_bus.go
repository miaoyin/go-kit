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
    hooks       hookList
}

type callbackSubscriber struct {
    pattern string
    fn      func(topic string, evt any)
}

var (
    _ EventBus = (*CallbackBus)(nil)
    _ Hookable = (*CallbackBus)(nil)
)

func NewCallbackBus() *CallbackBus {
    return &CallbackBus{
        subscribers: make(map[uint64]*callbackSubscriber),
    }
}

// AddHooks 挂载订阅生命周期事件函数
func (b *CallbackBus) AddHooks(hooks EventHooks) {
    b.hooks.add(hooks)
}

// Subscribe 订阅 topic 或通配 pattern(如 order.*), 返回订阅ID
// CallbackBus 无缓冲语义, 忽略 WithBufferSize, 仅使用 WithName
func (b *CallbackBus) Subscribe(pattern string, fn func(topic string, evt any), opts ...SubscribeOption) uint64 {
    if fn == nil {
        return 0
    }
    cfg := resolveSubConfig(opts...)
    id := atomic.AddUint64(&b.nextID, 1)
    b.mu.Lock()
    b.subscribers[id] = &callbackSubscriber{
        pattern: pattern,
        fn:      fn,
    }
    b.mu.Unlock()
    info := newSubscriberInfo(id, cfg, fn, pattern)
    info.BufferSize = 0
    b.hooks.emitSubscribe(info)
    return id
}

// Unsubscribe 取消订阅
func (b *CallbackBus) Unsubscribe(id uint64) {
    if id == 0 {
        return
    }
    b.mu.Lock()
    delete(b.subscribers, id)
    b.mu.Unlock()
    b.hooks.emitUnsubscribe(id)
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
