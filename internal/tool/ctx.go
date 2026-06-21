package tool

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

type cwdContextKey struct{}

func WithCwd(ctx context.Context, dir string) context.Context {
	if strings.TrimSpace(dir) == "" {
		return ctx
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	return context.WithValue(ctx, cwdContextKey{}, abs)
}

func CwdFromCtx(ctx context.Context) (string, bool) {
	dir, ok := ctx.Value(cwdContextKey{}).(string)
	if !ok || strings.TrimSpace(dir) == "" {
		return "", false
	}
	return dir, true
}

func ResolvePath(ctx context.Context, p string) string {
	if filepath.IsAbs(p) {
		abs, err := filepath.Abs(p)
		if err != nil {
			return p
		}
		return abs
	}
	base, ok := CwdFromCtx(ctx)
	if !ok {
		base, _ = os.Getwd()
	}
	abs, err := filepath.Abs(filepath.Join(base, p))
	if err != nil {
		return filepath.Join(base, p)
	}
	return abs
}
