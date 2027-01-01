package config

import (
	"errors"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
)

// TestMain runs the tests as an ordinary user, whoever runs them: a root
// worker needs PERFGO_SANDBOX_USER.
func TestMain(m *testing.M) {
	geteuid = func() int { return 1000 }
	os.Exit(m.Run())
}

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadWorkerDefaults(t *testing.T) {
	w, err := LoadWorker(env(map[string]string{"DATABASE_URL": "postgres://db/perfgo"}))
	if err != nil {
		t.Fatal(err)
	}
	if w.Workers != 1 || w.Image != "golang:1.27.5" || w.MemoryMB != 2048 || w.Pids != 512 ||
		w.Timeout != 30*time.Minute || w.Grace != 30*time.Second || w.LogLevel != slog.LevelInfo || w.LogFormat != "text" || w.PublicURL != "" ||
		w.AdminAddr != "localhost:6061" {
		t.Errorf("defaults = %+v", w)
	}
	if got := w.RepoURL("malo-42", "perfgo"); got != "https://github.com/malo-42/perfgo.git" {
		t.Errorf("RepoURL = %q", got)
	}
	if w.ID == "" || !strings.HasSuffix(w.WorkDir, "perfgo-work") || !strings.HasSuffix(w.CacheDir, "perfgo") {
		t.Errorf("ID %q, WorkDir %q, CacheDir %q", w.ID, w.WorkDir, w.CacheDir)
	}
}

