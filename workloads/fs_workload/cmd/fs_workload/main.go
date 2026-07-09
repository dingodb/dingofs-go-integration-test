package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

type Summary struct {
	Command string         `json:"command"`
	Dir     string         `json:"dir"`
	Files   int            `json:"files"`
	Success bool           `json:"success"`
	Ops     map[string]int `json:"ops,omitempty"`
}

type MixedMode struct {
	Command            string
	Write              bool
	Read               bool
	Stat               bool
	List               bool
	RenameDelaySeconds int
}

type RenameObserver struct {
	Retries   atomic.Int64
	Delayed   atomic.Int64
	MaxWaitMs atomic.Int64
}

type RenameTraceEvent struct {
	Event      string `json:"event"`
	Command    string `json:"command"`
	Index      int    `json:"index"`
	Phase      string `json:"phase"`
	Step       string `json:"step"`
	From       string `json:"from"`
	To         string `json:"to"`
	FromExists bool   `json:"from_exists"`
	ToExists   bool   `json:"to_exists"`
	Error      string `json:"error,omitempty"`
	TimeUnixNs int64  `json:"time_unix_ns"`
	PID        int    `json:"pid"`
}

type RenameTracer struct {
	Enabled bool
	Command string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: fs_workload <create|mixed|write_rename|write_read_rename|write_read_stat_rename|write_read_stat_rename_list|rename|verify|cleanup>")
		os.Exit(2)
	}

	switch os.Args[1] {
	case "create":
		runCreate("create", os.Args[2:])
	case "mixed":
		runMixed(MixedMode{Command: "mixed", Write: true, Read: true, Stat: true, List: true}, os.Args[2:])
	case "write_rename":
		runMixed(MixedMode{Command: "write_rename", Write: true}, os.Args[2:])
	case "write_read_rename":
		runMixed(MixedMode{Command: "write_read_rename", Write: true, Read: true}, os.Args[2:])
	case "write_read_stat_rename":
		runMixed(MixedMode{Command: "write_read_stat_rename", Write: true, Read: true, Stat: true}, os.Args[2:])
	case "write_read_stat_rename_list":
		runMixed(MixedMode{Command: "write_read_stat_rename_list", Write: true, Read: true, Stat: true, List: true}, os.Args[2:])
	case "rename":
		runRename(os.Args[2:])
	case "verify":
		runVerify(os.Args[2:])
	case "cleanup":
		runCleanup(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(2)
	}
}

func runCreate(command string, args []string) {
	flags := flag.NewFlagSet(command, flag.ExitOnError)
	dir := flags.String("dir", "", "target directory")
	files := flags.Int("files", 1, "file count")
	concurrency := flags.Int("concurrency", 1, "concurrency")
	_ = flags.Bool("json", false, "json output")
	flags.Parse(args)

	if *dir == "" {
		fmt.Fprintln(os.Stderr, "--dir is required")
		os.Exit(2)
	}
	if *files < 1 {
		fmt.Fprintln(os.Stderr, "--files must be positive")
		os.Exit(2)
	}
	if *concurrency < 1 {
		fmt.Fprintln(os.Stderr, "--concurrency must be positive")
		os.Exit(2)
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	jobs := make(chan int)
	var wg sync.WaitGroup
	var failures atomic.Int64
	for worker := 0; worker < *concurrency; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				if err := createOne(*dir, index); err != nil {
					fmt.Fprintln(os.Stderr, err)
					failures.Add(1)
				}
			}
		}()
	}

	for index := 0; index < *files; index++ {
		jobs <- index
	}
	close(jobs)
	wg.Wait()

	if failures.Load() > 0 {
		os.Exit(1)
	}
	writeSummary(Summary{Command: command, Dir: *dir, Files: *files, Success: true})
}

func createOne(dir string, index int) error {
	path := filepath.Join(dir, fmt.Sprintf("file-%06d", index))
	return os.WriteFile(path, []byte("dingo-test\n"), 0o644)
}

