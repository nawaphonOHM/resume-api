package resume

import (
	"testing"
)

func TestCollectionConstants(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "experience summary", got: collectionExperienceSummary, want: "title_for_working_experiences"},
		{name: "summary", got: collectionSummary, want: "summary"},
		{name: "skill", got: collectionSkill, want: "skill"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Errorf("expected %q, got %q", test.want, test.got)
			}
		})
	}
}
