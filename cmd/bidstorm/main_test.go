package main

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReadFakeEnvKeepsOnlyFakeSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fake.env")
	if err := os.WriteFile(path, []byte("# c\nFAKE_LATENCY_MS=150-500\nSESSION_SECRET=nope\n\nFAKE_DECLINE_RATE=0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := readFakeEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"FAKE_LATENCY_MS": "150-500", "FAKE_DECLINE_RATE": "0"}; !maps.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestTargetChoice(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	o, err := parse(nil)
	if err != nil || o.target != "holdfast" || o.database != localDatabase {
		t.Fatalf("default: %+v %v", o, err)
	}
	o, err = parse([]string{"-target", "holdfast-ex"})
	if err != nil || o.target != "holdfast-ex" || o.database != localDatabaseEx {
		t.Fatalf("holdfast-ex: %+v %v", o, err)
	}
	if _, err := parse([]string{"-target", "stripe"}); err == nil {
		t.Fatal("an unknown target was accepted")
	}
}

func TestProviderLimitAndCheckWaitFlags(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	o, err := parse([]string{"-provider-limit", "25", "-check-wait", "10m"})
	if err != nil || o.providerRate != 25 || o.checkWait != 10*time.Minute {
		t.Fatalf("%+v %v", o, err)
	}
	for name, args := range map[string][]string{
		"negative limit":   {"-provider-limit", "-1"},
		"limit, no proxy":  {"-provider-limit", "25", "-proxy=false"},
		"check wait of 0s": {"-check-wait", "0s"},
	} {
		if _, err := parse(args); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if o, err := parse(nil); err != nil || o.providerRate != 0 || o.checkWait != 60*time.Second {
		t.Errorf("defaults changed: %+v %v", o, err)
	}
}
