package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/1Panel-dev/1Panel/agent/global"
	"github.com/1Panel-dev/1Panel/agent/utils/docker"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

func (u *SettingService) LoadHostDataDir() dto.HostDataDirInfo {
	item := dto.HostDataDirInfo{
		DataDir:     global.Dir.DataDir,
		HostDataDir: global.Dir.DataDir,
	}
	hostDir, source := detectHostDataDir()
	if hostDir != "" {
		item.HostDataDir = hostDir
		item.Detected = true
		item.Source = source
	}
	return item
}

func detectHostDataDir() (string, string) {
	if hostDir := strings.TrimSpace(os.Getenv("PANEL_HOST_DATA_DIR")); hostDir != "" {
		return filepath.Clean(hostDir), "env"
	}
	if hostDir := hostDirFromOwnContainer(); hostDir != "" {
		return hostDir, "docker-self"
	}
	if hostDir := hostDirFromContainers(); hostDir != "" {
		return hostDir, "docker-list"
	}
	if hostDir := hostDirFromMountInfo(); hostDir != "" {
		return hostDir, "mountinfo"
	}
	return "", ""
}

func hostDirFromOwnContainer() string {
	name := strings.TrimSpace(os.Getenv("HOSTNAME"))
	if name == "" {
		name, _ = os.Hostname()
	}
	if name == "" {
		return ""
	}
	return withDockerClient(func(ctx context.Context, cli *client.Client) string {
		info, err := cli.ContainerInspect(ctx, name)
		if err != nil {
			return ""
		}
		return matchHostDataDirMount(info.Mounts)
	})
}

func hostDirFromContainers() string {
	return withDockerClient(func(ctx context.Context, cli *client.Client) string {
		list, err := cli.ContainerList(ctx, container.ListOptions{All: true})
		if err != nil {
			return ""
		}
		for _, item := range list {
			if hostDir := matchHostDataDirMount(item.Mounts); hostDir != "" {
				return hostDir
			}
		}
		return ""
	})
}

// withDockerClient tries the configured socket first and then the socket bind
// mounted into the container, which is the only reachable one when the panel
// process runs inside a chroot without the host root.
func withDockerClient(load func(context.Context, *client.Client) string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cli, err := docker.NewDockerClient()
	if err == nil {
		result := load(ctx, cli)
		_ = cli.Close()
		if result != "" {
			return result
		}
	}
	alt, err := client.NewClientWithOpts(
		client.WithHost("unix:///ahost/var/run/docker.sock"),
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return ""
	}
	defer alt.Close()
	return load(ctx, alt)
}

func matchHostDataDirMount(mounts []container.MountPoint) string {
	for _, item := range mounts {
		if item.Source == "" {
			continue
		}
		if filepath.Clean(item.Destination) == filepath.Clean(global.Dir.DataDir) {
			return filepath.Clean(item.Source)
		}
	}
	return ""
}

// hostDirFromMountInfo is the fallback for environments where the Docker API is
// unreachable. It reads the mount table written inside the new root and uses the
// bind mount root as the host visible path when it points to a real directory.
func hostDirFromMountInfo() string {
	for _, file := range []string{"/ahost/proc/self/mountinfo", "/proc/self/mountinfo", "/hostfs/proc/self/mountinfo"} {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 5 || filepath.Clean(fields[4]) != filepath.Clean(global.Dir.DataDir) {
				continue
			}
			root := fields[3]
			if root == "" || root == "/" {
				continue
			}
			if _, err := os.Stat(root); err == nil {
				return filepath.Clean(root)
			}
		}
	}
	return ""
}
