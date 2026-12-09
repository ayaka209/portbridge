package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"tailscale.com/tsnet"
)

func startTailnet(ctx context.Context, stateDir string, hostname string, specs []forwardSpec) error {
	srv := &tsnet.Server{
		Hostname: hostname,
		Dir:      filepath.Join(stateDir, "tailnet"),
		AuthKey:  os.Getenv("TS_AUTHKEY"),
	}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()

	upCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if _, err := srv.Up(upCtx); err != nil {
		return fmt.Errorf("join tailnet: %w", err)
	}

	ip4, _ := srv.TailscaleIPs()
	fmt.Printf("tailnet: joined as %s, %s\n", hostname, ip4)

	for _, spec := range specs {
		listener, err := srv.Listen("tcp", ":"+spec.port)
		if err != nil {
			return fmt.Errorf("listen on tailnet port %s: %w", spec.port, err)
		}
		fmt.Printf("tailnet: %s:%s -> %s\n", ip4, spec.port, spec.target)
		go serve(listener, spec.target)
	}
	log.Print("tailnet: ready")
	return nil
}
