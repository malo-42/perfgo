package config

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ErrInvalid reports a configuration that cannot be used. It is wrapped
// with the name of the variable and the reason, once per problem.
var ErrInvalid = errors.New("config: invalid configuration")

// Common is the configuration shared by the API and the worker.
type Common struct {
	DatabaseURL string     // DATABASE_URL, required: postgres://user:password@host:5432/name
	LogLevel    slog.Level // PERFGO_LOG_LEVEL: debug, info, warn or error; default info
	LogFormat   string     // PERFGO_LOG_FORMAT: text or json; default text
	// PERFGO_ADMIN_ADDR: the address of the admin server (metrics,
	// profiles, health checks), host:port, or off; default localhost:6060
	// for the API, localhost:6061 for the worker. Empty when off.
	AdminAddr string
}

// Logger returns a structured logger that writes to w with the level and
// the format of the configuration.
func (c Common) Logger(w io.Writer) *slog.Logger {
	opts := &slog.HandlerOptions{Level: c.LogLevel}
	if c.LogFormat == "json" {
		return slog.New(slog.NewJSONHandler(w, opts))
	}
	return slog.New(slog.NewTextHandler(w, opts))
}

// Worker is the configuration of cmd/worker.
type Worker struct {
	Common
	ID       string        // PERFGO_WORKER_ID: unique among running workers; default <hostname>-<pid>
	Workers  int           // PERFGO_WORKERS: jobs run at the same time, 1 to 64; default 1, for stable measurements
	WorkDir  string        // PERFGO_WORK_DIR: absolute directory of the job checkouts; default <temp dir>/perfgo-work
	CacheDir string        // PERFGO_CACHE_DIR: absolute directory of the Go module and build caches; default <user cache dir>/perfgo
	GitURL   string        // PERFGO_GIT_URL: where to fetch a repository, with {owner} and {name}; default https://github.com/{owner}/{name}.git
	Image    string        // PERFGO_SANDBOX_IMAGE: the image of the containers; default golang:1.27.5
	CPUSet   string        // PERFGO_SANDBOX_CPUSET: CPUs of the containers, like 2-3; default all
	MemoryMB int64         // PERFGO_SANDBOX_MEMORY_MB: memory of a container in MiB, swap included; default 2048
	Pids     int64         // PERFGO_SANDBOX_PIDS: processes of a container; default 512
	Timeout  time.Duration // PERFGO_JOB_TIMEOUT: maximum duration of a job; default 30m
	Grace    time.Duration // PERFGO_SHUTDOWN_GRACE: time given to running jobs on SIGTERM; default 30s
	GitHub   GitHub        // the GitHub App: check runs, comments, private repositories
	// PERFGO_PUBLIC_URL: the origin of the API, like https://bench.example.com;
	// check runs and comments link to their run on the dashboard. Default none: no links.
	PublicURL string
	// PERFGO_SANDBOX_USER: uid:gid that runs the commands of the
	// containers, never root, like 65532:65532. Default: the user of the
	// worker, which must then not be root itself. The worker gives its job
	// and cache directories to this user, which needs root.
	SandboxUser string
}

// LoadWorker reads the configuration of the worker with getenv (os.Getenv
// in main, a map in tests). An empty variable takes its default. Every
// problem is reported, joined, each one wrapping ErrInvalid.
func LoadWorker(getenv func(string) string) (Worker, error) {
	r := reader{getenv: getenv}
	hostname, _ := os.Hostname() // only a default: "" is replaced below
	if hostname == "" {
		hostname = "worker"
	}
	cache, _ := os.UserCacheDir()
	if cache == "" {
		cache = os.TempDir()
	}
	w := Worker{
		Common:   r.common(),
		ID:       r.str("PERFGO_WORKER_ID", fmt.Sprintf("%s-%d", hostname, os.Getpid())),
		Workers:  int(r.integer("PERFGO_WORKERS", 1, 1, 64)),
		WorkDir:  r.dir("PERFGO_WORK_DIR", filepath.Join(os.TempDir(), "perfgo-work")),
		CacheDir: r.dir("PERFGO_CACHE_DIR", filepath.Join(cache, "perfgo")),
		GitURL:   r.str("PERFGO_GIT_URL", "https://github.com/{owner}/{name}.git"),
		Image:    r.str("PERFGO_SANDBOX_IMAGE", "golang:1.27.5"),
		CPUSet:   r.str("PERFGO_SANDBOX_CPUSET", ""),
		MemoryMB: r.integer("PERFGO_SANDBOX_MEMORY_MB", 2048, 64, 1<<20),
		Pids:     r.integer("PERFGO_SANDBOX_PIDS", 512, 16, 1<<16),
		Timeout:  r.duration("PERFGO_JOB_TIMEOUT", 30*time.Minute),
		Grace:    r.duration("PERFGO_SHUTDOWN_GRACE", 30*time.Second),
		GitHub:   r.github(false),
	}
	w.AdminAddr = r.adminAddr("localhost:6061")
	w.SandboxUser = r.sandboxUser()
	w.PublicURL = r.publicURL("")
	if !strings.Contains(w.GitURL, "{owner}") || !strings.Contains(w.GitURL, "{name}") {
		r.bad("PERFGO_GIT_URL", "must contain {owner} and {name}, not %q", w.GitURL)
	}
	return w, errors.Join(r.errs...)
}

