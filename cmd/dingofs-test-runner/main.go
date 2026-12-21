package main

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cli"
	"dingofs-test/internal/drivers/dingofs"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/portlease"
	"dingofs-test/internal/regression"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if len(os.Args) == 2 && os.Args[1] == envlock.CoordinatorFlag {
		if err := envlock.ServeCoordinator(ctx, os.Stdin, os.Stdout); err != nil {
			os.Exit(2)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == regression.WorkerFlag {
		if err := regression.Serve(ctx, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) == 5 && os.Args[1] == "cache" && os.Args[2] == "recover" && os.Args[3] == "--journal" {
		if err := cachegroup.RecoverSession(ctx, os.Args[4]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Fprintln(os.Stdout, "cache session recovery completed")
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--internal-cache-node" {
		if err := cachegroup.ServeCacheNode(ctx, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == executor.RetentionFlag {
		if err := executor.ServeRetention(ctx, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--internal-config-file" {
		if err := executor.ServeConfigFile(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--internal-port-lease" {
		if err := portlease.Serve(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--internal-managed" {
		if err := dingofs.ServeManaged(ctx, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--internal-check-local" {
		if err := executor.ServeCheckLocal(os.Stdin); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--internal-prepare-local" {
		if err := executor.ServePrepareLocal(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--internal-helper" {
		if err := executor.Serve(ctx, os.Stdin, os.Stdout, os.Stderr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	os.Exit(cli.Main(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
