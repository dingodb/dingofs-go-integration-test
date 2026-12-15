package cases

import (
	"context"
	"dingofs-test/internal/steptrace"
	"errors"
	"fmt"
	"strings"
)

func parseIOMatrixSizes(raw string) ([]int64, error) {
	parts := strings.Split(raw, ",")
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		n, e := parseParameterSize(strings.TrimSpace(p))
		if e != nil {
			return nil, e
		}
		out = append(out, int64(n))
	}
	return out, nil
}

type ioPatternReadback struct {
	expectedSHA256 string
	actualSHA256   string
	readSize       int64
}

func (r ioPatternReadback) matches(size int64) bool {
	return r.readSize == size && r.actualSHA256 == r.expectedSHA256
}

func ioPatternRoundtrip(ctx context.Context, c *CaseContext, name string, size int64, pattern string) (ioPatternReadback, error) {
	w, ok := c.Client.(IOPatternClient)
	if !ok {
		return ioPatternReadback{}, fmt.Errorf("client1 io pattern capability required")
	}
	if c.ReaderBoundary == nil {
		return ioPatternReadback{}, fmt.Errorf("client2 digest capability required")
	}
	want, n, r, e := w.WriteIOPattern(ctx, name, size, c.Seed, pattern)
	if e = operation("client1 io pattern write", r, e); e != nil {
		return ioPatternReadback{}, e
	}
	if n != size {
		return ioPatternReadback{}, fmt.Errorf("client1 io pattern writer length %d, want %d", n, size)
	}
	if err := finalConsistencyBarrier(ctx, c, "io-pattern/"+name); err != nil {
		return ioPatternReadback{}, err
	}
	got, readN, r, e := c.ReaderBoundary.DigestFile(ctx, name)
	if e = operation("client2 io pattern digest", r, e); e != nil {
		return ioPatternReadback{}, e
	}
	return ioPatternReadback{expectedSHA256: want, actualSHA256: got, readSize: readN}, nil
}

func BlockSizeIntegrityMatrix(ctx context.Context, c *CaseContext) error {
	run := blockSizeWorkflow(c)
	sizes, err := parseIOMatrixSizes(c.paramString("block_sizes", "4KiB,128KiB,4MiB,16MiB,64MiB"))
	if err != nil {
		return err
	}
	var result error
	for range sizes {
		err := run(ctx, StepDefinition{Operation: "按指定尺寸写入并核对摘要"})
		result = errors.Join(result, err)
		if err != nil && !steptrace.CanContinue(err) {
			return result
		}
	}
	return errors.Join(result, run(ctx, StepDefinition{Operation: "重复首个尺寸并比较摘要"}))
}

func blockSizeWorkflow(c *CaseContext) workflowRun {
	sizes, parseErr := parseIOMatrixSizes(c.paramString("block_sizes", "4KiB,128KiB,4MiB,16MiB,64MiB"))
	index := 0
	allMatched := true
	var firstDigest string
	return func(ctx context.Context, step StepDefinition) error {
		if parseErr != nil {
			return parseErr
		}
		if step.Operation == "重复首个尺寸并比较摘要" {
			result, err := ioPatternRoundtrip(ctx, c, "block-repeat", sizes[0], "sequential")
			if err != nil {
				return err
			}
			return c.Checks.Bool("repeatable", true, result.matches(sizes[0]) && result.expectedSHA256 == firstDigest)
		}
		if index >= len(sizes) {
			return fmt.Errorf("missing block size for matrix step %d", index+1)
		}
		size := sizes[index]
		result, err := ioPatternRoundtrip(ctx, c, fmt.Sprintf("block-%d", index), size, "sequential")
		if err != nil {
			return err
		}
		if index == 0 {
			firstDigest = result.expectedSHA256
		}
		allMatched = allMatched && result.matches(size)
		index++
		checkErr := c.Checks.Digest(fmt.Sprintf("digest/%d", size), result.expectedSHA256, result.actualSHA256, size, result.readSize)
		if index == len(sizes) {
			checkErr = errors.Join(checkErr, c.Checks.Bool("all-block-sizes", true, allMatched))
		}
		return steptrace.CompletedChecks(checkErr)
	}
}

func RandomSequentialPatternMatrix(ctx context.Context, c *CaseContext) error {
	run := randomPatternWorkflow(c)
	first := run(ctx, StepDefinition{Operation: "写入并校验四种模式"})
	if first != nil && !steptrace.CanContinue(first) {
		return first
	}
	return errors.Join(first, run(ctx, StepDefinition{Operation: "重复随机写入并校验"}))
}

func randomPatternWorkflow(c *CaseContext) workflowRun {
	var firstRandom string
	return func(ctx context.Context, step StepDefinition) error {
		var checkErr error
		sizeList, err := parseIOMatrixSizes(c.paramString("file_size", "4MiB"))
		if err != nil || len(sizeList) != 1 {
			return fmt.Errorf("invalid pattern file size")
		}
		size := sizeList[0]
		verifyRead := func(name, pattern, key string) (string, error) {
			result, err := ioPatternRoundtrip(ctx, c, name, size, pattern)
			if err != nil {
				return "", fmt.Errorf("%s: %w", key, err)
			}
			err = c.Checks.Digest(key, result.expectedSHA256, result.actualSHA256, size, result.readSize)
			checkErr = errors.Join(checkErr, err)
			return result.expectedSHA256, nil
		}

		if step.Operation == "写入并校验四种模式" {
			for i, pattern := range ioMatrixPatterns {
				digest, err := verifyRead(fmt.Sprintf("pattern-%d", i), pattern, "client2/"+pattern)
				if err != nil {
					return errors.Join(checkErr, err)
				}
				if pattern == "random" {
					firstRandom = digest
				}
			}
			return steptrace.CompletedChecks(checkErr)
		}
		repeated, err := verifyRead("pattern-repeat", "random", "client2/random-repeat")
		if err != nil {
			return errors.Join(checkErr, err)
		}
		return errors.Join(checkErr, c.Checks.Bool("repeatable", true, repeated == firstRandom))
	}
}
