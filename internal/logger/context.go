package logger

import (
	"context"

	"github.com/sirupsen/logrus"
)

type contextKey struct{}

func WithContext(
	ctx context.Context,
	entry *logrus.Entry,
) context.Context {
	return context.WithValue(ctx, contextKey{}, entry)
}

func FromGoContext(
	ctx context.Context,
	fallback *logrus.Logger,
) *logrus.Entry {
	if entry, ok := ctx.Value(contextKey{}).(*logrus.Entry); ok {
		return entry
	}

	return logrus.NewEntry(fallback)
}
