// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"errors"
)

// ErrNotFound indicates that the requested resume resource does not exist.
var ErrNotFound = errors.New("resource not found")

// Repository defines data access methods for resume domain resources.
type Repository interface {
	// GetLatestDetails retrieves the latest details document.
	GetLatestDetails(context.Context) (*Details, error)
	// GetLatestEducations retrieves the latest education document.
	GetLatestEducations(context.Context) (*Education, error)
	// GetLatestExperiences retrieves the latest experience document.
	GetLatestExperiences(context.Context) ([]*ExperienceItem, error)
	// GetLatestExperienceSummary retrieves the latest experience summary.
	GetLatestExperienceSummary(context.Context) (string, error)
	// GetLatestLinks retrieves the latest links document.
	GetLatestLinks(context.Context) ([]*LinkItem, error)
	// GetLatestPersonalSummary retrieves the latest personal summary document.
	GetLatestPersonalSummary(context.Context) ([]*PersonalSummaryItem, error)
	// GetLatestNames retrieves the latest name document.
	GetLatestNames(context.Context) (string, error)
	// GetSkillsV1 retrieves the version 1 skills document.
	GetSkillsV1(context.Context) ([]string, error)
	// GetSkillsV2 retrieves the version 2 skills document.
	GetSkillsV2(context.Context) ([]SkillItem, error)
	// GetLatestSummaries retrieves the latest summaries document.
	GetLatestSummaries(context.Context) ([]string, error)
	// GetLatestTitles retrieves the latest titles document.
	GetLatestTitles(context.Context) (string, error)
}
