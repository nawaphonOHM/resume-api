// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
)

// GetSkills retrieves the version 1 skills list.
func (s *resumeService) GetSkills(ctx context.Context) ([]string, error) {
	skills, err := s.repo.GetSkillsV1(ctx)
	if err != nil {
		return nil, err
	}
	if len(skills) == 0 {
		return nil, ErrNotFound
	}
	return skills, nil
}

// GetSkillsV2 retrieves the version 2 skills list.
func (s *resumeService) GetSkillsV2(ctx context.Context) ([]SkillItem, error) {
	skills, err := s.repo.GetSkillsV2(ctx)
	if err != nil {
		return nil, err
	}
	if len(skills) == 0 {
		return nil, ErrNotFound
	}
	return skills, nil
}