func runMixed(mode MixedMode, args []string) {
	flags := flag.NewFlagSet(mode.Command, flag.ExitOnError)
	dir := flags.String("dir", "", "target directory")
	files := flags.Int("files", 1, "file count")
	concurrency := flags.Int("concurrency", 1, "concurrency")
	traceRename := flags.Bool("trace-rename", false, "emit rename lifecycle events to stderr")
	renameDelaySeconds := flags.Int("rename-delay-seconds", 0, "seconds to sleep between first and second rename")
	_ = flags.Bool("json", false, "json output")
	flags.Parse(args)

	if *dir == "" {
		fmt.Fprintln(os.Stderr, "--dir is required")
		os.Exit(2)
	}
	if *files < 1 {
		fmt.Fprintln(os.Stderr, "--files must be positive")
		os.Exit(2)
	}
	if *concurrency < 1 {
		fmt.Fprintln(os.Stderr, "--concurrency must be positive")
		os.Exit(2)
	}
	if *renameDelaySeconds < 0 {
		fmt.Fprintln(os.Stderr, "--rename-delay-seconds must be non-negative")
		os.Exit(2)
	}
	mode.RenameDelaySeconds = *renameDelaySeconds
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var creates atomic.Int64
	var reads atomic.Int64
	var writes atomic.Int64
	var stats atomic.Int64
	var renames atomic.Int64
	var lists atomic.Int64
	var failures atomic.Int64
	var observer RenameObserver
	tracer := RenameTracer{Enabled: *traceRename, Command: mode.Command}

	jobs := make(chan int)
	var wg sync.WaitGroup
	for worker := 0; worker < *concurrency; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				if err := mixedOne(*dir, index, mode, &creates, &reads, &writes, &stats, &renames, &lists, &observer, tracer); err != nil {
					fmt.Fprintln(os.Stderr, err)
					failures.Add(1)
				}
			}
		}()
	}

	for index := 0; index < *files; index++ {
		jobs <- index
	}
	close(jobs)
	wg.Wait()

	if failures.Load() > 0 {
		os.Exit(1)
	}
	writeSummary(Summary{
		Command: mode.Command,
		Dir:     *dir,
		Files:   *files,
		Success: true,
		Ops: map[string]int{
			"create":             int(creates.Load()),
			"read":               int(reads.Load()),
			"write":              int(writes.Load()),
			"stat":               int(stats.Load()),
			"rename":             int(renames.Load()),
			"list":               int(lists.Load()),
			"rename_retries":     int(observer.Retries.Load()),
			"rename_delayed":     int(observer.Delayed.Load()),
			"rename_max_wait_ms": int(observer.MaxWaitMs.Load()),
		},
	})
}

