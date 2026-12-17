package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	str "gfl/utils/strings"
)

// YamlKV represents a single top-level scalar key/value pair to write into a
// YAML file while preserving the file's existing comments and formatting.
type YamlKV struct {
	Key   string
	Value string
}

// GetEffectiveConfigPath returns the highest-priority config file that exists
// (custom > local > global), or "" when none exists. Resolution is repo-root
// aware, so running from a subdirectory behaves like running from the root.
func GetEffectiveConfigPath() string {
	info := ReadConfigWithSources()
	for i := len(info.Sources) - 1; i >= 0; i-- {
		if info.Sources[i].Exists {
			return info.Sources[i].Path
		}
	}
	return ""
}

// GetSetupConfigPath returns the config file that setup should update:
//   - GFL_CONFIG_FILE when set (created if missing)
//   - otherwise the highest-priority existing config (local > global)
//   - otherwise the global config at the repo root (or CWD outside a repo)
func GetSetupConfigPath() string {
	if custom := os.Getenv("GFL_CONFIG_FILE"); custom != "" {
		return custom
	}
	if existing := GetEffectiveConfigPath(); existing != "" {
		return existing
	}
	root := ""
	if out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output(); err == nil {
		root = strings.TrimSpace(string(out))
	}
	return filepath.Join(root, ".gfl.config.yml")
}

// IsGitRepository reports whether the current directory is inside a Git work tree.
func IsGitRepository() bool {
	out, err := exec.Command("git", "rev-parse", "--is-inside-work-tree").Output()
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// SetupPlan builds the human-readable list of operations setup will perform.
// Preview and execution share this list so they can never drift apart.
func SetupPlan(configPath, dev, prod, platform string) []string {
	ops := []string{
		fmt.Sprintf(str.GetPath("setup.op_config"), configPath, dev, prod),
		fmt.Sprintf(str.GetPath("setup.op_default"), dev),
		fmt.Sprintf(str.GetPath("setup.op_cmd"), "git config init.defaultBranch "+dev),
		fmt.Sprintf(str.GetPath("setup.op_cmd"), "git remote set-head origin "+dev),
	}
	switch platform {
	case "github":
		ops = append(ops, fmt.Sprintf(str.GetPath("setup.op_cmd"), "gh repo edit --default-branch "+dev))
	case "gitlab":
		ops = append(ops, fmt.Sprintf(str.GetPath("setup.op_cmd"), "glab api -X PUT projects/:id -f default_branch="+dev))
	}
	return ops
}

// UpdateYamlKeys updates existing top-level scalar keys in a YAML file, or
// appends them when missing. Comments and the formatting of unrelated lines
// are preserved. A missing file is created.
func UpdateYamlKeys(filename string, pairs []YamlKV) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		data = []byte{}
	}

	lines := strings.Split(string(data), "\n")
	seen := make(map[string]bool, len(pairs))

	for i, line := range lines {
		for _, pair := range pairs {
			pattern := regexp.MustCompile(`^` + regexp.QuoteMeta(pair.Key) + `\s*:.*$`)
			if pattern.MatchString(line) {
				lines[i] = fmt.Sprintf("%s: %s", pair.Key, pair.Value)
				seen[pair.Key] = true
			}
		}
	}

	missing := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		if !seen[pair.Key] {
			missing = append(missing, fmt.Sprintf("%s: %s", pair.Key, pair.Value))
		}
	}
	if len(missing) > 0 {
		for len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		lines = append(lines, missing...)
	}

	return os.WriteFile(filename, []byte(strings.Join(lines, "\n")+"\n"), 0644)
}

// SetDefaultBranch configures the given branch as the repository's default
// branch. Remote failures are non-fatal because they depend on credentials
// and platform permissions; local settings still take effect.
func SetDefaultBranch(branch string) error {
	if err := RunCommandWithArgs("git", []string{"config", "init.defaultBranch", branch}, str.GetPath("setup.setting_default_local")); err != nil {
		return err
	}

	if err := RunCommandWithArgs("git", []string{"remote", "set-head", "origin", branch}, str.GetPath("setup.setting_default_head")); err != nil {
		Warningf(str.GetPath("setup.set_default_head_warning"), err)
	}

	platform := GetPlatform()
	switch platform {
	case "github":
		if IsCommandAvailable("gh") {
			if err := RunCommandWithArgs("gh", []string{"repo", "edit", "--default-branch", branch}, str.GetPath("setup.setting_default_remote")); err != nil {
				Warningf(str.GetPath("setup.set_default_remote_warning"), err)
			}
		} else {
			Warning(str.GetPath("setup.gh_not_available"))
		}
	case "gitlab":
		if IsCommandAvailable("glab") {
			if err := RunCommandWithArgs("glab", []string{"api", "-X", "PUT", "projects/:id", "-f", "default_branch=" + branch}, str.GetPath("setup.setting_default_remote")); err != nil {
				Warningf(str.GetPath("setup.set_default_remote_warning"), err)
			}
		} else {
			Warning(str.GetPath("setup.glab_not_available"))
		}
	}

	return nil
}
