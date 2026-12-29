package main

import (
	"context"
	"log/slog"
	"net"
	"sync/atomic"
	"time"
)

type backend struct {
	addr    string
	healthy atomic.Bool // starts false
}

func (b *backend) check(ctx context.Context, timeout time.Duration) {
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "tcp", b.addr)
	if err == nil {
		defer conn.Close()
	}
	if ctx.Err() != nil {
		return // shutting down, so this result says nothing
	}
	up := err == nil
	if b.healthy.Swap(up) != up {
		slog.Info("health changed", "backend", b.addr, "healthy", up, "err", err)
	}
}