func mixedOne(dir string, index int, mode MixedMode, creates, reads, writes, stats, renames, lists *atomic.Int64, observer *RenameObserver, tracer RenameTracer) error {
	path := filepath.Join(dir, fmt.Sprintf("file-%06d", index))
	tempPath := filepath.Join(dir, fmt.Sprintf("file-%06d.renamed", index))
	if err := os.WriteFile(path, []byte("dingo-test\n"), 0o644); err != nil {
		return err
	}
	creates.Add(1)

	if mode.Write {
		file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		if _, err := file.WriteString("mixed-write\n"); err != nil {
			file.Close()
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
		writes.Add(1)
	}

	if mode.Read {
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		if _, err := io.ReadAll(input); err != nil {
			input.Close()
			return err
		}
		if err := input.Close(); err != nil {
			return err
		}
		reads.Add(1)
	}

	if mode.Stat {
		if _, err := os.Stat(path); err != nil {
			return err
		}
		stats.Add(1)
	}

	if err := tracedRename(tracer, index, "first", path, tempPath); err != nil {
		return err
	}
	if err := verifyRenameStepState(path, tempPath); err != nil {
		return err
	}
	if mode.RenameDelaySeconds > 0 {
		time.Sleep(time.Duration(mode.RenameDelaySeconds) * time.Second)
	}
	if err := tracedRename(tracer, index, "second", tempPath, path); err != nil {
		return err
	}
	if err := verifyRenameStepState(tempPath, path); err != nil {
		return err
	}
	renames.Add(2)
	if err := waitForRenameFinalState(path, tempPath, observer); err != nil {
		return err
	}

	if mode.List {
		if _, err := os.ReadDir(dir); err != nil {
			return err
		}
		lists.Add(1)
	}

	return nil
}

func runRename(args []string) {
	flags := flag.NewFlagSet("rename", flag.ExitOnError)
	dir := flags.String("dir", "", "target directory")
	files := flags.Int("files", 1, "file count")
	concurrency := flags.Int("concurrency", 1, "concurrency")
	traceRename := flags.Bool("trace-rename", false, "emit rename lifecycle events to stderr")
	_ = flags.Bool("json", false, "json output")
	flags.Parse(args)

	if *dir == "" {
		fmt.Fprintln(os.Stderr, "--dir is required")
		os.Exit(2)
	}
	if *files < 1 {
		fmt.Fprintln(os.Stderr, "--files must be positive")
		os.Exit(2)
	}
	if *concurrency < 1 {
		fmt.Fprintln(os.Stderr, "--concurrency must be positive")
		os.Exit(2)
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var creates atomic.Int64
	var renames atomic.Int64
	var stats atomic.Int64
	var failures atomic.Int64
	var observer RenameObserver
	tracer := RenameTracer{Enabled: *traceRename, Command: "rename"}

	jobs := make(chan int)
	var wg sync.WaitGroup
	for worker := 0; worker < *concurrency; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				if err := renameOne(*dir, index, &creates, &renames, &stats, &observer, tracer); err != nil {
					fmt.Fprintln(os.Stderr, err)
					failures.Add(1)
				}
			}
		}()
	}

	for index := 0; index < *files; index++ {
		jobs <- index
	}
	close(jobs)
	wg.Wait()

	if failures.Load() > 0 {
		os.Exit(1)
	}
	for i := 0; i < *files; i++ {
		path := filepath.Join(*dir, fmt.Sprintf("file-%06d", i))
		tempPath := filepath.Join(*dir, fmt.Sprintf("file-%06d.renamed", i))
		if _, err := os.Stat(path); err != nil {
			fmt.Fprintf(os.Stderr, "final path missing after successful rename: %s: %v\n", path, err)
			os.Exit(1)
		}
		if _, err := os.Stat(tempPath); err == nil {
			fmt.Fprintf(os.Stderr, "temporary rename path still exists after successful rename: %s\n", tempPath)
			os.Exit(1)
		} else if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "failed to stat temporary rename path: %s: %v\n", tempPath, err)
			os.Exit(1)
		}
	}

	writeSummary(Summary{
		Command: "rename",
		Dir:     *dir,
		Files:   *files,
		Success: true,
		Ops: map[string]int{
			"create":             int(creates.Load()),
			"rename":             int(renames.Load()),
			"stat":               int(stats.Load()),
			"rename_retries":     int(observer.Retries.Load()),
			"rename_delayed":     int(observer.Delayed.Load()),
			"rename_max_wait_ms": int(observer.MaxWaitMs.Load()),
		},
	})
}

func renameOne(dir string, index int, creates, renames, stats *atomic.Int64, observer *RenameObserver, tracer RenameTracer) error {
	path := filepath.Join(dir, fmt.Sprintf("file-%06d", index))
	tempPath := filepath.Join(dir, fmt.Sprintf("file-%06d.renamed", index))
	if err := os.WriteFile(path, []byte("dingo-rename-test\n"), 0o644); err != nil {
		return err
	}
	creates.Add(1)
	if err := tracedRename(tracer, index, "first", path, tempPath); err != nil {
		return err
	}
	if err := verifyRenameStepState(path, tempPath); err != nil {
		return err
	}
	if err := tracedRename(tracer, index, "second", tempPath, path); err != nil {
		return err
	}
	if err := verifyRenameStepState(tempPath, path); err != nil {
		return err
	}
	renames.Add(2)
	if err := waitForRenameFinalState(path, tempPath, observer); err != nil {
		return err
	}
	stats.Add(1)
	return nil
}

func tracedRename(tracer RenameTracer, index int, step, from, to string) error {
	emitRenameTrace(tracer, index, "before", step, from, to, nil)
	err := os.Rename(from, to)
	emitRenameTrace(tracer, index, "after", step, from, to, err)
	return err
}

