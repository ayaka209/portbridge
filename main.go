package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
)

type repeated []string

func (r *repeated) String() string {
	return strings.Join(*r, ",")
}

func (r *repeated) Set(value string) error {
	*r = append(*r, value)
	return nil
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	defaultState := filepath.Join(filepath.Dir(exe), "portbridge-state")

	hostname := flag.String("hostname", "portbridge", "machine name shown in the tailnet")
	stateDir := flag.String("state", defaultState, "state directory, kept next to the binary by default")
	var tsValues repeated
	flag.Var(&tsValues, "ts-forward", "tailnet port to local target, e.g. 80=127.0.0.1:3000 (repeatable)")
	ztNetwork := flag.String("zt-network", "", "ZeroTier network ID, 16 hex digits")
	var ztValues repeated
	flag.Var(&ztValues, "zt-forward", "ZeroTier port to local target, e.g. 80=127.0.0.1:3000 (repeatable)")
	flag.Parse()

	tsSpecs, err := parseForwards(tsValues)
	if err != nil {
		log.Fatal(err)
	}
	ztSpecs, err := parseForwards(ztValues)
	if err != nil {
		log.Fatal(err)
	}
	if len(tsSpecs) == 0 && len(ztSpecs) == 0 {
		log.Fatal(errors.New("nothing to do: give -ts-forward and/or -zt-network with -zt-forward"))
	}
	var ztID uint64
	if *ztNetwork != "" {
		ztID, err = parseZeroTierNetwork(*ztNetwork)
		if err != nil {
			log.Fatal(err)
		}
	}
	if len(ztSpecs) > 0 && *ztNetwork == "" {
		log.Fatal(errors.New("-zt-forward needs -zt-network"))
	}
	if *ztNetwork != "" && len(ztSpecs) == 0 {
		log.Fatal(errors.New("-zt-network needs at least one -zt-forward"))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if len(tsSpecs) > 0 {
		if err := startTailnet(ctx, *stateDir, *hostname, tsSpecs); err != nil {
			log.Fatal(err)
		}
	}
	if len(ztSpecs) > 0 {
		if err := startZeroTier(*stateDir, ztID, ztSpecs); err != nil {
			log.Fatal(err)
		}
	}

	<-ctx.Done()
	fmt.Println("shutting down")
}
