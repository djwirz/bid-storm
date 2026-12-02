package holdfastex

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/djwirz/bid-storm/internal/target"
)

const localDB = "ecto://user:placeholder@localhost:5434/db"

func checkout(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	tasks := filepath.Join(dir, "lib", "mix", "tasks")
	if err := os.MkdirAll(tasks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tasks, "holdfast.seed.ex"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestOnlyThisMachine(t *testing.T) {
	dir := checkout(t)
	for _, base := range []string{"http://user:secret@localhost:3000", "http://localhost:3000/?token=x", "http://example.com"} {
		if _, err := New(http.DefaultClient, base, dir, "mix", localDB); err == nil {
			t.Errorf("target %s allowed", base)
		}
	}
	for _, db := range []string{
		"ecto://u:p@db.example.com/db",
		"postgres://u:p@localhost/db?host=db.example.com",
		"mysql://u:p@localhost/db", "",
	} {
		_, err := New(http.DefaultClient, "http://localhost:3000", dir, "mix", db)
		if err == nil {
			t.Errorf("database %q allowed", db)
		} else if strings.Contains(err.Error(), "p@") {
			t.Errorf("error echoes the URL: %v", err)
		}
	}
	if _, err := New(http.DefaultClient, "http://localhost:3000", t.TempDir(), "mix", localDB); err == nil {
		t.Error("an empty directory was accepted as a checkout")
	}
	var _ target.Adapter = (*Adapter)(nil)
}

func serve(t *testing.T, body string) *Adapter {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/config" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	a, err := New(srv.Client(), srv.URL, checkout(t), "mix", localDB)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestPreflightRefusesStripeAndMissingFields(t *testing.T) {
	ok := serve(t, `{"devSignIn":true,"cardRequired":false}`)
	if err := ok.Preflight(context.Background()); err != nil {
		t.Errorf("a fake-backed node was refused: %v", err)
	}
	for name, body := range map[string]string{
		"cards required": `{"devSignIn":true,"cardRequired":true}`,
		"no dev sign-in": `{"devSignIn":false,"cardRequired":false}`,
		"missing fields": `{}`,
		"not json":       `nope`,
	} {
		if err := serve(t, body).Preflight(context.Background()); err == nil {
			t.Errorf("%s: allowed", name)
		}
	}
}

func TestSeedOutput(t *testing.T) {
	const id = "5f0a1c52-3c0e-4c8e-9a43-6a7d2f0e9b11"
	if got, err := parseSeedOutput([]byte("Compiling 3 files (.ex)\nGenerated holdfast_ex app\n" + id + "\n")); err != nil || got != id {
		t.Errorf("%q %v", got, err)
	}
	for _, bad := range []string{"", "\n", "** (Mix) boom\n", "an id with spaces\n"} {
		if _, err := parseSeedOutput([]byte(bad)); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
