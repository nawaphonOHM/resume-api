// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
)

// GetSkillsV1 retrieves the version 1 skills document from MongoDB.
func (r *MongoRepository) GetSkillsV1(ctx context.Context) ([]string, error) {
	res, err := queryByVersion[[]string](ctx, r.client, collectionSkill, 1)
	if err != nil {
		return nil, err
	}
	return *res, nil
}

const skillDocumentVersionThree = 3

// GetSkillsV2 retrieves the version 3 skills document from MongoDB.
func (r *MongoRepository) GetSkillsV2(ctx context.Context) ([]SkillItem, error) {
	res, err := queryByVersion[[]SkillItem](ctx, r.client, collectionSkill, skillDocumentVersionThree)
	if err != nil {
		return nil, err
	}
	return *res, nil
}

// GetSkillsV1 returns the in-memory version 1 skills or ErrNotFound.
func (m *MemoryRepository) GetSkillsV1(ctx context.Context) ([]string, error) {
	if err := m.checkErr(ctx); err != nil {
		return nil, err
	}
	if m.Skills == nil {
		return nil, ErrNotFound
	}
	return m.Skills, nil
}

// GetSkillsV2 returns the in-memory version 2 skill items or ErrNotFound.
func (m *MemoryRepository) GetSkillsV2(ctx context.Context) ([]SkillItem, error) {
	if err := m.checkErr(ctx); err != nil {
		return nil, err
	}
	if m.SkillsV2 == nil {
		return nil, ErrNotFound
	}
	return m.SkillsV2, nil
}
