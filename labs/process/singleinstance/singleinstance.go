package singleinstance

import (
    "context"
    "errors"
)

var ErrAlreadyRunning = errors.New("single instance: another process is already running")

//InstanceLock 进程锁
// 防止重复启动
type InstanceLock interface {
    // TryLock 非阻塞抢占锁，成功nil；被占用返回 ErrAlreadyRunning
    TryLock() error
    // Lock 带上下文重试抢占
    Lock(ctx context.Context) error
    // Unlock 主动释放锁
    Unlock() error
    // Close 清理资源，defer必调用，等价Unlock
    Close() error
}

// Config 构造参数，上层统一传，不用关心平台差异
type Config struct {
    // Linux 锁文件路径，如 /var/run/app.lock
    LockFile string
    MutexName string // windows: "Local\\MyApp-xxxx-GUID"
}
