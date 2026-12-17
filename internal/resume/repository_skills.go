// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
)

// GetSkillsByVersion retrieves the skills document for the specified version from MongoDB.
func (r *MongoRepository) GetSkillsByVersion(ctx context.Context, version int32) ([]string, error) {
	res, err := queryByVersion[[]string](ctx, r.client, collectionSkill, version)
	if err != nil {
		return nil, err
	}
	return *res, nil
}

// GetSkillsByVersion returns the in-memory skills for the specified version or ErrNotFound.
func (m *MemoryRepository) GetSkillsByVersion(ctx context.Context, version int32) ([]string, error) {
	if err := m.checkErr(ctx); err != nil {
		return nil, err
	}
	var skills []string
	switch version {
	case 1:
		skills = m.Skills
	case 2:
		skills = m.SkillsV2
	default:
		return nil, ErrNotFound
	}
	if skills == nil {
		return nil, ErrNotFound
	}
	return skills, nil
}
