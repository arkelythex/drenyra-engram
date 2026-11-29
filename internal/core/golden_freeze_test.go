package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// frozenVectors pins the SHA-256 of every golden vector that is a frozen
// cross-runtime contract: the signed receipt formats and the fiscal binding
// vectors (spec "Legacy classification, additive migration, and rollout gates":
// "V1 writes MUST be gated by inventory, contract/vector freeze, ...").
//
// The parity tests prove Go and TypeScript agree with a vector; they do not
// notice when a vector and both implementations change together. This list
// does. Changing a frozen vector is a contract change: bump the contract
// version with a new vector file instead of editing one listed here.
var frozenVectors = map[string]string{
	"receipt-ed25519-v1.json":                 "99b37c6f8ae4a93408aac1123e5b93db6139dfa175044b9f9ea792bfbbb4bd82",
	"memory-returned-receipt-v10.json":        "c1e151bb1b451939e304d9494daa9a95d8dffbcc63b8d727335fbd98fde66511",
	"memory-rejected-reason-payload-v10.json": "7721a37f2a4c6d1a3ad1d63e053571a479e9f7cea5811e5dc185f0e833b6a674",
	"fiscal-ruc-v1.json":                      "ec6c79c5c49c7ffab15d12417d462c534c7bf7254136b1df1da5e524af1dbc57",
	"fiscal-scope-v1.json":                    "f5050b03aea50cdf69e1db8adaf69e644de9262dd2360993ca8c15b08a12534e",
}

func TestFrozenGoldenVectorsAreUnchanged(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "golden")
	if problems := checkFrozenVectors(dir, frozenVectors); len(problems) > 0 {
		t.Fatalf("frozen golden vectors changed (contract change: add a new versioned vector instead):\n%s",
			strings.Join(problems, "\n"))
	}
}

func TestCheckFrozenVectorsReportsDrift(t *testing.T) {
	src := filepath.Join("..", "..", "testdata", "golden")
	dir := t.TempDir()
	for name := range frozenVectors {
		raw, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o600); err != nil {
			t.Fatalf("copy %s: %v", name, err)
		}
	}

	if problems := checkFrozenVectors(dir, frozenVectors); len(problems) != 0 {
		t.Fatalf("an exact copy must pass, got %v", problems)
	}

	// A CRLF checkout is the same contract, not drift.
	crlf := filepath.Join(dir, "fiscal-ruc-v1.json")
	raw, err := os.ReadFile(crlf)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(crlf, []byte(strings.ReplaceAll(string(raw), "\n", "\r\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	if problems := checkFrozenVectors(dir, frozenVectors); len(problems) != 0 {
		t.Fatalf("CRLF line endings must not count as drift, got %v", problems)
	}

	edited := filepath.Join(dir, "receipt-ed25519-v1.json")
	raw, err = os.ReadFile(edited)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(edited, append(raw, ' '), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "fiscal-scope-v1.json")); err != nil {
		t.Fatal(err)
	}

	problems := checkFrozenVectors(dir, frozenVectors)
	if len(problems) != 2 {
		t.Fatalf("want 2 problems (edited + missing), got %d: %v", len(problems), problems)
	}
	if !strings.Contains(problems[0], "fiscal-scope-v1.json") || !strings.Contains(problems[0], "missing") {
		t.Errorf("problem[0] = %q, want the missing fiscal-scope-v1.json", problems[0])
	}
	if !strings.Contains(problems[1], "receipt-ed25519-v1.json") || !strings.Contains(problems[1], "sha256") {
		t.Errorf("problem[1] = %q, want the edited receipt-ed25519-v1.json", problems[1])
	}
}

// checkFrozenVectors returns one problem per pinned vector that is missing,
// unreadable, or whose SHA-256 differs from its pin, sorted by file name.
// CRLF is normalized to LF first so a Windows checkout is not reported.
func checkFrozenVectors(dir string, pins map[string]string) []string {
	names := make([]string, 0, len(pins))
	for name := range pins {
		names = append(names, name)
	}
	sort.Strings(names)

	var problems []string
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			if os.IsNotExist(err) {
				problems = append(problems, fmt.Sprintf("%s: missing", name))
			} else {
				problems = append(problems, fmt.Sprintf("%s: read: %v", name, err))
			}
			continue
		}
		sum := sha256.Sum256(bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n")))
		if got := hex.EncodeToString(sum[:]); got != pins[name] {
			problems = append(problems, fmt.Sprintf("%s: sha256 %s, pinned %s", name, got, pins[name]))
		}
	}
	return problems
}
