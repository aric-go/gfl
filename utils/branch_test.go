package utils

import (
	"reflect"
	"testing"
)

func TestSortBranchesForCheckout(t *testing.T) {
	tests := []struct {
		name       string
		branches   []string
		devBranch  string
		prodBranch string
		want       []string
	}{
		{
			name:       "dev first production second then others",
			branches:   []string{"* main", "  beta", "  feature/x", "  develop", "  hotfix/y"},
			devBranch:  "develop",
			prodBranch: "main",
			want:       []string{"develop", "main", "beta", "feature/x", "hotfix/y"},
		},
		{
			name:       "preserves original order of remaining branches",
			branches:   []string{"  z-topic", "* main", "  a-topic", "  dev"},
			devBranch:  "dev",
			prodBranch: "main",
			want:       []string{"dev", "main", "z-topic", "a-topic"},
		},
		{
			name:       "missing configured branches are not added",
			branches:   []string{"* trunk", "  feature/a"},
			devBranch:  "develop",
			prodBranch: "main",
			want:       []string{"trunk", "feature/a"},
		},
		{
			name:       "only dev branch present",
			branches:   []string{"* main", "  develop", "  feature/a"},
			devBranch:  "develop",
			prodBranch: "release",
			want:       []string{"develop", "main", "feature/a"},
		},
		{
			name:       "only production branch present",
			branches:   []string{"* main", "  develop", "  feature/a"},
			devBranch:  "beta",
			prodBranch: "main",
			want:       []string{"main", "develop", "feature/a"},
		},
		{
			name:       "same dev and production branch appears once",
			branches:   []string{"* main", "  feature/a"},
			devBranch:  "main",
			prodBranch: "main",
			want:       []string{"main", "feature/a"},
		},
		{
			name:       "empty config returns normalized list",
			branches:   []string{"* main", "  develop", "  feature/a"},
			devBranch:  "",
			prodBranch: "",
			want:       []string{"main", "develop", "feature/a"},
		},
		{
			name:       "drops empty and duplicate entries",
			branches:   []string{"* main", "  main", "   ", "", "  develop"},
			devBranch:  "develop",
			prodBranch: "main",
			want:       []string{"develop", "main"},
		},
		{
			name:       "empty input",
			branches:   nil,
			devBranch:  "dev",
			prodBranch: "main",
			want:       []string{},
		},
		{
			name:       "clean branch names pass through",
			branches:   []string{"main", "dev", "feature/a"},
			devBranch:  "dev",
			prodBranch: "main",
			want:       []string{"dev", "main", "feature/a"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SortBranchesForCheckout(tt.branches, tt.devBranch, tt.prodBranch)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SortBranchesForCheckout() = %v, want %v", got, tt.want)
			}
		})
	}
}
