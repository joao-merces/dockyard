package docker

import (
	"context"
	"strings"

	"github.com/docker/docker/api/types/image"
)

type Image struct {
	ID      string
	RepoTag string
	Size    string
	Created string
}

func (s *Service) Images(ctx context.Context) ([]Image, error) {
	list, err := s.cli.ImageList(ctx, image.ListOptions{})
	if err != nil {
		return nil, err
	}

	out := make([]Image, 0, len(list))
	for _, img := range list {
		tag := "<none>:<none>"
		if len(img.RepoTags) > 0 {
			tag = strings.Join(img.RepoTags, ", ")
		}
		out = append(out, Image{
			ID:      shortID(img.ID),
			RepoTag: tag,
			Size:    humanSize(img.Size),
			Created: humanTime(img.Created),
		})
	}
	return out, nil
}

func (s *Service) InspectImage(ctx context.Context, id string) (string, error) {
	info, err := s.cli.ImageInspect(ctx, id)
	if err != nil {
		return "", err
	}
	return prettyJSON(info)
}

func (s *Service) RemoveImage(ctx context.Context, id string) error {
	_, err := s.cli.ImageRemove(ctx, id, image.RemoveOptions{Force: true})
	return err
}
