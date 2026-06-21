package filelock

import (
	"crypto/rand"
	"math/big"
	"os"
	"time"
)

const (
	maxRetries  = 10
	staleAfter  = 10 * time.Second
	backoffMin  = 5 * time.Millisecond
	backoffSpan = 95 * time.Millisecond
)

func Acquire(lockPath string) (func(), error) {
	for i := 0; i < maxRetries; i++ {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(lockPath) }, nil
		}
		if info, statErr := os.Stat(lockPath); statErr == nil && time.Since(info.ModTime()) > staleAfter {
			_ = os.Remove(lockPath)
			continue
		}
		time.Sleep(backoffMin + randomDuration(backoffSpan))
	}
	return nil, os.ErrDeadlineExceeded
}

func randomDuration(max time.Duration) time.Duration {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0
	}
	return time.Duration(n.Int64())
}
