package config

import (
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/environment"
	"testing"
)

func TestJointNormalProfileMatrix(t *testing.T) {
	yes, no := true, false
	empty := ""
	p := environment.ProfileSpec{CacheStore: "none", EnableStage: true, FillGroupCache: &yes, CacheGroup: "owned"}
	if err := validateJointProfile(cachepath.JointFillCTO, p); err != nil {
		t.Fatal(err)
	}
	if err := validateJointProfile(cachepath.JointLazyCTO, p); err == nil {
		t.Fatal("fill=true accepted for lazy")
	}
	p.FillGroupCache = &no
	if err := validateJointProfile(cachepath.JointLazyCTO, p); err != nil {
		t.Fatal(err)
	}
	p.Writeback = true
	p.WritebackSuffix = &empty
	if err := validateJointProfile(cachepath.JointWriteback, p); err != nil {
		t.Fatal(err)
	}
	p.EnableCache = true
	if err := validateJointProfile(cachepath.JointWriteback, p); err == nil {
		t.Fatal("local cache accepted")
	}
}
