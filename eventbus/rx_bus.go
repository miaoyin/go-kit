package eventbus

import (
    "context"
    "sync"
    "sync/atomic"

    "github.com/reactivex/rxgo/v2"
)

// rxEvent 内部事件信封, 携带 topic 与载荷
type rxEvent struct {
    topic string
    data  any
}

type rxSubscriber struct {
    pattern string
    fn      func(topic string, evt any)
    ch      chan rxgo.Item
    cancel  context.CancelFunc
}

// RxBus 基于 rxgo 的事件总线实现
// 每个订阅独立 channel + rx 消费管道 + 消费 goroutine
type RxBus struct {
    ctx    context.Context
    cancel context.CancelFunc

    mu          sync.RWMutex
    nextID      uint64
    closed      bool
    subscribers map[uint64]*rxSubscriber
    hooks       hookList
}

var (
    _ EventBus = (*RxBus)(nil)
    _ Hookable = (*RxBus)(nil)
)

func NewRxBus() *RxBus {
    ctx, cancel := context.WithCancel(context.Background())
    return &RxBus{
        ctx:         ctx,
        cancel:      cancel,
        subscribers: make(map[uint64]*rxSubscriber),
    }
}

// AddHooks 挂载订阅生命周期事件函数
func (b *RxBus) AddHooks(hooks EventHooks) {
    b.hooks.add(hooks)
}

// Subscribe 订阅 topic 或通配 pattern(如 order.*), 返回订阅ID
// 每个订阅启动独立的消费 goroutine, 回调串行执行, 保证事件顺序
// 可通过 WithBufferSize 指定该订阅的缓冲大小, 默认 defaultBufSize
func (b *RxBus) Subscribe(pattern string, fn func(topic string, evt any), opts ...SubscribeOption) uint64 {
    if fn == nil {
        return 0
    }
    cfg := resolveSubConfig(opts...)
    id := atomic.AddUint64(&b.nextID, 1)
    ctx, cancel := context.WithCancel(b.ctx)
    ch := make(chan rxgo.Item, cfg.bufSize)

    b.mu.Lock()
    if b.closed {
        b.mu.Unlock()
        cancel()
        return 0
    }
    b.subscribers[id] = &rxSubscriber{
        pattern: pattern,
        fn:      fn,
        ch:      ch,
        cancel:  cancel,
    }
    b.mu.Unlock()

    b.hooks.emitSubscribe(newSubscriberInfo(id, cfg, fn, pattern))

    // FromEventSource 直接消费 ch, 缓冲由 ch 的容量决定, rxgo 不会再套一层缓冲
    obs := rxgo.FromEventSource(ch,
        rxgo.WithContext(ctx),
        rxgo.WithBackPressureStrategy(rxgo.Block),
    )
    obs.DoOnNext(func(v any) {
        msg, ok := v.(*rxEvent)
        if !ok {
            return
        }
        fn(msg.topic, msg.data)
    }, rxgo.WithContext(ctx))

    return id
}

// Unsubscribe 取消订阅
func (b *RxBus) Unsubscribe(id uint64) {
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

    sub.cancel()
    b.hooks.emitUnsubscribe(id)
}

// Publish 向指定 topic 发布事件, 仅投递不创建 goroutine
func (b *RxBus) Publish(topic string, evt any) {
    b.mu.RLock()
    defer b.mu.RUnlock()
    if b.closed {
        return
    }
    msg := &rxEvent{topic: topic, data: evt}
    for _, sub := range b.subscribers {
        if !matchTopic(sub.pattern, topic) {
            continue
        }
        select {
        case sub.ch <- rxgo.Of(msg):
        default:
            // 订阅队列已满, 丢弃
        }
    }
}

// Close 关闭总线, 停止所有订阅的消费 goroutine, 之后 Publish 不再生效
func (b *RxBus) Close() {
    b.mu.Lock()
    if b.closed {
        b.mu.Unlock()
        return
    }
    b.closed = true
    b.mu.Unlock()

    b.hooks.emitClear()
    b.cancel()
}
