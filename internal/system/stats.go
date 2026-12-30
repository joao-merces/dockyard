package system

import (
	"fmt"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/system"
)

type Stats struct {
	ServerVersion     string
	OperatingSystem   string
	Architecture      string
	Driver            string
	DockerRootDir     string
	Containers        int
	ContainersRunning int
	ContainersPaused  int
	ContainersStopped int
	Images            int
	Volumes           int
	LayersSize        string
	ImagesSize        string
	ContainersSize    string
	VolumesSize       string
	BuildCacheSize    string
}

func Collect(info system.Info, usage types.DiskUsage) Stats {
	var imagesSize, containersSize, volumesSize, buildCacheSize int64
	for _, v := range usage.Images {
		if v != nil {
			imagesSize += v.Size
		}
	}
	for _, v := range usage.Containers {
		if v != nil {
			containersSize += v.SizeRw
		}
	}
	for _, v := range usage.Volumes {
		if v != nil && v.UsageData != nil {
			volumesSize += v.UsageData.Size
		}
	}
	for _, v := range usage.BuildCache {
		if v != nil {
			buildCacheSize += v.Size
		}
	}

	return Stats{
		ServerVersion:     info.ServerVersion,
		OperatingSystem:   strings.TrimSpace(info.OperatingSystem + " " + info.Architecture),
		Architecture:      info.Architecture,
		Driver:            info.Driver,
		DockerRootDir:     info.DockerRootDir,
		Containers:        info.Containers,
		ContainersRunning: info.ContainersRunning,
		ContainersPaused:  info.ContainersPaused,
		ContainersStopped: info.ContainersStopped,
		Images:            info.Images,
		Volumes:           len(usage.Volumes),
		LayersSize:        humanSize(usage.LayersSize),
		ImagesSize:        humanSize(imagesSize),
		ContainersSize:    humanSize(containersSize),
		VolumesSize:       humanSize(volumesSize),
		BuildCacheSize:    humanSize(buildCacheSize),
	}
}

func Format(st Stats) string {
	return fmt.Sprintf(`Docker
  Version:           %s
  OS:                %s
  Storage driver:    %s
  Root dir:          %s

Containers
  Total:             %d
  Running:           %d
  Paused:            %d
  Stopped:           %d

Objects
  Images:            %d
  Volumes:           %d

Disk usage
  Images:            %s
  Containers (RW):   %s
  Volumes:           %s
  Build cache:       %s
  Layers total:      %s
`,
		st.ServerVersion, st.OperatingSystem, st.Driver, st.DockerRootDir,
		st.Containers, st.ContainersRunning, st.ContainersPaused, st.ContainersStopped,
		st.Images, st.Volumes,
		st.ImagesSize, st.ContainersSize, st.VolumesSize, st.BuildCacheSize, st.LayersSize,
	)
}

func humanSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit && exp < 4; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(size)/float64(div), "KMGTPE"[exp])
}
