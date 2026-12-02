package holdfastex

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/djwirz/bid-storm/internal/contract"
	"github.com/djwirz/bid-storm/internal/record"
	"github.com/djwirz/bid-storm/internal/target"
)

// How long holdfast-ex's checker may wait for the auction to close and everything to settle.
const checkWait = 60 * time.Second

// Check implements target.Adapter with `mix holdfast.check`, which reads the event log and
// the fake's record. The task prints text and takes no output file, and ADR 0012 forbids
// changing the target for bid-storm, so the text is parsed. A violation is a verdict, not an
// error: an error means there is no verdict.
func (a *Adapter) Check(ctx context.Context, auctionID, fakeURL string) (record.Check, error) {
	var none record.Check
	if err := target.CheckLoopback(fakeURL); err != nil {
		return none, fmt.Errorf("fake: %w", err)
	}
	if !idPattern.MatchString(auctionID) {
		return none, errors.New("not an auction id")
	}
	ctx, cancel := context.WithTimeout(ctx, checkWait+60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.mix, "holdfast.check", auctionID,
		"--wait", strconv.Itoa(int(checkWait.Seconds())), "--fake", fakeURL)
	cmd.Dir = a.checkout
	cmd.Env = a.taskEnv()
	var output strings.Builder
	cmd.Stdout, cmd.Stderr = &output, &output
	runErr := cmd.Run()
	// The task exits non-zero to report violations, so that alone isn't a failure here.
	var exit *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exit) {
		return none, fmt.Errorf("mix holdfast.check did not run: %w", runErr)
	}
	check, err := parseCheck(output.String(), auctionID, cmd.ProcessState.ExitCode())
	if err != nil {
		// The output is shown, never saved: it could hold anything.
		return none, fmt.Errorf("%w\n%s", err, output.String())
	}
	return check, nil
}

var (
	eventsLine  = regexp.MustCompile(`(?m)^events: (\d+), bids: (\d+), accepted: (\d+), rejected: (\d+), lost: (\d+), released: (\d+)$`)
	intentsLine = regexp.MustCompile(`(?m)^intents at the provider: (\d+) %\{([^}]*)\}$`)
	statusCount = regexp.MustCompile(`(\w+): (\d+)`)
	// A violation is printed with inspect/1: %{invariant: 4, message: "...", seq: nil}.
	violationLine = regexp.MustCompile(`(?m)^%\{.*\}$`)
	invariantKey  = regexp.MustCompile(`invariant: ([1-5])\b`)
	messageKey    = regexp.MustCompile(`message: "((?:[^"\\]|\\.)*)"`)
)

// parseCheck copies the named fields of the task's output. exit is the task's exit code.
//
// What holdfast-ex has no equivalent for is left at zero: it has no outbox (OutboxFailed),
// so its side effects can't give up in that sense, and a violation has no bid id. Won is the
// count of captured intents at the provider, Holds the intents there, HoldsReleased the log's
// count of released holds, and HoldsLive the intents still held.
func parseCheck(out, auctionID string, exit int) (record.Check, error) {
	c := record.Check{V: record.SchemaVersion, AuctionID: auctionID, ExitCode: exit, Violations: []record.Violation{}}
	if strings.Contains(out, "didn't settle in time") {
		return c, nil // Quiet stays false: nothing was checked, and the verdict says so
	}
	m := eventsLine.FindStringSubmatch(out)
	if m == nil {
		return record.Check{}, errors.New("mix holdfast.check wrote a summary this adapter doesn't understand")
	}
	n := func(s string) int { v, _ := strconv.Atoi(s); return v } // the pattern holds only digits
	c.Quiet, c.Status = true, "closed"
	c.BidsAccepted, c.Rejected, c.LostRace, c.HoldsReleased = n(m[3]), n(m[4]), n(m[5]), n(m[6])
	if i := intentsLine.FindStringSubmatch(out); i != nil {
		c.Holds = n(i[1])
		for _, kv := range statusCount.FindAllStringSubmatch(i[2], -1) {
			switch kv[1] {
			case "held":
				c.HoldsLive = n(kv[2])
			case "captured":
				c.HoldsCaptured, c.Won = n(kv[2]), n(kv[2])
			}
		}
	}
	for _, line := range violationLine.FindAllString(out, -1) {
		v := invariantKey.FindStringSubmatch(line)
		if v == nil {
			return record.Check{}, errors.New("mix holdfast.check printed a violation this adapter doesn't understand")
		}
		msg := ""
		if mm := messageKey.FindStringSubmatch(line); mm != nil {
			msg = contract.Clip(mm[1])
		}
		c.Violations = append(c.Violations, record.Violation{Invariant: n(v[1]), Message: msg})
	}
	// A failing exit with nothing to show for it is not a verdict this adapter can stand behind.
	if exit != 0 && len(c.Violations) == 0 && !strings.Contains(out, "nothing was accepted") {
		return record.Check{}, fmt.Errorf("mix holdfast.check exited %d with no violation shown", exit)
	}
	return c, nil
}
