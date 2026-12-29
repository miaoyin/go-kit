package eventbus

import "path"

// matchTopic 匹配 topic 与 pattern, 精确相等或 path.Match 通配
func matchTopic(pattern, topic string) bool {
    if pattern == topic {
        return true
    }
    ok, err := path.Match(pattern, topic)
    return err == nil && ok
}


// defaultBufSize 订阅 channel 默认缓冲大小
const defaultBufSize = 0

// SubscribeOption 订阅可选项
type SubscribeOption func(*subscribeConfig)

type subscribeConfig struct {
    bufSize int
}

// WithBufferSize 指定该订阅的 channel 缓冲大小
func WithBufferSize(size int) SubscribeOption {
    return func(c *subscribeConfig) {
        if size < 0 {
            size = 0
        }
        c.bufSize = size
    }
}

func resolveSubBufSize(opts ...SubscribeOption) int {
    c := subscribeConfig{bufSize: defaultBufSize}
    for _, opt := range opts {
        if opt != nil {
            opt(&c)
        }
    }
    return c.bufSize
}

// EventBus 支持 topic 的事件总线接口
// 一个总线实例可承载多个 topic, pattern 支持通配/模糊匹配
// 载荷以 any 传递, 由订阅方按实际类型自行判断
type EventBus interface {
    // Subscribe 订阅 topic 或通配 pattern, 返回订阅ID, 用于取消订阅
    // fn 的第一个参数为实际发布时命中的 topic, 便于通配订阅区分来源
    Subscribe(pattern string, fn func(topic string, evt any), opts ...SubscribeOption) uint64
    // Unsubscribe 取消订阅
    Unsubscribe(id uint64)
    // Publish 向指定 topic 发布事件
    Publish(topic string, evt any)
}

// SubscribeAs 订阅并按类型 T 过滤载荷, 忽略 topic
func SubscribeAs[T any](bus EventBus, pattern string, fn func(T), opts ...SubscribeOption) uint64 {
    if fn == nil {
        return 0
    }
    return bus.Subscribe(pattern, func(_ string, evt any) {
        if v, ok := evt.(T); ok {
            fn(v)
        }
    }, opts...)
}

// SubscribeTopicAs 订阅并按类型 T 过滤载荷, 同时把命中的 topic 传给回调
func SubscribeTopicAs[T any](bus EventBus, pattern string, fn func(topic string, evt T), opts ...SubscribeOption) uint64 {
    if fn == nil {
        return 0
    }
    return bus.Subscribe(pattern, func(topic string, evt any) {
        if v, ok := evt.(T); ok {
            fn(topic, v)
        }
    }, opts...)
}