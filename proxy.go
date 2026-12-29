package main

import (
	"sync"
	"time"
)

type proxy struct {
	pool        *Pool
	dialTimeout time.Duration
	sessions    sync.WaitGroup
}
