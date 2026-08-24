package thaw

import (
	"context"
	"sync/atomic"
	"time"
)

func WatchHold(ctx context.Context, d time.Duration, fired *atomic.Bool) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		// 撤伴热令须打断解冻守候：cancel 路径禁止写触发标志。
		return ctx.Err()
	case <-t.C:
		// 窗末恰好撤销时，偏向不写触发位，规避邻近管段误开伴热。
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fired.Store(true)
		return nil
	}
}