func emitRenameTrace(tracer RenameTracer, index int, phase, step, from, to string, opErr error) {
	if !tracer.Enabled {
		return
	}
	fromExists, fromErr := existsQuiet(from)
	toExists, toErr := existsQuiet(to)
	errText := ""
	if opErr != nil {
		errText = opErr.Error()
	} else if fromErr != nil {
		errText = fromErr.Error()
	} else if toErr != nil {
		errText = toErr.Error()
	}
	event := RenameTraceEvent{
		Event:      "rename_trace",
		Command:    tracer.Command,
		Index:      index,
		Phase:      phase,
		Step:       step,
		From:       from,
		To:         to,
		FromExists: fromExists,
		ToExists:   toExists,
		Error:      errText,
		TimeUnixNs: time.Now().UnixNano(),
		PID:        os.Getpid(),
	}
	data, err := json.Marshal(event)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rename_trace_marshal_error: %v\n", err)
		return
	}
	fmt.Fprintln(os.Stderr, string(data))
}

func existsQuiet(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, fmt.Errorf("failed to stat path: %s: %w", path, err)
}

func verifyRenameStepState(gonePath, expectedPath string) error {
	goneExists, goneErr := exists(gonePath)
	expectedExists, expectedErr := exists(expectedPath)
	if goneErr != nil {
		return goneErr
	}
	if expectedErr != nil {
		return expectedErr
	}
	if goneExists && expectedExists {
		return fmt.Errorf("rename step left both paths visible: old=%s new=%s", gonePath, expectedPath)
	}
	if !goneExists && !expectedExists {
		return fmt.Errorf("rename step left neither path visible: old=%s new=%s", gonePath, expectedPath)
	}
	if goneExists {
		return fmt.Errorf("rename step old path still exists: %s", gonePath)
	}
	if !expectedExists {
		return fmt.Errorf("rename step expected path missing: %s", expectedPath)
	}
	return nil
}

func waitForRenameFinalState(path, tempPath string, observer *RenameObserver) error {
	delays := []time.Duration{
		0,
		100 * time.Millisecond,
		500 * time.Millisecond,
		1 * time.Second,
		3 * time.Second,
		5 * time.Second,
		10 * time.Second,
	}
	var lastErr error
	waited := time.Duration(0)
	for attempt, delay := range delays {
		if delay > 0 {
			time.Sleep(delay)
			waited += delay
		}
		if err := verifyRenameFinalState(path, tempPath); err == nil {
			if attempt > 0 {
				observer.Delayed.Add(1)
				observer.Retries.Add(int64(attempt))
				updateMaxWaitMs(&observer.MaxWaitMs, int64(waited/time.Millisecond))
			}
			return nil
		} else {
			lastErr = err
		}
	}
	return fmt.Errorf("rename final state did not converge after %dms: %w", waited/time.Millisecond, lastErr)
}

func verifyRenameFinalState(path, tempPath string) error {
	pathExists, pathErr := exists(path)
	tempExists, tempErr := exists(tempPath)
	if pathErr != nil {
		return pathErr
	}
	if tempErr != nil {
		return tempErr
	}
	if !pathExists {
		return fmt.Errorf("final path missing after successful rename: %s", path)
	}
	if tempExists {
		return fmt.Errorf("temporary rename path still exists after successful rename: %s", tempPath)
	}
	return nil
}

func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, fmt.Errorf("failed to stat path: %s: %w", path, err)
}

func updateMaxWaitMs(max *atomic.Int64, value int64) {
	for {
		current := max.Load()
		if value <= current {
			return
		}
		if max.CompareAndSwap(current, value) {
			return
		}
	}
}

func runVerify(args []string) {
	flags := flag.NewFlagSet("verify", flag.ExitOnError)
	dir := flags.String("dir", "", "target directory")
	files := flags.Int("files", 1, "file count")
	_ = flags.Bool("json", false, "json output")
	flags.Parse(args)

	for i := 0; i < *files; i++ {
		path := filepath.Join(*dir, fmt.Sprintf("file-%06d", i))
		if _, err := os.Stat(path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	writeSummary(Summary{Command: "verify", Dir: *dir, Files: *files, Success: true})
}

func runCleanup(args []string) {
	flags := flag.NewFlagSet("cleanup", flag.ExitOnError)
	dir := flags.String("dir", "", "target directory")
	_ = flags.Bool("json", false, "json output")
	flags.Parse(args)
	if err := os.RemoveAll(*dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	writeSummary(Summary{Command: "cleanup", Dir: *dir, Success: true})
}

func writeSummary(summary Summary) {
	data, err := json.Marshal(summary)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(data))
}
