package internal

import (
	"context"
)

type CtxMutex chan struct{}

func NewCtxMutex() CtxMutex { _ = "STUB: not implemented"; return *new(CtxMutex) }

func (m CtxMutex) Lock(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (m CtxMutex) Unlock() { _ = "STUB: not implemented"; return }
