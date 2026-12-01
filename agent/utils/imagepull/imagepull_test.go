package imagepull

import (
	"testing"

	"github.com/1Panel-dev/1Panel/agent/app/model"
)

func repoWith(id uint, downloadUrl, accelerateUrl string) model.ImageRepo {
	return model.ImageRepo{
		BaseModel:     model.BaseModel{ID: id},
		DownloadUrl:   downloadUrl,
		AccelerateUrl: accelerateUrl,
	}
}

func TestResolveRegistries(t *testing.T) {
	repos := []model.ImageRepo{
		repoWith(1, "docker.io", "docker.1ms.run"),
		repoWith(2, "https://ghcr.io/", "https://ghcr.nju.edu.cn/"),
	}

	cases := []struct {
		name  string
		image string
		want  string
		accel bool
	}{
		{name: "docker hub single segment", image: "nginx:latest", want: "docker.1ms.run/library/nginx:latest", accel: true},
		{name: "docker hub two segments", image: "wjecee/cctv-1080:latest", want: "docker.1ms.run/wjecee/cctv-1080:latest", accel: true},
		{name: "docker hub explicit host", image: "docker.io/nginx:latest", want: "docker.1ms.run/library/nginx:latest", accel: true},
		{name: "other registry host", image: "ghcr.io/fanling1970/1panel:arm64", want: "ghcr.nju.edu.cn/fanling1970/1panel:arm64", accel: true},
		{name: "digest preserved", image: "ghcr.io/fanling1970/1panel@sha256:abcdef", want: "ghcr.nju.edu.cn/fanling1970/1panel@sha256:abcdef", accel: true},
		{name: "already accelerated", image: "docker.1ms.run/library/nginx:latest", want: "docker.1ms.run/library/nginx:latest"},
		{name: "unknown registry", image: "example.com/foo/bar:1.0", want: "example.com/foo/bar:1.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := Resolve(tc.image, repos)
			if target.PullName != tc.want {
				t.Fatalf("Resolve(%q) pull name = %q, want %q", tc.image, target.PullName, tc.want)
			}
			if target.Accelerated != tc.accel {
				t.Fatalf("Resolve(%q) accelerated = %v, want %v", tc.image, target.Accelerated, tc.accel)
			}
		})
	}
}

func TestResolveKeepsOriginalWhenAcceleratorEmpty(t *testing.T) {
	repos := []model.ImageRepo{repoWith(1, "docker.io", ""), repoWith(2, "ghcr.io", "")}
	target := Resolve("nginx:latest", repos)
	if target.PullName != "nginx:latest" || target.Accelerated {
		t.Fatalf("expected untouched reference, got %q (accelerated=%v)", target.PullName, target.Accelerated)
	}
	if target.Repo == nil || target.Repo.ID != 1 {
		t.Fatalf("expected matched record id 1, got %#v", target.Repo)
	}
}

func TestResolvePrefersAcceleratorRecordAndSmallestID(t *testing.T) {
	repos := []model.ImageRepo{
		repoWith(5, "docker.io", ""),
		repoWith(3, "docker.io", "mirror-a.example.com"),
		repoWith(4, "docker.io", "mirror-b.example.com"),
	}
	target := Resolve("nginx", repos)
	if target.PullName != "mirror-a.example.com/library/nginx" {
		t.Fatalf("pull name = %q, want mirror-a.example.com/library/nginx", target.PullName)
	}
	if target.Repo != nil {
		t.Fatalf("accelerated target should not carry auth record, got %#v", target.Repo)
	}
}

func TestResolveWithRepoRespectsSelectedRegistry(t *testing.T) {
	selected := repoWith(1, "ghcr.io", "ghcr.nju.edu.cn")
	target := ResolveWithRepo("ghcr.io/fanling1970/1panel:arm64", selected)
	if target.PullName != "ghcr.nju.edu.cn/fanling1970/1panel:arm64" || !target.Accelerated {
		t.Fatalf("unexpected target: %#v", target)
	}

	other := ResolveWithRepo("docker.io/library/nginx:latest", selected)
	if other.Changed() || other.Repo != nil {
		t.Fatalf("cross-registry reference must stay untouched, got %#v", other)
	}
}
