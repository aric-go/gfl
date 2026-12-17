package utils

import (
	"fmt"
	"strings"

	"github.com/ettle/strcase"
)

// GetBranchTypePrefix retrieves the branch type prefix from configuration.
// It returns the custom prefix if configured, otherwise falls back to default values.
//
// Parameters:
//   - config: The YAML configuration containing branch type settings
//   - branchType: The type of branch (e.g., "feature", "fix", "hotfix")
//
// Returns:
//   - string: The prefix to be used for the specified branch type
//
// Default prefixes:
//   - feature: "feature"
//   - fix: "fix"
//   - hotfix: "hotfix"
//   - custom: returns the branchType as-is for unknown types
func GetBranchTypePrefix(config *YamlConfig, branchType string) string {
	switch branchType {
	case "feature":
		if config.FeaturePrefix != "" {
			return config.FeaturePrefix
		}
		return "feature"
	case "fix":
		if config.FixPrefix != "" {
			return config.FixPrefix
		}
		return "fix"
	case "hotfix":
		if config.HotfixPrefix != "" {
			return config.HotfixPrefix
		}
		return "hotfix"
	default:
		// For unknown branch types, return the branchType as-is
		return branchType
	}
}

// GenerateBranchName generates a standardized branch name based on configuration.
// The branch naming follows GitHub Flow conventions with optional developer nickname.
//
// Branch naming patterns:
//   - With nickname: {prefix}/{nickname}/{name}
//   - Without nickname: {prefix}/{name}
//
// Parameters:
//   - config: The YAML configuration containing branch naming settings
//   - branchType: The type of branch (e.g., "feature", "fix", "hotfix", "release")
//   - name: The descriptive name for the branch (e.g., "user-authentication")
//
// Returns:
//   - string: The fully formatted branch name
//
// Examples:
//   - With nickname "aric": "feature/aric/user-authentication"
//   - Without nickname: "feature/user-authentication"
//   - Hotfix with nickname: "hotfix/aric/security-fix"
//   - Custom prefix: "feat/bob/payment-integration"
func GenerateBranchName(config *YamlConfig, branchType, name string) string {
	// Get the appropriate prefix for the branch type
	prefix := GetBranchTypePrefix(config, branchType)

	var branchName string
	// Include nickname if configured, otherwise use simpler format
	if config.Nickname != "" {
		branchName = fmt.Sprintf("%s/%s/%s", prefix, config.Nickname, name)
	} else {
		branchName = fmt.Sprintf("%s/%s", prefix, name)
	}

	// Apply case formatting if configured
	if config.BranchCaseFormat != "" && config.BranchCaseFormat != "original" {
		branchName = FormatBranchName(branchName, config.BranchCaseFormat)
	}

	return branchName
}

// FormatBranchName applies case formatting to a branch name based on configuration.
// It converts only the feature name part (last segment) to the specified format,
// preserving the prefix and nickname.
//
// Parameters:
//   - branchName: The full branch name (e.g., "feature/test/KAT-123" or "feature/KAT-123")
//   - format: The target format ("lower", "upper", "snake", "camel", "pascal", "kebab", "original")
//
// Returns:
//   - string: The formatted branch name
//
// Examples:
//   - "feature/KAT-123" with "lower" -> "feature/kat-123"
//   - "feature/test/KAT-123" with "lower" -> "feature/test/kat-123"
//   - "feature/KAT-123" with "snake" -> "feature/kat_123"
//   - "feature/kat-123" with "camel" -> "feature/kat123"
func FormatBranchName(branchName, format string) string {
	// If format is original or empty, return as-is
	if format == "original" || format == "" {
		return branchName
	}

	// Split branch name into all parts
	parts := strings.Split(branchName, "/")
	if len(parts) < 2 {
		// No prefix found, format the entire string
		return formatString(branchName, format)
	}

	// Format only the last part (feature name), preserve prefix and nickname
	lastIndex := len(parts) - 1
	parts[lastIndex] = formatString(parts[lastIndex], format)

	return strings.Join(parts, "/")
}

// formatString converts a string to the specified case format.
//
// Parameters:
//   - s: The string to format
//   - format: The target format
//
// Returns:
//   - string: The formatted string
func formatString(s, format string) string {
	switch format {
	case "lower":
		return strings.ToLower(s)
	case "upper":
		return strings.ToUpper(s)
	case "snake":
		// Convert kebab-case or other formats to snake_case
		return strcase.ToSnake(s)
	case "camel":
		// Convert to camelCase
		return strcase.ToCamel(s)
	case "pascal":
		// Convert to PascalCase
		return strcase.ToPascal(s)
	case "kebab":
		// Convert to kebab-case
		return strcase.ToKebab(s)
	default:
		// Unknown format, return as-is
		return s
	}
}

// SortBranchesForCheckout normalizes raw `git branch` output and orders branches
// for the interactive checkout list with the following priority:
//
//  1. devBaseBranch (when it exists in the list)
//  2. productionBranch (when it exists and differs from devBaseBranch)
//  3. All remaining branches, preserving their original relative order
//
// Raw `git branch` lines carry a leading marker (`* ` for the current branch and
// two spaces for the others). Those markers are stripped so the displayed option
// is a clean branch name that can be passed directly to `git checkout`.
//
// Parameters:
//   - branches: Raw branch lines from GetLocalBranches (may contain `*` / whitespace)
//   - devBranch: Configured devBaseBranch (empty values are ignored)
//   - prodBranch: Configured productionBranch (empty values are ignored)
//
// Returns:
//   - []string: Normalized, de-duplicated and prioritized branch names
//
// Example:
//
//	Input:  ["* main", "  beta", "  feature/x", "  develop"]
//	Config: devBranch="develop", prodBranch="main"
//	Output: ["develop", "main", "beta", "feature/x"]
func SortBranchesForCheckout(branches []string, devBranch, prodBranch string) []string {
	if len(branches) == 0 {
		return []string{}
	}

	// Strip the git branch marker and surrounding whitespace, drop empties and duplicates.
	normalized := make([]string, 0, len(branches))
	seen := make(map[string]bool, len(branches))
	for _, branch := range branches {
		name := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(branch), "*"))
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		normalized = append(normalized, name)
	}

	// Only promote branches that actually exist in the list.
	devBranch = strings.TrimSpace(devBranch)
	prodBranch = strings.TrimSpace(prodBranch)

	priority := make([]string, 0, 2)
	if devBranch != "" && seen[devBranch] {
		priority = append(priority, devBranch)
	}
	if prodBranch != "" && prodBranch != devBranch && seen[prodBranch] {
		priority = append(priority, prodBranch)
	}

	if len(priority) == 0 {
		return normalized
	}

	prioritized := make(map[string]bool, len(priority))
	for _, branch := range priority {
		prioritized[branch] = true
	}

	result := make([]string, 0, len(normalized))
	result = append(result, priority...)
	for _, branch := range normalized {
		if !prioritized[branch] {
			result = append(result, branch)
		}
	}

	return result
}
