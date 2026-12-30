package docker

import (
	"context"

	"github.com/docker/docker/api/types/volume"
)

type Volume struct {
	Name       string
	Driver     string
	Scope      string
	Size       string
	Mountpoint string
	Created    string
}

func (s *Service) Volumes(ctx context.Context) ([]Volume, error) {
	list, err := s.cli.VolumeList(ctx, volume.ListOptions{})
	if err != nil {
		return nil, err
	}

	out := make([]Volume, 0, len(list.Volumes))
	for _, v := range list.Volumes {
		if v == nil {
			continue
		}
		size := "-"
		if v.UsageData != nil {
			size = humanSize(v.UsageData.Size)
		}
		out = append(out, Volume{
			Name:       v.Name,
			Driver:     v.Driver,
			Scope:      v.Scope,
			Size:       size,
			Mountpoint: v.Mountpoint,
			Created:    v.CreatedAt,
		})
	}
	return out, nil
}

func (s *Service) InspectVolume(ctx context.Context, name string) (string, error) {
	info, err := s.cli.VolumeInspect(ctx, name)
	if err != nil {
		return "", err
	}
	return prettyJSON(info)
}

func (s *Service) RemoveVolume(ctx context.Context, name string) error {
	return s.cli.VolumeRemove(ctx, name, true)
}
