// Package scannerguardhaproxy is the HAProxy denylist sink for laravel-go-scanner-guard: every banned IP and IPBlocklist entry in an HAProxy ACL file, so banned
// scanners stop at HAProxy.
package scannerguardhaproxy

import (
	"context"
	"strings"

	laravel "go.laravel.com"

	sg "github.com/jeffersongoncalves/laravel-go-scanner-guard"
)

// Config is where the file goes and how HAProxy reloads it.
type Config struct {
	// SCANNER_GUARD_HAPROXY_PATH, default storage/app/scanner-guard/haproxy-denylist.lst (relative to the working directory).
	Path string
	// SCANNER_GUARD_HAPROXY_RELOAD_COMMAND, e.g. "sudo systemctl reload haproxy". "" = no reload.
	ReloadCommand string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{Path: "storage/app/scanner-guard/haproxy-denylist.lst"} }

// Contents is one IP or CIDR per line, each after its comment line (HAProxy reads a trailing
// comment as part of the IP).
func Contents(entries []sg.DenylistEntry) string {
	if len(entries) == 0 {
		return "# nothing banned\n"
	}
	var b strings.Builder
	for _, entry := range entries {
		b.WriteString(sg.Comment(entry) + "\n" + entry.IP + "\n")
	}
	return b.String()
}

// Sink is the package (it reads SCANNER_GUARD_HAPROXY_*) and the denylist sink: register it and hand
// it to scanner-guard's Config.Sinks.
type Sink struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the sink. Configure functions run after the env is read.
func New(configure ...func(cfg *Config)) *Sink {
	s := &Sink{configure: configure}
	s.load(func(string) string { return "" })
	return s
}

func (s *Sink) load(env func(name string) string) {
	cfg := DefaultConfig()
	if path := strings.TrimSpace(env("SCANNER_GUARD_HAPROXY_PATH")); path != "" {
		cfg.Path = path
	}
	cfg.ReloadCommand = strings.TrimSpace(env("SCANNER_GUARD_HAPROXY_RELOAD_COMMAND"))
	for _, configure := range s.configure {
		configure(&cfg)
	}
	s.config = cfg
}

// Register reads SCANNER_GUARD_HAPROXY_*.
func (s *Sink) Register(app *laravel.Registrar) error {
	env := app.Env()
	s.load(func(name string) string { return env.String(name, "") })
	return nil
}

// Config returns the settings in use.
func (s *Sink) Config() Config { return s.config }

// Name is "haproxy".
func (*Sink) Name() string { return "haproxy" }

// Sync writes the file when it changed, then runs the reload command.
func (s *Sink) Sync(_ context.Context, entries []sg.DenylistEntry) error {
	return sg.SyncFile(s.config.Path, Contents(entries), s.config.ReloadCommand)
}
