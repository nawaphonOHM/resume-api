// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

// PersonalSummaryItem represents a personal summary entry.
type PersonalSummaryItem struct {
	Title       string `bson:"title" json:"title"`
	Detail      string `bson:"detail" json:"detail"`
	OrderNumber int    `bson:"order_number" json:"order_number"`
}
