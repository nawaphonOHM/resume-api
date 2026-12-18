// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

// SkillItem represents a version 2 skill entry.
type SkillItem struct {
	URL string `bson:"url" json:"url"`
}
