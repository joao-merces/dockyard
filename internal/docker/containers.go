package docker

import (
	"bytes"
	"context"
	"io"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/pkg/stdcopy"
)

type Container struct {
	ID     string
	Names  string
	Image  string
	State  string
	Status string
	Ports  string
}

func (s *Service) Containers(ctx context.Context, all bool) ([]Container, error) {
	list, err := s.cli.ContainerList(ctx, container.ListOptions{All: all})
	if err != nil {
		return nil, err
	}

	out := make([]Container, 0, len(list))
	for _, c := range list {
		name := ""
		if len(c.Names) > 0 {
			name = strings.TrimPrefix(c.Names[0], "/")
		}
		out = append(out, Container{
			ID:     shortID(c.ID),
			Names:  name,
			Image:  c.Image,
			State:  string(c.State),
			Status: c.Status,
			Ports:  formatPorts(c.Ports),
		})
	}
	return out, nil
}

func (s *Service) ContainerLogs(ctx context.Context, id string, tail string) (string, error) {
	info, err := s.cli.ContainerInspect(ctx, id)
	if err != nil {
		return "", err
	}

	reader, err := s.cli.ContainerLogs(ctx, id, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       tail,
	})
	if err != nil {
		return "", err
	}
	defer reader.Close()

	if info.Config != nil && info.Config.Tty {
		data, err := io.ReadAll(reader)
		return string(data), err
	}

	var out bytes.Buffer
	if _, err := stdcopy.StdCopy(&out, &out, reader); err != nil {
		return "", err
	}
	return out.String(), nil
}

func (s *Service) InspectContainer(ctx context.Context, id string) (string, error) {
	info, err := s.cli.ContainerInspect(ctx, id)
	if err != nil {
		return "", err
	}
	return prettyJSON(info)
}

func (s *Service) StartContainer(ctx context.Context, id string) error {
	return s.cli.ContainerStart(ctx, id, container.StartOptions{})
}

func (s *Service) StopContainer(ctx context.Context, id string) error {
	return s.cli.ContainerStop(ctx, id, container.StopOptions{})
}

func (s *Service) RestartContainer(ctx context.Context, id string) error {
	return s.cli.ContainerRestart(ctx, id, container.StopOptions{})
}

func (s *Service) RemoveContainer(ctx context.Context, id string) error {
	return s.cli.ContainerRemove(ctx, id, container.RemoveOptions{Force: true})
}

func humanTime(unix int64) string {
	return time.Unix(unix, 0).Format("2006-01-02 15:04")
}