// RepoURL returns the Git URL of the repository owner/name.
func (w Worker) RepoURL(owner, name string) string {
	return strings.NewReplacer("{owner}", owner, "{name}", name).Replace(w.GitURL)
}

// reader reads variables and collects the problems.
type reader struct {
	getenv func(string) string
	errs   []error
}

func (r *reader) bad(name, format string, args ...any) {
	r.errs = append(r.errs, fmt.Errorf("%w: %s %s", ErrInvalid, name, fmt.Sprintf(format, args...)))
}

func (r *reader) common() Common {
	c := Common{
		DatabaseURL: r.value("DATABASE_URL"),
		LogFormat:   r.str("PERFGO_LOG_FORMAT", "text"),
	}
	if c.DatabaseURL == "" {
		r.bad("DATABASE_URL", "is required")
	}
	if c.LogFormat != "text" && c.LogFormat != "json" {
		r.bad("PERFGO_LOG_FORMAT", "must be text or json, not %q", c.LogFormat)
	}
	if level := r.value("PERFGO_LOG_LEVEL"); level != "" {
		if err := c.LogLevel.UnmarshalText([]byte(level)); err != nil {
			r.bad("PERFGO_LOG_LEVEL", "must be debug, info, warn or error, not %q", level)
		}
	}
	return c
}

// geteuid is os.Geteuid, replaced by the tests.
var geteuid = os.Geteuid

// sandboxUser reads PERFGO_SANDBOX_USER: the untrusted code of the
// containers never runs as root.
func (r *reader) sandboxUser() string {
	v := r.str("PERFGO_SANDBOX_USER", "")
	u, g, ok := strings.Cut(v, ":")
	switch {
	case v == "" && geteuid() == 0:
		r.bad("PERFGO_SANDBOX_USER", "is required when the worker runs as root: the containers must not run as root; set an unprivileged uid:gid like 65532:65532")
	case v == "":
	case !ok || !isID(u) || !isID(g):
		r.bad("PERFGO_SANDBOX_USER", "must be uid:gid with numbers, like 65532:65532, not %q", v)
	case strings.TrimLeft(u, "0") == "":
		r.bad("PERFGO_SANDBOX_USER", "must not be root (uid 0), %q", v)
	}
	return v
}

// isID reports whether s is a user or group ID: 0 to 2^31-1.
func isID(s string) bool {
	if s == "" || strings.TrimLeft(s, "0123456789") != "" {
		return false
	}
	_, err := strconv.ParseInt(s, 10, 32)
	return err == nil
}

// adminAddr reads PERFGO_ADMIN_ADDR: host:port, or off, which gives
// "".
func (r *reader) adminAddr(def string) string {
	v := r.str("PERFGO_ADMIN_ADDR", def)
	if v == "off" {
		return ""
	}
	if _, port, err := net.SplitHostPort(v); err != nil || !validPort(port) {
		r.bad("PERFGO_ADMIN_ADDR", "must be host:port, like localhost:6060, or off, not %q", v)
	}
	return v
}

// validPort reports whether port is a port number, 0 to 65535.
func validPort(port string) bool {
	_, err := strconv.ParseUint(port, 10, 16)
	return err == nil
}

// value returns the new PERFGO_* variable, falling back to its BENCHWATCH_*
// name during upgrades. A non-empty new variable wins.
func (r *reader) value(name string) string {
	if value := r.getenv(name); value != "" {
		return value
	}
	if suffix, ok := strings.CutPrefix(name, "PERFGO_"); ok {
		return r.getenv("BENCHWATCH_" + suffix)
	}
	return ""
}

func (r *reader) str(name, def string) string {
	if v := strings.TrimSpace(r.value(name)); v != "" {
		return v
	}
	return def
}

func (r *reader) integer(name string, def, lo, hi int64) int64 {
	v := r.value(name)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < lo || n > hi {
		r.bad(name, "must be an integer between %d and %d, not %q", lo, hi, v)
		return def
	}
	return n
}

func (r *reader) duration(name string, def time.Duration) time.Duration {
	v := r.value(name)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		r.bad(name, "must be a positive duration like 90s or 30m, not %q", v)
		return def
	}
	return d
}

func (r *reader) dir(name, def string) string {
	v := r.str(name, def)
	if !filepath.IsAbs(v) {
		r.bad(name, "must be an absolute path, not %q", v)
	}
	return filepath.Clean(v)
}
