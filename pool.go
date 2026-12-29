package main

import "sync/atomic"

type Pool struct {
	backends []*backend // fixed after startup
	next     atomic.Uint64
}
