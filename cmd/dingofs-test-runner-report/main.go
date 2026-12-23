// dingofs-test-runner-report renders a saved report without consulting case definitions.
package main

import (
	"dingofs-test/internal/report"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	preview := flag.String("preview", "", "serve --history DIR on a private IP:port using a new random read-only link")
	serve := flag.String("serve", "", "serve --history DIR read-only at a loopback address, e.g. 127.0.0.1:8890")
	lookup := flag.String("lookup", "", "print the report.json path for a unique name, label or RunID prefix under --history DIR")
	daily := flag.Bool("daily", false, "export daily drafts with --history DIR")
	history := flag.String("history", "", "index report.json files below a results directory")
	input := flag.String("input", "", "saved report.json")
	output := flag.String("output", "", "output file (default stdout)")
	format := flag.String("format", "markdown", "markdown, html, summary, diagnostics or allure (new output directory)")
	flag.Parse()
	flag.Visit(func(f *flag.Flag) {
		if (f.Name == "lookup" || f.Name == "serve" || f.Name == "preview") && f.Value.String() == "" {
			fmt.Fprintf(os.Stderr, "--%s requires a nonempty value\n", f.Name)
			os.Exit(2)
		}
	})
	if *daily && (*history == "" || *preview != "" || *serve != "" || *lookup != "") {
		fmt.Fprintln(os.Stderr, "--daily requires --history DIR without lookup or serving")
		os.Exit(2)
	}
	if *preview != "" && (*serve != "" || *lookup != "" || *history == "") {
		fmt.Fprintln(os.Stderr, "--preview requires --history DIR without --serve or --lookup")
		os.Exit(2)
	}
	if *serve != "" && (*history == "" || *lookup != "") {
		fmt.Fprintln(os.Stderr, "--serve requires --history DIR and cannot be used with --lookup")
		os.Exit(2)
	}
	if *lookup != "" && *history == "" {
		fmt.Fprintln(os.Stderr, "--lookup requires --history DIR")
		os.Exit(2)
	}
	if *history != "" {
		if *input != "" || *output != "" || *format != "markdown" || flag.NArg() != 0 {
			fmt.Fprintln(os.Stderr, "--history DIR cannot be combined with rendering options")
			os.Exit(2)
		}
		if *serve != "" || *preview != "" {
			start, addr := report.ServeHistory, *serve
			if *preview != "" {
				start, addr = report.ServePreview, *preview
			}
			if err := start(*history, addr); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			return
		}
		if *lookup != "" {
			path, err := report.FindRun(*history, *lookup)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			fmt.Println(path)
			return
		}
		h, err := report.ScanHistory(*history, time.Now())
		if err == nil {
			err = h.WriteWithDaily(*history, *daily)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Printf("%s · %d runs · %d warnings\n", filepath.Join(*history, "index.html"), len(h.Runs), len(h.Warnings))
		return
	}
	if *input == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "--input report.json required")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var r report.Report
	if err = json.Unmarshal(raw, &r); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	r.NormalizeLegacyType()
	if r.RunID == "" {
		fmt.Fprintln(os.Stderr, "expected a saved report.json with RunID")
		os.Exit(2)
	}
	var data []byte
	switch *format {
	case "markdown":
		data = []byte(report.RenderMarkdown(r))
	case "html":
		data, err = report.RenderHTML(r)
	case "allure":
		if *output == "" {
			fmt.Fprintln(os.Stderr, "--format allure requires --output NEW_DIRECTORY")
			os.Exit(2)
		}
		if err = report.WriteAllure(*output, r); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	case "diagnostics":
		data, err = r.DiagnosticsJSON()
	case "summary":
		data, err = r.Summary().JSON()
	default:
		err = fmt.Errorf("unknown report format %q", *format)
	}
	if err == nil {
		if *output == "" {
			_, err = os.Stdout.Write(data)
		} else {
			in, e := os.Stat(*input)
			out, _ := os.Stat(*output)
			switch {
			case e != nil:
				err = e
			case out != nil && os.SameFile(in, out):
				err = fmt.Errorf("refusing to overwrite the input report")
			default:
				err = report.AtomicWrite(filepath.Dir(*output), filepath.Base(*output), data)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
