//go:build windows

package singleinstance

import (
    "context"
    "errors"
    "fmt"
    "time"

    "golang.org/x/sys/windows"
)

//mutexLock 文件锁
type mutexLock struct {
    name string
    h    windows.Handle
}

func newMutexLock(name string) *mutexLock {
    return &mutexLock{name: name}
}

//New 创建锁
func New(cfg Config) InstanceLock {
    return newMutexLock(cfg.MutexName)
}

func (m *mutexLock) TryLock() error {
    // bInitialOwner=false，我们只判断是否已存在，不初始占有
    h, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(m.name))
    if err != nil {
        if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
            return ErrAlreadyRunning
        }
        return fmt.Errorf("create mutex failed: %w", err)
    }
    m.h = h
    return nil
}

func (m *mutexLock) Lock(ctx context.Context) error {
    tk := time.NewTicker(200 * time.Millisecond)
    defer tk.Stop()
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-tk.C:
            err := m.TryLock()
            if err == nil {
                return nil
            }
            if !errors.Is(err, ErrAlreadyRunning) {
                return err
            }
        }
    }
}

func (m *mutexLock) Unlock() error {
    if m.h == 0 {
        return nil
    }
    defer func() { m.h = 0 }()
    // Mutex 只有持有者线程才能 ReleaseMutex
    _ = windows.ReleaseMutex(m.h)
    return windows.CloseHandle(m.h)
}

func (m *mutexLock) Close() error {
    return m.Unlock()
}

