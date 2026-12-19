// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

// SkillItem represents a skill entry.
type SkillItem struct {
	URL  string `bson:"url" json:"url"`
	Name string `bson:"name" json:"name,omitempty"`
}
