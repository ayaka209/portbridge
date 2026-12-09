package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"tailscale.com/tsnet"
)

type forwards []string

func (f *forwards) String() string {
	return strings.Join(*f, ",")
}

func (f *forwards) Set(value string) error {
	*f = append(*f, value)
	return nil
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	defaultState := filepath.Join(filepath.Dir(exe), "tsnet-state")

	hostname := flag.String("hostname", "tsnet-portable", "machine name shown in the tailnet")
	stateDir := flag.String("state", defaultState, "state directory, kept next to the binary by default")
	var fwds forwards
	flag.Var(&fwds, "forward", "tailnet port to local target, e.g. 80=127.0.0.1:3000 (repeatable)")
	flag.Parse()

	if len(fwds) == 0 {
		log.Fatal("at least one -forward is required, e.g. -forward 80=127.0.0.1:3000")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	srv := &tsnet.Server{
		Hostname: *hostname,
		Dir:      *stateDir,
		AuthKey:  os.Getenv("TS_AUTHKEY"),
	}
	defer srv.Close()

	upCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if _, err := srv.Up(upCtx); err != nil {
		log.Fatalf("join tailnet: %v", err)
	}

	ip4, ip6 := srv.TailscaleIPs()
	fmt.Printf("joined tailnet as %s: %s %s\n", *hostname, ip4, ip6)

	for _, spec := range fwds {
		port, target, ok := strings.Cut(spec, "=")
		if !ok || port == "" || target == "" {
			log.Fatalf("invalid -forward %q, want PORT=HOST:PORT", spec)
		}
		ln, err := srv.Listen("tcp", ":"+port)
		if err != nil {
			log.Fatalf("listen on tailnet port %s: %v", port, err)
		}
		fmt.Printf("forwarding tailnet %s:%s -> %s\n", ip4, port, target)
		go serve(ln, target)
	}

	<-ctx.Done()
	fmt.Println("shutting down")
}

func serve(ln net.Listener, target string) {
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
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
