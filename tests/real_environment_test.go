//go:build realenv

package tests

import (
	"context"
	dingofstest "dingofs-test"
	"os"
	"testing"
	"time"
)

func TestExplicitEnvironment(t *testing.T) {
	config, helper := os.Getenv("DINGOFS_TEST_CONFIG"), os.Getenv("DINGOFS_TEST_HELPER")
	if config == "" || helper == "" {
		t.Fatal("realenv requires explicit DINGOFS_TEST_CONFIG and DINGOFS_TEST_HELPER; no target auto-discovery")
	}
	r, err := dingofstest.Run(context.Background(), dingofstest.Options{ConfigPath: config, GroupName: os.Getenv("DINGOFS_TEST_GROUP"), SuiteName: os.Getenv("DINGOFS_TEST_SUITE"), HelperPath: helper, Timeout: 5 * time.Minute})
	if err != nil || !r.Passed() {
		t.Fatalf("report=%+v err=%v", r, err)
	}
}
