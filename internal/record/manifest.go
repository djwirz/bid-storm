package record

import (
	"github.com/djwirz/bid-storm/internal/schedule"
)

// Manifest says what produced a recording (spec §3). It holds no hostnames, user names or paths.
type Manifest struct {
	SchemaVersion int    `json:"schema_version"`
	RunID         string `json:"run_id"`
	StartedUS     int64  `json:"started_us"`
	EndedUS       int64  `json:"ended_us"`
	// Complete: the whole schedule ran, the target's follow-up work was seen to finish and the
	// events were saved.
	Complete bool `json:"complete"`
	// Valid: complete, the generator kept up (spec §5) and no accepted bid is missing a stage.
	Valid          bool     `json:"valid"`
	InvalidReasons []string `json:"invalid_reasons"`
	// HarnessFailures is the part of InvalidReasons that is the generator's, the proxy's or the
	// machine's. A run with reasons but none of these is a run whose target did not settle or
	// left something missing: a result, not a failure to run (ADR 0012).
	HarnessFailures []string        `json:"harness_failures"`
	Schedule        schedule.Params `json:"schedule"`
	ScheduleFrom    string          `json:"schedule_from"` // "generated" or "file"
	Settings        Settings        `json:"settings"`
	Target          Target          `json:"target"`
	Machine         Machine         `json:"machine"`
	Generator       Generator       `json:"generator"`
	Results         Results         `json:"results"`
	// EndOfRun says which evidence files were saved. It has no bearing on Complete or Valid.
	EndOfRun EndOfRun `json:"end_of_run"`
}

// EndOfRun is which of the files described in evidence.go this run has.
type EndOfRun struct {
	AuditSaved bool `json:"audit_saved"` // audit.json
	CheckSaved bool `json:"check_saved"` // check.json
}

// Settings are the runner's limits and intervals.
type Settings struct {
	AuctionSeconds   int   `json:"auction_seconds"`
	LagLimitUS       int64 `json:"lag_limit_us"`
	MaxInFlight      int   `json:"max_in_flight"`
	PriceEveryUS     int64 `json:"price_every_us"`
	PollEveryUS      int64 `json:"poll_every_us"`
	PollTimeoutUS    int64 `json:"poll_timeout_us"`
	RequestTimeoutUS int64 `json:"request_timeout_us"`
	Proxy            bool  `json:"proxy"` // false: holds were not recorded
	Subscribers      int   `json:"subscribers"`
	DrainTimeoutUS   int64 `json:"drain_timeout_us"`
	CheckWaitUS      int64 `json:"check_wait_us"`        // how long the target's checker may wait to settle
	ProviderLimitPS  int   `json:"provider_limit_per_s"` // the proxy's limit on requests to the fake; 0 is none
}

// Target describes what was stormed.
type Target struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	AuctionID string `json:"auction_id"`
	// Commit is the target checkout's HEAD, which is assumed to be what was running.
	Commit      string `json:"commit"`
	CommitDirty bool   `json:"commit_dirty"`
	// FakeDeclared is what the operator says the Stripe fake was started with, not observed.
	FakeDeclared  map[string]string `json:"fake_settings_declared"`
	InstancesSeen []string          `json:"instances_seen"` // observed in replies
}

// Machine is where the generator ran.
type Machine struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
	CPUs int    `json:"cpus"`
}

// Generator is the build of this program.
type Generator struct {
	GoVersion string `json:"go_version"`
	Revision  string `json:"revision"`
	Dirty     bool   `json:"dirty"`
}

// Results summarize the run. The events are the record; these are for a quick look.
type Results struct {
	Scheduled       int            `json:"scheduled"`
	Sent            int            `json:"sent"`
	Skipped         int            `json:"skipped"`
	SendLagMaxUS    int64          `json:"send_lag_max_us"`
	SendLagP99US    int64          `json:"send_lag_p99_us"`
	HTTPStatuses    map[string]int `json:"http_statuses"` // of bid POSTs
	TransportErrors map[string]int `json:"transport_errors"`
	// LastStatuses counts distinct bids by the last status a reply showed, with the reason if
	// any. Not the final state: an accepted bid is rarely read again after being outbid.
	LastStatuses    map[string]int `json:"bids_by_last_status"`
	AcceptedBids    int            `json:"accepted_bids"` // distinct bids ever seen accepted
	Polls           int            `json:"polls"`
	UnresolvedBids  int            `json:"unresolved_bids"` // still pending when polling gave up
	PriceReadErrors int            `json:"price_read_errors"`

	HoldCalls  map[string]int `json:"hold_calls"`  // authorize, cancel and capture requests that passed
	OtherCalls int            `json:"other_calls"` // requests on any other path that passed
	// Refused counts requests the limit answered with a 503 (ADR 0013), by authorize, cancel,
	// capture or other. They never reached the fake.
	Refused          map[string]int `json:"refused"`
	StreamEvents     int            `json:"stream_events"`
	StreamReconnects int            `json:"stream_reconnects"`
	DrainUS          int64          `json:"drain_us"`      // waiting for the target after the last reply
	DrainWaiting     []string       `json:"drain_waiting"` // what had not happened when the wait ended
	Timeline         Timeline       `json:"timeline"`
}

// Timeline counts accepted bids with a stage missing from the recording. These test the
// recording, not the target: whether holds came first is for the checks (slice 1c).
type Timeline struct {
	AcceptedWithoutHold int `json:"accepted_without_hold"` // 0 when the proxy is off
	AcceptedUnannounced int `json:"accepted_unannounced"`  // missing from at least one subscriber
	AnnouncedUnclaimed  int `json:"announced_unclaimed"`   // streamed amounts no recorded bid matches
}

// Save writes the manifest, replacing any earlier one.
func (m Manifest) Save(path string) error {
	return SaveJSON(path, m)
}
