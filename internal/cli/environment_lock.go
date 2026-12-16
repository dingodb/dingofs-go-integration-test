package cli

import (
	"context"
	"dingofs-test/internal/envlock"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func environmentMain(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == "init" || args[0] == "inspect" || args[0] == "diff") {
		return inventoryMain(ctx, args[0], args[1:], stdout, stderr)
	}
	if len(args) == 0 || (args[0] != "status" && args[0] != "recover") {
		fmt.Fprintln(stderr, "expected environment init|inspect|diff|status|recover")
		return 2
	}
	action := args[0]
	f := flag.NewFlagSet("environment "+action, flag.ContinueOnError)
	f.SetOutput(stderr)
	id := f.String("id", os.Getenv("DINGOFS_ENVIRONMENT_ID"), "stable environment ID")
	directory := f.String("lock-dir", os.Getenv("DINGOFS_ENV_LOCK_DIR"), "shared environment lock directory")
	previous := f.String("expected-run", "", "previous owner RunID to recover")
	reason := f.String("reason", "", "resources checked and recovery justification")
	if err := f.Parse(args[1:]); err != nil {
		return 2
	}
	if f.NArg() != 0 {
		fmt.Fprintln(stderr, "unexpected environment command arguments")
		return 2
	}
	s := envlock.Spec{ID: *id, Directory: *directory}
	if action == "recover" {
		if err := envlock.Recover(s, *previous, *reason); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	state, err := envlock.Status(s)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if err = json.NewEncoder(stdout).Encode(state); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}
