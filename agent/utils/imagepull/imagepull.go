package imagepull

import (
	"sort"
	"strings"

	"github.com/1Panel-dev/1Panel/agent/app/model"
)

// Target describes the reference that should actually be sent to the docker
// daemon. The repository path, tag and digest of the original reference are
// always preserved; only the registry host is replaced when an accelerator
// applies.
type Target struct {
	Original    string
	PullName    string
	Repo        *model.ImageRepo
	Accelerated bool
}

// Changed reports whether PullName differs from the original reference.
func (t Target) Changed() bool {
	return t.PullName != t.Original
}

// Resolve matches an image reference against all configured registry records
// and applies the matching accelerator, if any.
func Resolve(imageName string, repos []model.ImageRepo) Target {
	return resolve(imageName, repos)
}

// ResolveWithRepo applies the accelerator of a single, explicitly selected
// registry record.
func ResolveWithRepo(imageName string, repo model.ImageRepo) Target {
	return resolve(imageName, []model.ImageRepo{repo})
}

func resolve(imageName string, repos []model.ImageRepo) Target {
	original := strings.TrimSpace(imageName)
	target := Target{Original: original, PullName: original}

	host, remainder := splitRef(original)
	if host == "" {
		return target
	}
	// The reference already points at a configured accelerator host, so it
	// must not be rewritten again.
	if isAcceleratorHost(host, repos) {
		return target
	}

	candidates := make([]model.ImageRepo, 0, len(repos))
	for i := range repos {
		if RepoHost(repos[i].DownloadUrl) == host {
			candidates = append(candidates, repos[i])
		}
	}
	if len(candidates) == 0 {
		return target
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].ID < candidates[j].ID
	})

	// Prefer a record that actually configures an accelerator; when several do,
	// the one with the smallest id wins. If none configures one, keep the
	// original reference untouched (no cross-registry fallback).
	var selected *model.ImageRepo
	for i := range candidates {
		if AccelerationHost(candidates[i].AccelerateUrl) != "" {
			selected = &candidates[i]
			break
		}
	}
	if selected == nil {
		selected = &candidates[0]
		target.Repo = selected
		return target
	}

	accelerator := AccelerationHost(selected.AccelerateUrl)
	if accelerator == "" || accelerator == host {
		target.Repo = selected
		return target
	}

	if host == "docker.io" && !strings.Contains(remainder, "/") {
		remainder = "library/" + remainder
	}
	target.PullName = accelerator + "/" + remainder
	target.Accelerated = true
	return target
}

// RepoHost extracts the registry host from a repository download URL.
func RepoHost(downloadUrl string) string {
	url := trimScheme(downloadUrl)
	if url == "" {
		return ""
	}
	if index := strings.Index(url, "/"); index >= 0 {
		url = url[:index]
	}
	return strings.ToLower(url)
}

// AccelerationHost returns the first non-empty line of the accelerator
// configuration, normalized to a registry host.
func AccelerationHost(accelerateUrl string) string {
	for _, line := range strings.Split(accelerateUrl, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return RepoHost(line)
		}
	}
	return ""
}

// splitRef splits an image reference into its registry host and the remaining
// repository path (tag or digest included). A reference without an explicit
// registry is treated as Docker Hub.
func splitRef(imageName string) (string, string) {
	first, rest, found := strings.Cut(imageName, "/")
	if found && looksLikeRegistry(first) {
		return strings.ToLower(first), rest
	}
	return "docker.io", imageName
}

func looksLikeRegistry(value string) bool {
	return strings.Contains(value, ".") || strings.Contains(value, ":") || strings.EqualFold(value, "localhost")
}

func isAcceleratorHost(host string, repos []model.ImageRepo) bool {
	for i := range repos {
		if AccelerationHost(repos[i].AccelerateUrl) == host {
			return true
		}
	}
	return false
}

func trimScheme(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "https://")
	value = strings.TrimPrefix(value, "http://")
	return strings.TrimSuffix(value, "/")
}
