package storm

import (
	"fmt"
	"time"

	"github.com/djwirz/bid-storm/internal/record"
)

// Reason is one thing wrong with a run. Harness says whose it is: true when the generator, the
// proxy or the machine failed (ADR 0012 repeats those runs once), false when the run worked and
// what it recorded is what the target did, such as holds it never settled.
type Reason struct {
	Text    string
	Harness bool
}

// Reasons says why a run can't be trusted as a measurement (spec §5), and for each, whose
// fault it is. Empty means it can be trusted.
func Reasons(res record.Results, lagLimit time.Duration, runErr, writeErr error) []Reason {
	var rs []Reason
	harness := func(format string, args ...any) { rs = append(rs, Reason{fmt.Sprintf(format, args...), true}) }
	target := func(format string, args ...any) { rs = append(rs, Reason{fmt.Sprintf(format, args...), false}) }
	if lag := time.Duration(res.SendLagMaxUS) * time.Microsecond; lag > lagLimit {
		harness("generator fell behind: a send started %s late (limit %s)", lag, lagLimit)
	}
	if res.Skipped > 0 {
		harness("%d sends skipped at the in-flight cap", res.Skipped)
	}
	if res.AcceptedBids > 0 && res.HoldCalls != nil && res.HoldCalls["authorize"] == 0 {
		harness("bids were accepted but the proxy saw no authorize: is the target's FAKE_PAYMENTS_URL pointed at it?")
	}
	if n := res.Timeline.AcceptedWithoutHold; n > 0 {
		target("%d accepted bids have no successful hold recorded", n)
	}
	if n := res.Timeline.AcceptedUnannounced; n > 0 {
		target("%d accepted bids did not reach every subscriber", n)
	}
	if n := res.Timeline.AnnouncedUnclaimed; n > 0 {
		target("%d streamed bids match no recorded accepted bid", n)
	}
	for _, w := range res.DrainWaiting {
		target("%s", w) // the target had not finished when the wait ended
	}
	if runErr != nil {
		harness("the run stopped early")
	}
	if writeErr != nil {
		harness("events could not all be written")
	}
	return rs
}

// InvalidReasons is the text of every reason, in order.
func InvalidReasons(res record.Results, lagLimit time.Duration, runErr, writeErr error) []string {
	texts := []string{}
	for _, r := range Reasons(res, lagLimit, runErr, writeErr) {
		texts = append(texts, r.Text)
	}
	return texts
}

// HarnessFailures is the text of the reasons that are the harness's, never the target's.
func HarnessFailures(res record.Results, lagLimit time.Duration, runErr, writeErr error) []string {
	texts := []string{}
	for _, r := range Reasons(res, lagLimit, runErr, writeErr) {
		if r.Harness {
			texts = append(texts, r.Text)
		}
	}
	return texts
}
