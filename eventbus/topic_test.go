package eventbus

import (
    "sync"
    "testing"
    "time"
)

type batchEvent struct {
    topic string
    seq   int
}

type eventCollector struct {
    mu     sync.Mutex
    events []batchEvent
    want   int
    done   chan struct{}
}

func newEventCollector(want int) *eventCollector {
    return &eventCollector{
        want: want,
        done: make(chan struct{}),
    }
}

func (c *eventCollector) handle(_ string, evt any) {
    e, ok := evt.(batchEvent)
    if !ok {
        return
    }
    c.mu.Lock()
    c.events = append(c.events, e)
    if len(c.events) == c.want {
        close(c.done)
    }
    c.mu.Unlock()
}

func (c *eventCollector) wait(t *testing.T, name string) []batchEvent {
    t.Helper()
    select {
    case <-c.done:
    case <-time.After(3 * time.Second):
        c.mu.Lock()
        got := len(c.events)
        c.mu.Unlock()
        t.Fatalf("%s: timeout waiting for %d events, got %d", name, c.want, got)
    }

    // 稍等片刻，确认没有多余事件
    time.Sleep(20 * time.Millisecond)

    c.mu.Lock()
    defer c.mu.Unlock()
    if len(c.events) != c.want {
        t.Fatalf("%s: want %d events, got %d", name, c.want, len(c.events))
    }
    return append([]batchEvent(nil), c.events...)
}

func TestSubscribeTopicAware(t *testing.T) {
    bus := NewChanBus(nil)

    // 通配订阅能拿到实际命中的 topic
    gotTopic := make(chan string, 1)
    bus.Subscribe("order.*", func(topic string, evt any) {
        gotTopic <- topic
    }, WithBufferSize(4))
    bus.Publish("order.created", batchEvent{topic: "order.created"})
    select {
    case topic := <-gotTopic:
        if topic != "order.created" {
            t.Fatalf("got topic %q, want order.created", topic)
        }
    case <-time.After(time.Second):
        t.Fatal("timeout waiting for topic")
    }

    // SubscribeTopicAs: 类型过滤 + topic
    typedTopic := make(chan string, 1)
    SubscribeTopicAs(bus, "payment.*", func(topic string, evt batchEvent) {
        typedTopic <- topic
    }, WithBufferSize(4))
    bus.Publish("payment.succeeded", "wrong-type") // 类型不符, 忽略
    bus.Publish("payment.succeeded", batchEvent{})
    select {
    case topic := <-typedTopic:
        if topic != "payment.succeeded" {
            t.Fatalf("got topic %q, want payment.succeeded", topic)
        }
    case <-time.After(time.Second):
        t.Fatal("timeout waiting for typed topic")
    }

    // SubscribeAs: 类型过滤, 忽略 topic
    typedEvt := make(chan batchEvent, 1)
    SubscribeAs(bus, "*", func(evt batchEvent) {
        typedEvt <- evt
    }, WithBufferSize(4))
    bus.Publish("user.login", batchEvent{topic: "user.login", seq: 7})
    select {
    case evt := <-typedEvt:
        if evt.topic != "user.login" || evt.seq != 7 {
            t.Fatalf("got event %+v", evt)
        }
    case <-time.After(time.Second):
        t.Fatal("timeout waiting for typed event")
    }
}

func TestMatchTopicBatch(t *testing.T) {
    cases := []struct {
        pattern string
        topic   string
        want    bool
    }{
        {"order.created", "order.created", true},
        {"order.created", "order.updated", false},
        {"order.*", "order.created", true},
        {"order.*", "order.updated", true},
        {"order.*", "payment.created", false},
        {"order.*", "order", false},
        {"*.created", "order.created", true},
        {"*.created", "user.created", true},
        {"*.created", "order.updated", false},
        {"payment.*", "payment.succeeded", true},
        {"payment.*", "payment.failed", true},
        {"payment.*", "order.created", false},
        {"*", "order.created", true},
        {"*", "user.login", true},
        {"order.?", "order.a", true},
        {"order.?", "order.ab", false},
        {"[ou]ser.login", "user.login", true},
        {"[ou]ser.login", "oser.login", true},
        {"[ou]ser.login", "pay.login", false},
        // path.Match 以 '/' 为分隔符，'.' 不截断 '*'
        {"order.*", "order.created.v2", true},
    }

    for _, tc := range cases {
        if got := matchTopic(tc.pattern, tc.topic); got != tc.want {
            t.Errorf("matchTopic(%q, %q) = %v, want %v", tc.pattern, tc.topic, got, tc.want)
        }
    }
}