func TestLoadWorkerLegacyEnvironment(t *testing.T) {
	w, err := LoadWorker(env(map[string]string{
		"DATABASE_URL": "postgres://db/perfgo", "BENCHWATCH_WORKERS": "3",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if w.Workers != 3 {
		t.Fatalf("legacy workers = %d, want 3", w.Workers)
	}

	w, err = LoadWorker(env(map[string]string{
		"DATABASE_URL": "postgres://db/perfgo", "BENCHWATCH_WORKERS": "3", "PERFGO_WORKERS": "2",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if w.Workers != 2 {
		t.Fatalf("new variable did not take precedence: workers = %d, want 2", w.Workers)
	}
}

func TestLoadWorkerValues(t *testing.T) {
	w, err := LoadWorker(env(map[string]string{
		"DATABASE_URL": "postgres://db/perfgo", "PERFGO_WORKER_ID": "bench-1", "PERFGO_WORKERS": "2",
		"PERFGO_WORK_DIR": "/srv/work/", "PERFGO_SANDBOX_CPUSET": "2-3", "PERFGO_JOB_TIMEOUT": "1h",
		"PERFGO_LOG_LEVEL": "debug", "PERFGO_LOG_FORMAT": "json", "PERFGO_PUBLIC_URL": "https://bench.example.com/",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if w.ID != "bench-1" || w.Workers != 2 || w.WorkDir != "/srv/work" || w.CPUSet != "2-3" ||
		w.Timeout != time.Hour || w.LogLevel != slog.LevelDebug || w.LogFormat != "json" || w.PublicURL != "https://bench.example.com" {
		t.Errorf("values = %+v", w)
	}
}

func TestLoadWorkerInvalid(t *testing.T) {
	_, err := LoadWorker(env(map[string]string{
		"PERFGO_WORKERS": "0", "PERFGO_WORK_DIR": "work", "PERFGO_JOB_TIMEOUT": "soon",
		"PERFGO_SANDBOX_MEMORY_MB": "lots", "PERFGO_LOG_LEVEL": "loud", "PERFGO_LOG_FORMAT": "xml",
		"PERFGO_GIT_URL": "https://example.com/repo.git", "PERFGO_PUBLIC_URL": "bench.example.com",
	}))
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
	for _, name := range []string{"DATABASE_URL", "PERFGO_WORKERS", "PERFGO_WORK_DIR", "PERFGO_JOB_TIMEOUT",
		"PERFGO_SANDBOX_MEMORY_MB", "PERFGO_LOG_LEVEL", "PERFGO_LOG_FORMAT", "PERFGO_GIT_URL", "PERFGO_PUBLIC_URL"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("the error does not report %s:\n%v", name, err)
		}
	}
}

func TestLoadAPI(t *testing.T) {
	a, err := LoadAPI(env(map[string]string{"DATABASE_URL": "postgres://db/perfgo"}))
	if err != nil {
		t.Fatal(err)
	}
	if a.Addr != ":8080" || a.PublicURL != "http://localhost:8080" || a.SessionTTL != 720*time.Hour ||
		a.RateLimit != 20 || a.RateBurst != 40 || a.TrustProxy || a.Grace != 30*time.Second || a.SecureCookies() ||
		a.AdminAddr != "localhost:6060" {
		t.Errorf("defaults = %+v", a)
	}

	a, err = LoadAPI(env(map[string]string{
		"DATABASE_URL": "postgres://db/perfgo", "PERFGO_ADDR": "127.0.0.1:9000",
		"PERFGO_PUBLIC_URL": "https://bench.example.com/", "PERFGO_SESSION_TTL": "24h",
		"PERFGO_RATE_LIMIT": "2.5", "PERFGO_RATE_BURST": "5", "PERFGO_TRUST_PROXY": "true",
		"PERFGO_ADMIN_ADDR": ":6060",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if a.Addr != "127.0.0.1:9000" || a.PublicURL != "https://bench.example.com" || a.SessionTTL != 24*time.Hour ||
		a.RateLimit != 2.5 || a.RateBurst != 5 || !a.TrustProxy || !a.SecureCookies() || a.AdminAddr != ":6060" {
		t.Errorf("values = %+v", a)
	}
}

func TestLoadAPIInvalid(t *testing.T) {
	_, err := LoadAPI(env(map[string]string{
		"PERFGO_PUBLIC_URL": "https://bench.example.com/app", "PERFGO_SESSION_TTL": "10m",
		"PERFGO_RATE_LIMIT": "0", "PERFGO_RATE_BURST": "many", "PERFGO_TRUST_PROXY": "maybe",
	}))
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
	for _, name := range []string{"DATABASE_URL", "PERFGO_PUBLIC_URL", "PERFGO_SESSION_TTL",
		"PERFGO_RATE_LIMIT", "PERFGO_RATE_BURST", "PERFGO_TRUST_PROXY"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("the error does not report %s:\n%v", name, err)
		}
	}
	for _, u := range []string{"ftp://x", "localhost:8080", "https://", "https://u:p@x"} {
		if _, err := LoadAPI(env(map[string]string{"DATABASE_URL": "x", "PERFGO_PUBLIC_URL": u})); err == nil {
			t.Errorf("PERFGO_PUBLIC_URL=%q accepted", u)
		}
	}
}

func TestAdminAddr(t *testing.T) {
	for _, tt := range []struct {
		value, want string
		ok          bool
	}{
		{"off", "", true},
		{":6060", ":6060", true},
		{"0.0.0.0:9100", "0.0.0.0:9100", true},
		{"[::1]:6060", "[::1]:6060", true},
		{"127.0.0.1:0", "127.0.0.1:0", true},
		{"6060", "", false},
		{"localhost:http", "", false},
		{"localhost:70000", "", false},
		{":8080", "", false}, // the address of the API itself
	} {
		a, err := LoadAPI(env(map[string]string{"DATABASE_URL": "x", "PERFGO_ADMIN_ADDR": tt.value}))
		switch {
		case tt.ok && (err != nil || a.AdminAddr != tt.want):
			t.Errorf("PERFGO_ADMIN_ADDR=%q: %q, %v; want %q", tt.value, a.AdminAddr, err, tt.want)
		case !tt.ok && (!errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "PERFGO_ADMIN_ADDR")):
			t.Errorf("PERFGO_ADMIN_ADDR=%q: err = %v, want it refused", tt.value, err)
		}
	}
	if _, err := LoadAPI(env(map[string]string{"DATABASE_URL": "x", "PERFGO_ADDR": "127.0.0.1:0", "PERFGO_ADMIN_ADDR": "127.0.0.1:0"})); err != nil {
		t.Errorf("two free ports refused: %v", err)
	}
	w, err := LoadWorker(env(map[string]string{"DATABASE_URL": "x", "PERFGO_ADMIN_ADDR": "off"}))
	if err != nil || w.AdminAddr != "" {
		t.Errorf("worker with the admin server off: %q, %v", w.AdminAddr, err)
	}
}

func TestSandboxUser(t *testing.T) {
	load := func(user string) (Worker, error) {
		return LoadWorker(env(map[string]string{"DATABASE_URL": "x", "PERFGO_SANDBOX_USER": user}))
	}
	for _, user := range []string{"", "65532:65532", "1000:0", "10001:10001"} {
		if w, err := load(user); err != nil || w.SandboxUser != user {
			t.Errorf("PERFGO_SANDBOX_USER=%q: %q, %v", user, w.SandboxUser, err)
		}
	}
	for _, user := range []string{"0:0", "00:1000", "nobody", "1000", "1000:", "-5:5", "99999999999:1"} {
		if _, err := load(user); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "PERFGO_SANDBOX_USER") {
			t.Errorf("PERFGO_SANDBOX_USER=%q: err = %v, want it refused", user, err)
		}
	}

	// A worker that runs as root must name another user.
	geteuid = func() int { return 0 }
	defer func() { geteuid = func() int { return 1000 } }()
	if _, err := load(""); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "PERFGO_SANDBOX_USER is required when the worker runs as root") {
		t.Errorf("root without a sandbox user: err = %v", err)
	}
	if w, err := load("65532:65532"); err != nil || w.SandboxUser != "65532:65532" {
		t.Errorf("root with a sandbox user: %q, %v", w.SandboxUser, err)
	}
}
