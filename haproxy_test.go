package scannerguardhaproxy_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	sg "github.com/jeffersongoncalves/laravel-go-scanner-guard"
	sghaproxy "github.com/jeffersongoncalves/laravel-go-scanner-guard-haproxy"
)

func TestContents(t *testing.T) {
	at := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	entries := []sg.DenylistEntry{
		{IP: "185.177.72.0/24", Reason: "static"},
		{IP: "203.0.113.7", Reason: "scanner_path", ExpiresAt: &at},
	}
	if got, want := sghaproxy.Contents(entries), "# static\n185.177.72.0/24\n# scanner_path, expires 2026-11-20T10:00:00Z\n203.0.113.7\n"; got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
	if got := sghaproxy.Contents(nil); got != "# nothing banned\n" {
		t.Errorf("empty = %q", got)
	}
}

func TestThePackageReadsTheEnvAndSyncs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "denylist")
	sink := sghaproxy.New()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{
		sg.New(func(cfg *sg.Config) { cfg.Sinks = append(cfg.Sinks, sink) }),
		sink,
	}}, laraveltest.Env(map[string]string{"SCANNER_GUARD_HAPROXY_PATH": path}))

	sinks := sg.From(client.Context()).Sinks()
	if len(sinks) != 1 || sinks[0].Name() != "haproxy" {
		t.Fatalf("sinks = %v", sinks)
	}
	entries := []sg.DenylistEntry{{IP: "203.0.113.7", Reason: "static"}}
	if err := sinks[0].Sync(client.Context(), entries); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != sghaproxy.Contents(entries) {
		t.Errorf("file = %q, %v", b, err)
	}
}
