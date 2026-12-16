package cmd

import "testing"

func TestResolvePrBaseBranch(t *testing.T) {
	tests := []struct {
		name             string
		currentBranch    string
		explicitBase     string
		devBranch        string
		productionBranch string
		want             string
	}{
		{
			name:             "feature branch keeps dev base",
			currentBranch:    "feature/afei/user-auth",
			devBranch:        "dev",
			productionBranch: "main",
			want:             "dev",
		},
		{
			name:             "fix branch keeps dev base",
			currentBranch:    "fix/afei/typo",
			devBranch:        "dev",
			productionBranch: "main",
			want:             "dev",
		},
		{
			name:             "hotfix branch keeps dev base",
			currentBranch:    "hotfix/afei/cve",
			devBranch:        "dev",
			productionBranch: "main",
			want:             "dev",
		},
		{
			name:             "dev branch targets production",
			currentBranch:    "dev",
			devBranch:        "dev",
			productionBranch: "main",
			want:             "main",
		},
		{
			name:             "develop branch targets configured master",
			currentBranch:    "develop",
			devBranch:        "develop",
			productionBranch: "master",
			want:             "master",
		},
		{
			name:             "production branch targets dev",
			currentBranch:    "main",
			devBranch:        "dev",
			productionBranch: "main",
			want:             "dev",
		},
		{
			name:             "master branch targets configured dev",
			currentBranch:    "master",
			devBranch:        "dev",
			productionBranch: "master",
			want:             "dev",
		},
		{
			name:             "explicit arg overrides dev auto detection",
			currentBranch:    "dev",
			explicitBase:     "release/1.0.0",
			devBranch:        "dev",
			productionBranch: "main",
			want:             "release/1.0.0",
		},
		{
			name:             "explicit arg overrides production auto detection",
			currentBranch:    "main",
			explicitBase:     "staging",
			devBranch:        "dev",
			productionBranch: "main",
			want:             "staging",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolvePrBaseBranch(tt.currentBranch, tt.explicitBase, tt.devBranch, tt.productionBranch)
			if got != tt.want {
				t.Errorf("resolvePrBaseBranch(%q, %q, %q, %q) = %q, want %q",
					tt.currentBranch, tt.explicitBase, tt.devBranch, tt.productionBranch, got, tt.want)
			}
		})
	}
}
