package configs

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	DockerHost      string
	RefreshInterval time.Duration
	AllContainers   bool
}

func Load() Config {
	interval := 5 * time.Second
	if raw := os.Getenv("DOCKYARD_REFRESH"); raw != "" {
		if seconds, err := strconv.Atoi(raw); err == nil && seconds > 0 {
			interval = time.Duration(seconds) * time.Second
		}
	}

	return Config{
		DockerHost:      os.Getenv("DOCKER_HOST"),
		RefreshInterval: interval,
		AllContainers:   os.Getenv("DOCKYARD_ALL") != "0",
	}
}
