// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
)

// GetSkills retrieves the version 1 skills list.
func (s *resumeService) GetSkills(ctx context.Context) ([]string, error) {
	return s.getSkillsByVersion(ctx, 1)
}

// GetSkillsV2 retrieves the version 2 skills list.
func (s *resumeService) GetSkillsV2(ctx context.Context) ([]string, error) {
	return s.getSkillsByVersion(ctx, 2)
}

func (s *resumeService) getSkillsByVersion(ctx context.Context, version int32) ([]string, error) {
	res, err := s.repo.GetSkillsByVersion(ctx, version)
	if err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, ErrNotFound
	}
	return res, nil
}
