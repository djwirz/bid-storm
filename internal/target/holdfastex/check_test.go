package holdfastex

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The task's output, built from the format strings in lib/mix/tasks/holdfast.check.ex.
const (
	clean = `Compiling 1 file (.ex)
events: 120, bids: 40, accepted: 9, rejected: 3, lost: 28, released: 37
intents at the provider: 40 %{canceled: 30, captured: 1, held: 0}
invariants 1 to 5 hold, and the winner is captured
`
	violated = `events: 120, bids: 40, accepted: 9, rejected: 3, lost: 28, released: 36
intents at the provider: 40 %{canceled: 30, held: 1, captured: 1}
%{invariant: 4, message: "a hold is still open on \"b1\"", seq: nil}
** (Mix.Error) 1 invariant violations
`
)

func TestParseClean(t *testing.T) {
	c, err := parseCheck(clean, "a1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Quiet || c.ExitCode != 0 || c.BidsAccepted != 9 || c.Rejected != 3 || c.LostRace != 28 ||
		c.Holds != 40 || c.HoldsReleased != 37 || c.HoldsCaptured != 1 || c.Won != 1 || c.HoldsLive != 0 || len(c.Violations) != 0 {
		t.Errorf("%+v", c)
	}
}

func TestParseAViolationIsAVerdict(t *testing.T) {
	c, err := parseCheck(violated, "a1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if c.ExitCode != 1 || !c.Quiet || c.HoldsLive != 1 || len(c.Violations) != 1 ||
		c.Violations[0].Invariant != 4 || !strings.Contains(c.Violations[0].Message, "hold is still open") {
		t.Errorf("%+v", c)
	}
}

func TestParseDidNotSettleIsNotQuiet(t *testing.T) {
	c, err := parseCheck("** (Mix.Error) the auction didn't settle in time\n", "a1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if c.Quiet || c.ExitCode != 1 {
		t.Errorf("%+v", c)
	}
}

func TestParseNothingAcceptedFails(t *testing.T) {
	out := "events: 5, bids: 2, accepted: 0, rejected: 2, lost: 0, released: 0\n** (Mix.Error) nothing was accepted\n"
	c, err := parseCheck(out, "a1", 1)
	if err != nil || c.ExitCode != 1 || c.BidsAccepted != 0 {
		t.Errorf("%+v %v", c, err)
	}
}

func TestParseNoVerdictIsAnError(t *testing.T) {
	for name, tc := range map[string]struct {
		out  string
		exit int
	}{
		"empty":                    {"", 1},
		"crash":                    {"** (UndefinedFunctionError) boom\n", 1},
		"unknown shape":            {"events: many\n", 0},
		"failed with no violation": {strings.Split(clean, "invariants")[0], 1},
		"violation without number": {strings.Split(violated, "%{")[0] + "%{message: \"x\"}\n", 1},
	} {
		if c, err := parseCheck(tc.out, "a1", tc.exit); err == nil {
			t.Errorf("%s: got %+v", name, c)
		}
	}
}

func TestCheckPassesTheWaitOn(t *testing.T) {
	dir := checkout(t)
	args := filepath.Join(t.TempDir(), "args")
	mix := filepath.Join(dir, "mix")
	script := "#!/bin/sh\necho \"$@\" >> " + args + "\ncat <<'END'\n" + clean + "END\n"
	if err := os.WriteFile(mix, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	a, err := New(http.DefaultClient, "http://localhost:3000", dir, mix, localDB)
	if err != nil {
		t.Fatal(err)
	}
	c, err := a.Check(context.Background(), "a1", "http://127.0.0.1:4010", 10*time.Minute)
	if err != nil || c.BidsAccepted != 9 {
		t.Fatalf("%+v %v", c, err)
	}
	got, _ := os.ReadFile(args)
	if !strings.Contains(string(got), "--wait 600") {
		t.Errorf("the checker was started with %q", got)
	}
}
