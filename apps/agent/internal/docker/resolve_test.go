package docker

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestSocketCandidatesOrder(t *testing.T) {
	t.Parallel()

	got := socketCandidates("/explicit.sock", "unix:///from-env.sock", "/home/dev")

	want := []string{"/explicit.sock", "/from-env.sock"}
	if runtime.GOOS == "windows" {
		want = append(want, `\\.\pipe\docker_engine`)
	} else {
		want = append(want, "/var/run/docker.sock", "/home/dev/.docker/desktop/docker.sock")
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("socketCandidates() = %#v, want %#v", got, want)
	}
}

func TestSocketCandidatesDedupesAndIgnoresTCPHost(t *testing.T) {
	t.Parallel()

	got := socketCandidates("/var/run/docker.sock", "tcp://127.0.0.1:2375", "")
	if got[0] != "/var/run/docker.sock" && got[0] != `\\.\pipe\docker_engine` {
		t.Fatalf("first candidate = %q", got[0])
	}
	for _, path := range got {
		if path == "tcp://127.0.0.1:2375" {
			t.Fatal("tcp DOCKER_HOST must not be treated as a socket path")
		}
	}
}

func TestFirstExistingOr(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.sock")
	present := filepath.Join(dir, "present.sock")
	if err := os.WriteFile(present, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if got := firstExistingOr([]string{missing, present}, missing); got != present {
		t.Fatalf("firstExistingOr() = %q, want %q", got, present)
	}
	if got := firstExistingOr([]string{missing}, missing); got != missing {
		t.Fatalf("firstExistingOr() fallback = %q, want %q", got, missing)
	}
}

func TestUnixSocketFromDockerHost(t *testing.T) {
	t.Parallel()

	if got := unixSocketFromDockerHost("unix:///var/run/docker.sock"); got != "/var/run/docker.sock" {
		t.Fatalf("unix:// path = %q", got)
	}
	if got := unixSocketFromDockerHost("tcp://127.0.0.1:2375"); got != "" {
		t.Fatalf("tcp host = %q, want empty", got)
	}
	if got := unixSocketFromDockerHost(""); got != "" {
		t.Fatalf("empty host = %q, want empty", got)
	}
}

func TestResolveSocketPrefersConfiguredWhenPresent(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	configured := filepath.Join(dir, "custom.sock")
	if err := os.WriteFile(configured, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	desktopDir := filepath.Join(dir, ".docker", "desktop")
	if err := os.MkdirAll(desktopDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(desktopDir, "docker.sock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	got := resolveSocket(configured, "", dir)
	if got != configured {
		t.Fatalf("resolveSocket() = %q, want configured %q", got, configured)
	}
}

func TestResolveSocketFallsBackToDesktop(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Docker Desktop unix socket is not used on Windows")
	}

	if pathExists(DefaultSocket()) {
		t.Skip("platform default socket exists; desktop is not the next candidate")
	}

	dir := t.TempDir()
	desktop := filepath.Join(dir, ".docker", "desktop", "docker.sock")
	if err := os.MkdirAll(filepath.Dir(desktop), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(desktop, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	configured := filepath.Join(dir, "missing.sock")
	got := resolveSocket(configured, "", dir)
	if got != desktop {
		t.Fatalf("resolveSocket() = %q, want desktop %q", got, desktop)
	}
}
