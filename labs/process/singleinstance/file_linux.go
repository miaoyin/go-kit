//go:build !windows

package singleinstance

import (
    "context"
    "errors"
    "fmt"
    "os"
    "syscall"
    "time"
)

//fileLock 文件锁
// 仅仅linux上有效
type fileLock struct {
    path string
    f    *os.File
}

func newFileLock(path string) *fileLock {
    return &fileLock{path: path}
}

//New 创建锁
func New(cfg Config) InstanceLock {
    return newFileLock(cfg.LockFile)
}

func (f *fileLock) TryLock() error {
    fd, err := os.OpenFile(f.path, os.O_CREATE|os.O_RDWR, 0644)
    if err != nil {
        return fmt.Errorf("open lock file: %w", err)
    }
    err = syscall.Flock(int(fd.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
    if err != nil {
        _ = fd.Close()
        if errors.Is(err, syscall.EWOULDBLOCK) {
            return ErrAlreadyRunning
        }
        return fmt.Errorf("flock lock: %w", err)
    }
    f.f = fd
    return nil
}

func (f *fileLock) Lock(ctx context.Context) error {
    tk := time.NewTicker(200 * time.Millisecond)
    defer tk.Stop()
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-tk.C:
            err := f.TryLock()
            if err == nil {
                return nil
            }
            if !errors.Is(err, ErrAlreadyRunning) {
                return err
            }
        }
    }
}

func (f *fileLock) Unlock() error {
    if f.f == nil {
        return nil
    }
    defer func() {
        f.f = nil
    }()
    err := syscall.Flock(int(f.f.Fd()), syscall.LOCK_UN)
    _ = f.f.Close()
    return err
}

func (f *fileLock) Close() error {
    return f.Unlock()
}
