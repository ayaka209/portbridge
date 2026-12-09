package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"
)

type forwardSpec struct {
	port   string
	target string
}

func parseForwards(values []string) ([]forwardSpec, error) {
	specs := make([]forwardSpec, 0, len(values))
	for _, value := range values {
		port, target, ok := strings.Cut(value, "=")
		if !ok || target == "" {
			return nil, fmt.Errorf("invalid forward %q, want PORT=HOST:PORT", value)
		}
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return nil, fmt.Errorf("invalid port in forward %q", value)
		}
		specs = append(specs, forwardSpec{port: port, target: target})
	}
	return specs, nil
}

func serve(listener net.Listener, target string) {
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("accept on %s: %v", listener.Addr(), err)
			return
		}
		go handle(conn, target)
	}
}

func handle(conn net.Conn, target string) {
	defer conn.Close()
	upstream, err := net.Dial("tcp", target)
	if err != nil {
		log.Printf("dial %s: %v", target, err)
		return
	}
	defer upstream.Close()

	done := make(chan struct{}, 2)
	go func() {
		io.Copy(upstream, conn)
		done <- struct{}{}
	}()
	go func() {
		io.Copy(conn, upstream)
		done <- struct{}{}
	}()
	<-done
}
