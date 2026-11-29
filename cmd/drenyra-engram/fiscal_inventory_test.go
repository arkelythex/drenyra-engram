package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestDoctorFiscalInventoryReportsClassificationCounts proves the rollout's
// read-only inventory step (spec "Legacy classification, additive migration,
// and rollout gates") is reachable by an operator: counts and opaque ids only,
// never a RUC or another tenant's identifier.
func TestDoctorFiscalInventoryReportsClassificationCounts(t *testing.T) {
	db := repoTempDBPath(t)
	for _, fixture := range []string{"a.json", "b.json"} {
		if _, stderr, code := runCLI(t, "save", fixturePath(t, fixture), "--db", db); code != 0 {
			t.Fatalf("save %s failed (exit %d): %s", fixture, code, stderr)
		}
	}

	stdout, stderr, code := runCLI(t, "doctor", "--fiscal-inventory", "--db", db)
	if code != 0 {
		t.Fatalf("doctor --fiscal-inventory failed (exit %d): %s", code, stderr)
	}
	var report struct {
		FiscalInventory *struct {
			LegacyCount            int      `json:"legacyCount"`
			V1Count                int      `json:"v1Count"`
			UnverifiableCount      int      `json:"unverifiableCount"`
			InvalidLegacyRUCCount  int      `json:"invalidLegacyRucCount"`
			InvalidLegacyOpaqueIDs []string `json:"invalidLegacyOpaqueIds"`
			Truncated              bool     `json:"truncated"`
		} `json:"fiscalInventory"`
	}
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("output not JSON: %v\n%s", err, stdout)
	}
	inv := report.FiscalInventory
	if inv == nil {
		t.Fatalf("output lacks fiscalInventory: %s", stdout)
	}
	if inv.LegacyCount != 2 || inv.V1Count != 0 || inv.UnverifiableCount != 0 || inv.Truncated {
		t.Fatalf("inventory = %+v, want 2 legacy, 0 v1, 0 unverifiable, not truncated", *inv)
	}
	if len(inv.InvalidLegacyOpaqueIDs) != inv.InvalidLegacyRUCCount {
		t.Fatalf("opaque ids %d != invalid count %d", len(inv.InvalidLegacyOpaqueIDs), inv.InvalidLegacyRUCCount)
	}
	for _, ruc := range []string{cliRucA, cliRucB} {
		if strings.Contains(stdout, ruc) {
			t.Fatalf("inventory must not disclose RUC %s: %s", ruc, stdout)
		}
	}
}

// TestDoctorFiscalInventoryRejectsDrillCopy: the inventory reads the live
// store; the drill path never opens one, so the combination is a usage error.
func TestDoctorFiscalInventoryRejectsDrillCopy(t *testing.T) {
	_, stderr, code := runCLI(t, "doctor", "--fiscal-inventory", "--drill-copy", "x.db", "--snapshot-manifest", "x.json")
	if code != 2 {
		t.Fatalf("exit = %d, want 2 (stderr %q)", code, stderr)
	}
	if !strings.Contains(stderr, "--fiscal-inventory") {
		t.Fatalf("stderr must name the conflicting flag, got %q", stderr)
	}
}
