package main

import "net"

type session struct { // one per client
	client   *net.TCPConn
	upstream *net.TCPConn // nil until connected
	target   *backend
}
