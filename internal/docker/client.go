package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/system"
	"github.com/docker/docker/client"
)

type Service struct {
	cli *client.Client
}

func New() (*Service, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &Service{cli: cli}, nil
}

func (s *Service) Close() error {
	return s.cli.Close()
}

func (s *Service) Ping(ctx context.Context) error {
	_, err := s.cli.Ping(ctx)
	return err
}

func (s *Service) Info(ctx context.Context) (system.Info, error) {
	return s.cli.Info(ctx)
}

func (s *Service) DiskUsage(ctx context.Context) (types.DiskUsage, error) {
	return s.cli.DiskUsage(ctx, types.DiskUsageOptions{})
}

func prettyJSON(v any) (string, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func shortID(id string) string {
	id = strings.TrimPrefix(id, "sha256:")
	if len(id) > 12 {
		return id[:12]
	}
	return id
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

func formatPorts(ports []container.Port) string {
	parts := make([]string, 0, len(ports))
	for _, p := range ports {
		host := ""
		if p.PublicPort != 0 {
			if p.IP != "" {
				host = p.IP + ":"
			}
			host += fmt.Sprintf("%d", p.PublicPort) + "->"
		}
		parts = append(parts, fmt.Sprintf("%s%d/%s", host, p.PrivatePort, p.Type))
	}
	return strings.Join(parts, ", ")
}
