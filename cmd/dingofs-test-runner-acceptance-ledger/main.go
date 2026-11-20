// dingofs-test-runner-acceptance-ledger creates an offline cluster-40 evidence ledger.
package main

import (
	"dingofs-test/internal/acceptance"
	"flag"
	"fmt"
	"os"
)

func main() {
	root := flag.String("root", ".", "repository root")
	output := flag.String("output", "docs/40-acceptance-ledger-20261112", "artifact directory")
	groups := flag.Int("groups", 15, "first batch group count (10-20)")
	program := flag.String("program", "", "optional built dingofs-test-runner binary to hash")
	flag.Parse()
	if flag.NArg() != 0 || *groups < 10 || *groups > 20 {
		fmt.Fprintln(os.Stderr, "groups must be between 10 and 20 and no positional arguments are accepted")
		os.Exit(2)
	}
	ledger, err := acceptance.Build(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err = acceptance.WriteArtifactsWithProgram(*root, *output, ledger, *groups, *program); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %d-case ledger and first validation batch to %s\n", ledger.Summary.Total, *output)
}
