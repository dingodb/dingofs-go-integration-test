package cases

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"
)

// ChunkCacheMatrix verifies serial cross-boundary updates through a warmed
// reader and a previously cold independent reader.
func ChunkCacheMatrix(ctx context.Context, c *CaseContext) error {
	return chunkCacheMatrixPhases(ctx, c, directDataPhases(ctx))
}

func chunkCacheMatrixPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布初始边界文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Clients["client3"] == nil || c.Checks == nil {
		return fmt.Errorf("chunk matrix requires writer, hot and cold readers")
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("chunk matrix requires close-to-open contract")
	}
	mutator, ok := c.Client.(CTOMutationClient)
	if !ok {
		return fmt.Errorf("writer lacks sync mutation")
	}
	boundaryWriter, ok := c.Client.(BoundaryClient)
	if !ok {
		return fmt.Errorf("writer lacks truncate sync")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	plan, err := strictCTOPlan(c.Seed, "chunk", c)
	if err != nil {
		return err
	}
	name := c.paramString("filename", "payload")
	var published time.Time
	observe := func(role, phase string, client Client, want []byte) error {
		cto, ok := client.(CTOReader)
		if !ok {
			return fmt.Errorf("%s lacks first-open digest", role)
		}
		meta, ok := client.(MetadataClient)
		if !ok {
			return fmt.Errorf("%s lacks metadata", role)
		}
		boundary, ok := client.(BoundaryClient)
		if !ok {
			return fmt.Errorf("%s lacks EOF probe", role)
		}
		copyContext := *c
		copyContext.ReaderCTO, copyContext.ReaderMetadata, copyContext.ReaderBoundary = cto, meta, boundary
		sum := sha256.Sum256(want)
		windowForRole := window
		if c.rule == CacheExpiry {
			readerRole := "client2"
			if role == "cold" {
				readerRole = "client3"
			}
			windowForRole = c.cacheWindow(readerRole, ChunkTTLFlag)
		}
		return observeStrictCTO(ctx, &copyContext, role+"-"+phase, fmt.Sprintf("%x", sum), int64(len(want)), -1, published, windowForRole)
	}
	r, e := c.Client.WriteFile(ctx, name, plan.versions[0])
	published = time.Now()
	if err = operation("initial boundary write", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("publish/v1", true, r.Bytes == int64(len(plan.versions[0]))); err != nil {
		return err
	}
	ctx, phaseErr = begin("热读端核验初始文件")
	if phaseErr != nil {
		return phaseErr
	}
	if err = observe("hot", "v1", c.Reader, plan.versions[0]); err != nil {
		return err
	}
	patchStages := []struct{ publish, verify string }{
		{"首次跨边界同步定位写", "热读端核验首次覆盖"},
		{"第二次跨边界同步定位写", "热读端核验第二次覆盖"},
	}
	for index, stage := range patchStages {
		version := index + 2
		ctx, phaseErr = begin(stage.publish)
		if phaseErr != nil {
			return phaseErr
		}
		mutation := plan.mutations[index]
		mutation.Sync = true
		r, e = mutator.PublishMutation(ctx, name, mutation)
		published = time.Now()
		if err = operation(fmt.Sprintf("boundary mutation v%d", version), r, e); err != nil {
			return err
		}
		if err = c.Checks.Bool(fmt.Sprintf("publish/v%d", version), true, r.Bytes == int64(len(mutation.Data))); err != nil {
			return err
		}
		ctx, phaseErr = begin(stage.verify)
		if phaseErr != nil {
			return phaseErr
		}
		if err = observe("hot", fmt.Sprintf("v%d", version), c.Reader, plan.versions[index+1]); err != nil {
			return err
		}
	}
	ctx, phaseErr = begin("同步截断至块边界前")
	if phaseErr != nil {
		return phaseErr
	}
	finalSize := boundary - 1
	r, e = boundaryWriter.TruncateSync(ctx, name, finalSize)
	published = time.Now()
	if err = operation("boundary shrink", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("publish/v4", true, true); err != nil {
		return err
	}
	final := plan.versions[2][:finalSize]
	ctx, phaseErr = begin("热读端核验截断结果")
	if phaseErr != nil {
		return phaseErr
	}
	if err = observe("hot", "v4", c.Reader, final); err != nil {
		return err
	}
	ctx, phaseErr = begin("冷读端核验截断结果")
	if phaseErr != nil {
		return phaseErr
	}
	if err = observe("cold", "v4", c.Clients["client3"], final); err != nil {
		return err
	}
	ctx, phaseErr = begin("两端核对保留的末字节")
	if phaseErr != nil {
		return phaseErr
	}
	for _, item := range []struct {
		role   string
		client Client
	}{{"hot", c.Reader}, {"cold", c.Clients["client3"]}} {
		boundaryReader, ok := item.client.(BoundaryClient)
		if !ok {
			return fmt.Errorf("%s lacks guard probe", item.role)
		}
		guard, result, e := boundaryReader.ReadAt(ctx, name, finalSize-1, 1)
		if err = operation(item.role+" guard read", result, e); err != nil {
			return err
		}
		if err = c.Checks.Content("guard/"+item.role, final[finalSize-1:finalSize], guard); err != nil {
			return err
		}
	}
	return nil
}
