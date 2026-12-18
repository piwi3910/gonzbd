package membudget

import (
	"context"
	"time"
)

func contextWithCancel() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func after(seconds int) <-chan time.Time { return time.After(time.Duration(seconds) * time.Second) }
