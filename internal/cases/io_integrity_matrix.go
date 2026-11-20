package cases

import (
	"context"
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
func ioPatternRoundtrip(ctx context.Context, c *CaseContext, name string, size int64, pattern string) (string, bool, error) {
	w, ok := c.Client.(IOPatternClient)
	if !ok {
		return "", false, fmt.Errorf("writer io pattern capability required")
	}
	if c.ReaderBoundary == nil {
		return "", false, fmt.Errorf("reader digest capability required")
	}
	want, n, r, e := w.WriteIOPattern(ctx, name, size, c.Seed, pattern)
	if e = operation("io pattern write", r, e); e != nil {
		return "", false, e
	}
	if n != size {
		return "", false, fmt.Errorf("io pattern writer length %d, want %d", n, size)
	}
	if err := finalConsistencyBarrier(ctx, c, "io-pattern/"+name); err != nil {
		return "", false, err
	}
	got, readN, r, e := c.ReaderBoundary.DigestFile(ctx, name)
	if e = operation("io pattern digest", r, e); e != nil {
		return "", false, e
	}
	return want, n == size && readN == size && got == want, nil
}
func BlockSizeIntegrityMatrix(ctx context.Context, c *CaseContext) error {
	sizes, err := parseIOMatrixSizes(c.paramString("block_sizes", "4KiB,128KiB,4MiB,16MiB,64MiB"))
	if err != nil {
		return err
	}
	all := true
	var first string
	for i, size := range sizes {
		d, ok, e := ioPatternRoundtrip(ctx, c, fmt.Sprintf("block-%d", i), size, "sequential")
		if e != nil {
			return e
		}
		all = all && ok
		if i == 0 {
			first = d
		}
	}
	again, ok, e := ioPatternRoundtrip(ctx, c, "block-repeat", sizes[0], "sequential")
	if e != nil {
		return e
	}
	return errorsJoin(c.Checks.Bool("all-block-sizes", true, all), c.Checks.Bool("repeatable", true, ok && again == first))
}
func RandomSequentialPatternMatrix(ctx context.Context, c *CaseContext) error {
	sizeList, err := parseIOMatrixSizes(c.paramString("file_size", "4MiB"))
	if err != nil || len(sizeList) != 1 {
		return fmt.Errorf("invalid pattern file size")
	}
	patterns := strings.Split(c.paramString("patterns", "sequential,reverse,random,overlap"), ",")
	all := true
	var random string
	for i, p := range patterns {
		p = strings.TrimSpace(p)
		d, ok, e := ioPatternRoundtrip(ctx, c, fmt.Sprintf("pattern-%d", i), sizeList[0], p)
		if e != nil {
			return e
		}
		all = all && ok
		if p == "random" {
			random = d
		}
	}
	again, ok, e := ioPatternRoundtrip(ctx, c, "pattern-repeat", sizeList[0], "random")
	if e != nil {
		return e
	}
	return errorsJoin(c.Checks.Bool("all-patterns", true, all), c.Checks.Bool("repeatable", true, ok && again == random))
}
