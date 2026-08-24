package docker

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ResolveSocket picks a Docker Engine socket that exists on this machine.
//
// Order: the configured path, DOCKER_HOST when it is a unix:// socket,
// the platform default, then Docker Desktop's per-user socket. If none of
// those exist, the configured path (or the platform default) is returned so
// callers can log it.
func ResolveSocket(configured string) string {
	home, _ := os.UserHomeDir()
	return resolveSocket(configured, os.Getenv("DOCKER_HOST"), home)
}

func resolveSocket(configured, dockerHost, home string) string {
	return firstExistingOr(socketCandidates(configured, dockerHost, home), configured)
}

func socketCandidates(configured, dockerHost, home string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, 4)
	add := func(path string) {
		if path == "" {
			return
		}
		if _, ok := seen[path]; ok {
			return
		}
		seen[path] = struct{}{}
		out = append(out, path)
	}

	add(configured)
	add(unixSocketFromDockerHost(dockerHost))
	add(DefaultSocket())
	add(dockerDesktopSocket(home))
	return out
}

func firstExistingOr(candidates []string, fallback string) string {
	for _, path := range candidates {
		if pathExists(path) {
			return path
		}
	}
	if fallback != "" {
		return fallback
	}
	return DefaultSocket()
}

func dockerDesktopSocket(home string) string {
	if runtime.GOOS == "windows" || home == "" {
		return ""
	}
	return filepath.Join(home, ".docker", "desktop", "docker.sock")
}

func unixSocketFromDockerHost(host string) string {
	const prefix = "unix://"
	if !strings.HasPrefix(host, prefix) {
		return ""
	}
	return strings.TrimPrefix(host, prefix)
}

func pathExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}
