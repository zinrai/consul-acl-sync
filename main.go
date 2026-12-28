// consul-acl-sync writes the ACL policies and tokens given as JSON on standard
// input to Consul, where they differ.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

const (
	exitDifferences = 1
	exitError       = 2
)

func main() {
	apply := flag.Bool("apply", false, "make the changes instead of only printing them")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Usage = usage
	flag.Parse()

	if *showVersion {
		printVersion()
		return
	}
	if flag.NArg() > 0 {
		flag.Usage()
		os.Exit(exitError)
	}

	differs, err := run(*apply)
	if err != nil {
		fmt.Fprintf(os.Stderr, "consul-acl-sync: %v\n", err)
		os.Exit(exitError)
	}
	if differs {
		os.Exit(exitDifferences)
	}
}

func usage() {
	out := flag.CommandLine.Output()
	fmt.Fprintln(out, "Usage: consul-acl-sync [-apply] < acl.json")
	fmt.Fprintln(out, "\nCONSUL_HTTP_ADDR must be set. CONSUL_HTTP_TOKEN is optional.")
	fmt.Fprintln(out)
	flag.PrintDefaults()
}

func run(apply bool) (differs bool, err error) {
	addr := os.Getenv("CONSUL_HTTP_ADDR")
	if addr == "" {
		return false, errors.New("CONSUL_HTTP_ADDR must be set")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return sync(ctx, newConsul(addr, os.Getenv("CONSUL_HTTP_TOKEN")), os.Stdin, os.Stdout, apply)
}