func TestEventBusTopicBatch(t *testing.T) {
    topics := []string{
        "order.created",
        "order.updated",
        "user.login",
        "payment.succeeded",
        "payment.failed",
    }
    const perTopic = 50
    total := len(topics) * perTopic

    busTests := []struct {
        name     string
        newBus   func() (EventBus, func())
        ordered  bool
    }{
        {
            name: "ChanBus",
            newBus: func() (EventBus, func()) {
                return NewChanBus(nil), func() {}
            },
            ordered: true,
        },
        {
            name: "CallbackBus",
            newBus: func() (EventBus, func()) {
                return NewCallbackBus(), func() {}
            },
            ordered: false,
        },
        {
            name: "RxBus",
            newBus: func() (EventBus, func()) {
                b := NewRxBus()
                return b, func() { b.Close() }
            },
            ordered: true,
        },
    }

    for _, bt := range busTests {
        t.Run(bt.name, func(t *testing.T) {
            bus, cleanup := bt.newBus()
            defer cleanup()

            subs := []struct {
                name    string
                pattern string
                expected func(topic string) bool
            }{
                {
                    name:    "exact_order_created",
                    pattern: "order.created",
                    expected: func(topic string) bool {
                        return topic == "order.created"
                    },
                },
                {
                    name:    "order_prefix",
                    pattern: "order.*",
                    expected: func(topic string) bool {
                        return topic == "order.created" || topic == "order.updated"
                    },
                },
                {
                    name:    "payment_prefix",
                    pattern: "payment.*",
                    expected: func(topic string) bool {
                        return topic == "payment.succeeded" || topic == "payment.failed"
                    },
                },
                {
                    name:    "exact_user_login",
                    pattern: "user.login",
                    expected: func(topic string) bool {
                        return topic == "user.login"
                    },
                },
                {
                    name:    "all",
                    pattern: "*",
                    expected: func(topic string) bool {
                        return true
                    },
                },
            }

            collectors := make([]*eventCollector, len(subs))
            ids := make([]uint64, len(subs))
            for i, sub := range subs {
                want := 0
                for _, topic := range topics {
                    if sub.expected(topic) {
                        want += perTopic
                    }
                }
                collectors[i] = newEventCollector(want)
                fn := collectors[i].handle
                ids[i] = bus.Subscribe(sub.pattern, fn, WithBufferSize(total*2))
                if ids[i] == 0 {
                    t.Fatalf("%s: Subscribe(%q) returned 0", sub.name, sub.pattern)
                }
            }

            // 混合 topic 批量发布
            for seq := 0; seq < perTopic; seq++ {
                for _, topic := range topics {
                    bus.Publish(topic, batchEvent{topic: topic, seq: seq})
                }
            }

            for i, sub := range subs {
                got := collectors[i].wait(t, sub.name)

                counts := make(map[string]int)
                lastSeq := make(map[string]int)
                for _, e := range got {
                    if !sub.expected(e.topic) {
                        t.Errorf("%s: matched unexpected topic %q", sub.name, e.topic)
                    }
                    counts[e.topic]++
                    if bt.ordered {
                        if prev, ok := lastSeq[e.topic]; ok && e.seq < prev {
                            t.Errorf("%s: topic %q out of order: %d after %d", sub.name, e.topic, e.seq, prev)
                        }
                        lastSeq[e.topic] = e.seq
                    }
                }

                for _, topic := range topics {
                    wantCount := 0
                    if sub.expected(topic) {
                        wantCount = perTopic
                    }
                    if counts[topic] != wantCount {
                        t.Errorf("%s: topic %q got %d events, want %d", sub.name, topic, counts[topic], wantCount)
                    }
                }
            }

            // 取消订阅后不再收到事件
            collectors[0].mu.Lock()
            countBefore := len(collectors[0].events)
            collectors[0].mu.Unlock()

            bus.Unsubscribe(ids[0])

            orderAfter := newEventCollector(1)
            id := bus.Subscribe("order.created", orderAfter.handle, WithBufferSize(8))
            if id == 0 {
                t.Fatal("Subscribe after Unsubscribe returned 0")
            }
            defer bus.Unsubscribe(id)

            bus.Publish("order.created", batchEvent{topic: "order.created", seq: 999})
            select {
            case <-orderAfter.done:
            case <-time.After(time.Second):
                t.Fatal("new subscription did not receive event")
            }

            time.Sleep(20 * time.Millisecond)
            collectors[0].mu.Lock()
            countAfter := len(collectors[0].events)
            collectors[0].mu.Unlock()
            if countAfter != countBefore {
                t.Errorf("unsubscribed subscription received new event: before=%d after=%d", countBefore, countAfter)
            }
        })
    }
}
