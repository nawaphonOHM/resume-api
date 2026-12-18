// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
)

// Service defines the business logic interface for resume operations.
type Service interface {
	// GetDetails retrieves the latest personal details.
	GetDetails(context.Context) (*Details, error)
	// GetEducations retrieves the latest education background.
	GetEducations(context.Context) (*Education, error)
	// GetExperiences retrieves the latest work experiences.
	GetExperiences(context.Context) ([]*ExperienceItem, error)
	// GetExperienceSummary retrieves the latest work experience summary.
	GetExperienceSummary(context.Context) (string, error)
	// GetLinks retrieves the latest external links.
	GetLinks(context.Context) ([]*LinkItem, error)
	// GetPersonalSummary retrieves the latest personal summary.
	GetPersonalSummary(context.Context) ([]*PersonalSummaryItem, error)
	// GetNames retrieves the latest display name.
	GetNames(context.Context) (string, error)
	// GetSkills retrieves the version 1 skills list.
	GetSkills(context.Context) ([]string, error)
	// GetSkillsV2 retrieves the version 2 skills list.
	GetSkillsV2(context.Context) ([]SkillItem, error)
	// GetSummaries retrieves the latest resume summaries.
	GetSummaries(context.Context) ([]string, error)
	// GetTitles retrieves the latest professional title.
	GetTitles(context.Context) (string, error)
}

type resumeService struct {
	repo Repository
}

// NewService creates a new resume Service instance.
func NewService(repo Repository) Service {
	return &resumeService{repo: repo}
}

func (s *resumeService) GetDetails(ctx context.Context) (*Details, error) {
	return s.repo.GetLatestDetails(ctx)
}

func (s *resumeService) GetEducations(ctx context.Context) (*Education, error) {
	return s.repo.GetLatestEducations(ctx)
}

func (s *resumeService) GetExperiences(ctx context.Context) ([]*ExperienceItem, error) {
	return s.repo.GetLatestExperiences(ctx)
}

func (s *resumeService) GetExperienceSummary(ctx context.Context) (string, error) {
	summary, err := s.repo.GetLatestExperienceSummary(ctx)
	if err != nil {
		return "", err
	}
	if summary == "" {
		return "", ErrNotFound
	}
	return summary, nil
}

func (s *resumeService) GetLinks(ctx context.Context) ([]*LinkItem, error) {
	return s.repo.GetLatestLinks(ctx)
}

func (s *resumeService) GetPersonalSummary(ctx context.Context) ([]*PersonalSummaryItem, error) {
	return s.repo.GetLatestPersonalSummary(ctx)
}

func (s *resumeService) GetNames(ctx context.Context) (string, error) {
	return s.repo.GetLatestNames(ctx)
}

func (s *resumeService) GetTitles(ctx context.Context) (string, error) {
	title, err := s.repo.GetLatestTitles(ctx)
	if err != nil {
		return "", err
	}
	if title == "" {
		return "", ErrNotFound
	}
	return title, nil
}
