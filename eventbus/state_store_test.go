package eventbus

import (
    "sync/atomic"
    "testing"
)

type testSubscriberState struct {
    Name          string
    PingLatencyMs atomic.Int64
}

func TestStateStore(t *testing.T) {
    buses := []struct {
        name string
        new  func() EventBus
    }{
        {"CallbackBus", func() EventBus { return NewCallbackBus() }},
        {"ChanBus", func() EventBus { return NewChanBus(nil) }},
        {"RxBus", func() EventBus {
            b := NewRxBus()
            t.Cleanup(b.Close)
            return b
        }},
    }

    for _, tc := range buses {
        t.Run(tc.name, func(t *testing.T) {
            bus := tc.new()
            store := NewStateStore(bus, func(info SubscriberInfo) *testSubscriberState {
                return &testSubscriberState{Name: info.Name}
            })

            id := bus.Subscribe("order.*", func(string, any) {}, WithName("order-sub"))
            state, ok := store.Get(id)
            if !ok {
                t.Fatal("state not created on subscribe")
            }
            if state.Name != "order-sub" {
                t.Fatalf("factory info not passed: %+v", state)
            }

            if _, ok := store.Update(id, func(st *testSubscriberState) *testSubscriberState {
                st.PingLatencyMs.Store(12)
                return st
            }); !ok {
                t.Fatal("Update returned false")
            }
            state, _ = store.Get(id)
            if state.PingLatencyMs.Load() != 12 {
                t.Fatalf("PingLatencyMs = %d, want 12", state.PingLatencyMs.Load())
            }

            if n := store.Count(); n != 1 {
                t.Fatalf("Count = %d, want 1", n)
            }
            snap := store.Snapshot()
            if len(snap) != 1 || snap[id].PingLatencyMs.Load() != 12 {
                t.Fatalf("Snapshot = %+v", snap)
            }

            bus.Unsubscribe(id)
            if _, ok := store.Get(id); ok {
                t.Fatal("state still exists after unsubscribe")
            }
            if n := store.Count(); n != 0 {
                t.Fatalf("Count after unsubscribe = %d, want 0", n)
            }
        })
    }
}

func TestStateStoreClearOnClose(t *testing.T) {
    bus := NewRxBus()
    store := NewStateStore(bus, func(SubscriberInfo) int { return 1 })

    bus.Subscribe("order.*", func(string, any) {})
    if store.Count() != 1 {
        t.Fatalf("Count = %d, want 1", store.Count())
    }

    bus.Close()
    if store.Count() != 0 {
        t.Fatalf("Count after Close = %d, want 0", store.Count())
    }
}
