package main

import (
	"context"
	"net"
	"time"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer listener.Close()
	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	for _, addr := range []string{"127.0.0.1:9001", "127.0.0.1:9002"} {
		b := &backend{addr: addr}
		b.check(context.Background(), time.Second)
	}
}

type config struct {
	listenAddr     string
	backendAddrs   []string
	healthInterval time.Duration
	healthTimeout  time.Duration
	dialTimeout    time.Duration
	drainTimeout   time.Duration
}
