// Package holdfastex adapts the generator to holdfast-ex (github.com/djwirz/holdfast-ex).
// It is a black-box adapter like the Holdfast one: it runs the target's own mix tasks from a
// checkout and changes nothing in it.
package holdfastex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/djwirz/bid-storm/internal/target"
)

// Adapter implements target.Adapter. holdfast-ex has no endpoint for creating auctions
// either, so the adapter runs its seed task.
type Adapter struct {
	http        *http.Client
	baseURL     string
	checkout    string
	mix         string
	databaseURL string
}

var _ target.Adapter = (*Adapter)(nil)

// New refuses a target or database that isn't on this machine.
func New(hc *http.Client, baseURL, checkout, mix, databaseURL string) (*Adapter, error) {
	if err := target.CheckLoopback(baseURL); err != nil {
		return nil, fmt.Errorf("target: %w", err)
	}
	// The URL is written to the manifest, so it must not be able to carry anything else.
	if u, err := url.Parse(baseURL); err != nil || u.Scheme != "http" && u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.Trim(u.Path, "/") != "" {
		return nil, errors.New("target: want just http://host:port")
	}
	if err := checkDatabase(databaseURL); err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}
	if _, err := os.Stat(filepath.Join(checkout, "lib", "mix", "tasks", "holdfast.seed.ex")); err != nil {
		return nil, fmt.Errorf("no holdfast-ex checkout there (lib/mix/tasks/holdfast.seed.ex is missing): %w", err)
	}
	return &Adapter{http: hc, baseURL: strings.TrimRight(baseURL, "/"), checkout: checkout, mix: mix, databaseURL: databaseURL}, nil
}

// checkDatabase never echoes the URL, which holds a password.
func checkDatabase(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql" && u.Scheme != "ecto") {
		return errors.New("want a postgres:// or ecto:// URL")
	}
	// Query parameters such as ?host= override the address in a connection string.
	if u.RawQuery != "" {
		return errors.New("query parameters are not allowed")
	}
	return target.CheckLoopback("http://" + u.Host)
}

// Name implements target.Adapter.
func (a *Adapter) Name() string { return "holdfast-ex" }

// InstanceHeader is "": the comparison runs one instance of each system (ADR 0014), so there
// is no proxy to name the one that answered.
func (a *Adapter) InstanceHeader() string { return "" }

// Preflight refuses a holdfast-ex that is wired to Stripe, as the Holdfast adapter does.
func (a *Adapter) Preflight(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"/api/config", nil)
	if err != nil {
		return err
	}
	res, err := a.http.Do(req)
	if err != nil {
		return fmt.Errorf("is the holdfast-ex node up? %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("GET /api/config: HTTP %d", res.StatusCode)
	}
	// Pointers, so a missing field fails instead of reading as false.
	var cfg struct {
		DevSignIn    *bool `json:"devSignIn"`
		CardRequired *bool `json:"cardRequired"`
	}
	if err := json.NewDecoder(res.Body).Decode(&cfg); err != nil {
		return fmt.Errorf("GET /api/config: %w", err)
	}
	if cfg.DevSignIn == nil || !*cfg.DevSignIn {
		return errors.New("dev sign-in is off; start the node as targets/compare does")
	}
	if cfg.CardRequired == nil || *cfg.CardRequired {
		return errors.New("refusing to storm: this holdfast-ex requires cards, so it is using Stripe, not the fake")
	}
	return nil
}

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// CreateAuction runs `mix holdfast.seed --ends-in <seconds> --title <title>`.
func (a *Adapter) CreateAuction(ctx context.Context, title string, length time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute) // the first run may compile
	defer cancel()
	seconds := strconv.Itoa(int(length.Seconds() + 0.999))
	cmd := exec.CommandContext(ctx, a.mix, "holdfast.seed", "--ends-in", seconds, "--title", title)
	cmd.Dir = a.checkout
	cmd.Env = a.taskEnv()
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("mix holdfast.seed failed (needs Elixir and OTP at the versions in .tool-versions): %w\n%s", err, stderr.String())
	}
	return parseSeedOutput(out)
}

// taskEnv is only what the mix tasks need: no env file is read and no Stripe variable is
// set, so the task can't reach Stripe.
func (a *Adapter) taskEnv() []string {
	return []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "DATABASE_URL=" + a.databaseURL}
}

// parseSeedOutput reads the id from the task's last line; compile messages come before it.
func parseSeedOutput(out []byte) (string, error) {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	id := strings.TrimSpace(lines[len(lines)-1])
	if !idPattern.MatchString(id) {
		return "", errors.New("mix holdfast.seed printed no auction id")
	}
	return id, nil
}

// Revision reads the checkout's HEAD. --no-optional-locks keeps git from writing to it.
func (a *Adapter) Revision(ctx context.Context) (string, bool, error) {
	git := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "-C", a.checkout}, args...)...)
		out, err := cmd.Output()
		return strings.TrimSpace(string(out)), err
	}
	commit, err := git("rev-parse", "HEAD")
	if err != nil {
		return "", false, fmt.Errorf("target commit: %w", err)
	}
	status, err := git("status", "--porcelain")
	if err != nil {
		return "", false, fmt.Errorf("target status: %w", err)
	}
	return commit, status != "", nil
}
