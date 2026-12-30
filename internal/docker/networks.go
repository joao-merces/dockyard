package docker

import (
	"context"
	"strings"

	"github.com/docker/docker/api/types/network"
)

type Network struct {
	ID      string
	Name    string
	Driver  string
	Scope   string
	Subnets string
}

func (s *Service) Networks(ctx context.Context) ([]Network, error) {
	list, err := s.cli.NetworkList(ctx, network.ListOptions{})
	if err != nil {
		return nil, err
	}

	out := make([]Network, 0, len(list))
	for _, n := range list {
		subnets := make([]string, 0, len(n.IPAM.Config))
		for _, cfg := range n.IPAM.Config {
			if cfg.Subnet != "" {
				subnets = append(subnets, cfg.Subnet)
			}
		}
		out = append(out, Network{
			ID:      shortID(n.ID),
			Name:    n.Name,
			Driver:  n.Driver,
			Scope:   n.Scope,
			Subnets: strings.Join(subnets, ", "),
		})
	}
	return out, nil
}

func (s *Service) InspectNetwork(ctx context.Context, id string) (string, error) {
	info, err := s.cli.NetworkInspect(ctx, id, network.InspectOptions{})
	if err != nil {
		return "", err
	}
	return prettyJSON(info)
}

func (s *Service) RemoveNetwork(ctx context.Context, id string) error {
	return s.cli.NetworkRemove(ctx, id)
}
