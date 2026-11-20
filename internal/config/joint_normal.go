package config

import (
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/environment"
	"fmt"
)

func validateJointProfile(mode cachepath.JointMode, p environment.ProfileSpec) error {
	if p.CacheStore != "none" || p.EnableCache || !p.EnableStage || p.CacheGroup == "" || p.FillGroupCache == nil {
		return fmt.Errorf("joint normal case requires remote-only explicit profile")
	}
	switch mode {
	case cachepath.JointFillCTO:
		if !p.Writeback && *p.FillGroupCache {
			return nil
		}
	case cachepath.JointLazyCTO:
		if !p.Writeback && !*p.FillGroupCache {
			return nil
		}
	case cachepath.JointWriteback:
		if p.Writeback && p.WritebackSuffix != nil && *p.WritebackSuffix == "" {
			return nil
		}
	}
	return fmt.Errorf("profile does not satisfy joint mode %s", mode)
}
