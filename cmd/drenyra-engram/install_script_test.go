// scripts/install.sh (odd/tasks/agent-integration.md S7): the one-line
// installer downloads a release archive, verifies its SHA-256 against
// checksums.txt, fails closed on any mismatch, and installs the binary. The
// tests serve a fake release over TLS (curl trusts it through
// CURL_CA_BUNDLE) and never touch the network or the real home directory.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

const fakeBinary = "#!/bin/sh\necho fake drenyra-engram\n"

type fakeRelease struct {
	server   *httptest.Server
	caBundle string
	mu       sync.Mutex
	requests []string
}

func (r *fakeRelease) requested() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.requests...)
}

func releaseArchive(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "drenyra-engram", Mode: 0o755, Size: int64(len(fakeBinary))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(fakeBinary)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// newFakeRelease serves version 1.2.3 for the host OS/arch. checksums maps the
// archive bytes to the checksums.txt body.
func newFakeRelease(t *testing.T, checksums func(archiveName string, archive []byte) string) *fakeRelease {
	t.Helper()
	return newFakeReleaseVersion(t, "1.2.3", checksums)
}

// newFakeReleaseVersion serves the given version for the host OS/arch.
func newFakeReleaseVersion(t *testing.T, version string, checksums func(archiveName string, archive []byte) string) *fakeRelease {
	t.Helper()
	archive := releaseArchive(t)
	name := fmt.Sprintf("drenyra-engram_%s_%s_%s.tar.gz", version, runtime.GOOS, runtime.GOARCH)
	sums := checksums(name, archive)
	rel := &fakeRelease{}
	rel.server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rel.mu.Lock()
		rel.requests = append(rel.requests, req.URL.Path)
		rel.mu.Unlock()
		switch req.URL.Path {
		case "/releases/latest":
			http.Redirect(w, req, "/releases/tag/v"+version, http.StatusFound)
		case "/releases/tag/v" + version:
			_, _ = w.Write([]byte("release page"))
		case "/releases/download/v" + version + "/" + name:
			_, _ = w.Write(archive)
		case "/releases/download/v" + version + "/checksums.txt":
			_, _ = w.Write([]byte(sums))
		default:
			http.NotFound(w, req)
		}
	}))
	t.Cleanup(rel.server.Close)
	rel.caBundle = filepath.Join(t.TempDir(), "ca.pem")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rel.server.Certificate().Raw})
	if err := os.WriteFile(rel.caBundle, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	return rel
}

func validChecksums(name string, archive []byte) string {
	sum := sha256.Sum256(archive)
	return hex.EncodeToString(sum[:]) + "  " + name + "\n" +
		strings.Repeat("0", 64) + "  checksums-for-another-archive.tar.gz\n"
}

func runInstaller(t *testing.T, rel *fakeRelease, installDir string, extraEnv ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command("sh", filepath.Join(repoRoot, "scripts", "install.sh"))
	cmd.Env = append(os.Environ(),
		"HOME="+t.TempDir(),
		"CURL_CA_BUNDLE="+rel.caBundle,
		"DRENYRA_ENGRAM_RELEASE_BASE="+rel.server.URL+"/releases",
		"DRENYRA_ENGRAM_INSTALL_DIR="+installDir,
		// Never reach the developer's real, possibly authenticated gh CLI.
		"DRENYRA_ENGRAM_GH="+filepath.Join(t.TempDir(), "no-gh"),
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("run installer: %v", err)
	}
	return stdout.String(), stderr.String(), code
}

func skipUnlessInstallerHost(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("scripts/install.sh targets linux and darwin")
	}
	if _, err := exec.LookPath("curl"); err != nil {
		t.Skip("curl not available")
	}
}

func assertInstalled(t *testing.T, installDir string) {
	t.Helper()
	path := filepath.Join(installDir, "drenyra-engram")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("binary not installed: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o755 {
		t.Fatalf("installed binary mode = %o, want 755", perm)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != fakeBinary {
		t.Fatalf("installed binary content = %q (err %v), want the archive's binary", got, err)
	}
	leftovers, _ := filepath.Glob(filepath.Join(installDir, ".drenyra-engram*"))
	if len(leftovers) != 0 {
		t.Fatalf("installer left temporary files: %v", leftovers)
	}
}

func assertNotInstalled(t *testing.T, installDir string) {
	t.Helper()
	entries, err := os.ReadDir(installDir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("a failed install must leave the install directory untouched, found %d entries", len(entries))
	}
}

func TestInstallScriptExplicitVersion(t *testing.T) {
	skipUnlessInstallerHost(t)
	rel := newFakeRelease(t, validChecksums)
	dir := filepath.Join(t.TempDir(), "bin")
	_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=v1.2.3")
	if code != 0 {
		t.Fatalf("installer exit = %d, stderr:\n%s", code, stderr)
	}
	assertInstalled(t, dir)
	for _, want := range []string{"installed drenyra-engram 1.2.3", "drenyra-engram setup claude-code"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("installer output is missing %q:\n%s", want, stderr)
		}
	}
	for _, path := range rel.requested() {
		if strings.HasSuffix(path, "/latest") {
			t.Fatalf("an explicit version must not resolve latest, requested %v", rel.requested())
		}
	}
}

func TestInstallScriptResolvesLatest(t *testing.T) {
	skipUnlessInstallerHost(t)
	rel := newFakeRelease(t, validChecksums)
	dir := filepath.Join(t.TempDir(), "bin")
	_, stderr, code := runInstaller(t, rel, dir)
	if code != 0 {
		t.Fatalf("installer exit = %d, stderr:\n%s", code, stderr)
	}
	assertInstalled(t, dir)
	if !strings.Contains(stderr, "installed drenyra-engram 1.2.3") {
		t.Fatalf("latest must resolve to 1.2.3, stderr:\n%s", stderr)
	}
}

func TestInstallScriptFailsClosed(t *testing.T) {
	skipUnlessInstallerHost(t)
	cases := []struct {
		name      string
		checksums func(string, []byte) string
		env       []string
		message   string
		noFetch   bool
	}{
		{
			name: "checksum mismatch",
			checksums: func(name string, _ []byte) string {
				return strings.Repeat("a", 64) + "  " + name + "\n"
			},
			message: "checksum mismatch",
		},
		{
			name: "missing checksum entry",
			checksums: func(string, []byte) string {
				return strings.Repeat("a", 64) + "  some-other-file.tar.gz\n"
			},
			message: "no checksum for drenyra-engram_1.2.3_",
		},
		{
			name:      "invalid version",
			checksums: validChecksums,
			env:       []string{"DRENYRA_ENGRAM_VERSION=1.2.3;rm"},
			message:   "invalid version",
			noFetch:   true,
		},
		{
			name:      "missing release",
			checksums: validChecksums,
			env:       []string{"DRENYRA_ENGRAM_VERSION=9.9.9"},
			message:   "download failed",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rel := newFakeRelease(t, tc.checksums)
			dir := filepath.Join(t.TempDir(), "bin")
			env := append([]string{"DRENYRA_ENGRAM_VERSION=1.2.3"}, tc.env...)
			stdout, stderr, code := runInstaller(t, rel, dir, env...)
			if code != 1 {
				t.Fatalf("exit = %d, want 1; stderr:\n%s", code, stderr)
			}
			if stdout != "" {
				t.Fatalf("installer must not write stdout, got %q", stdout)
			}
			if !strings.Contains(stderr, tc.message) {
				t.Fatalf("stderr = %q, want it to contain %q", stderr, tc.message)
			}
			assertNotInstalled(t, dir)
			if tc.noFetch && len(rel.requested()) != 0 {
				t.Fatalf("an invalid version must fail before any download, requested %v", rel.requested())
			}
		})
	}
}

func TestInstallScriptRejectsPlainHTTP(t *testing.T) {
	skipUnlessInstallerHost(t)
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("should never be fetched"))
	}))
	t.Cleanup(plain.Close)
	dir := filepath.Join(t.TempDir(), "bin")
	rel := &fakeRelease{server: plain, caBundle: "/dev/null"}
	_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=1.2.3")
	if code != 1 || !strings.Contains(stderr, "download failed") {
		t.Fatalf("plain-HTTP release base must be refused: exit %d stderr %q", code, stderr)
	}
	assertNotInstalled(t, dir)
}

func TestInstallScriptRefusesHTTPSDowngradeRedirect(t *testing.T) {
	skipUnlessInstallerHost(t)
	var plainHits int
	var mu sync.Mutex
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		plainHits++
		mu.Unlock()
		_, _ = w.Write([]byte("downgraded"))
	}))
	t.Cleanup(plain.Close)
	rel := newFakeRelease(t, validChecksums)
	redirecting := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, plain.URL+req.URL.Path, http.StatusFound)
	}))
	t.Cleanup(redirecting.Close)
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: redirecting.Certificate().Raw})
	if err := os.WriteFile(rel.caBundle, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	rel.server = redirecting
	for _, env := range [][]string{{"DRENYRA_ENGRAM_VERSION=1.2.3"}, nil} {
		dir := filepath.Join(t.TempDir(), "bin")
		_, stderr, code := runInstaller(t, rel, dir, env...)
		if code != 1 {
			t.Fatalf("env %v: an HTTPS to HTTP redirect must fail, exit %d stderr %q", env, code, stderr)
		}
		assertNotInstalled(t, dir)
	}
	mu.Lock()
	defer mu.Unlock()
	if plainHits != 0 {
		t.Fatalf("the plain-HTTP server must never be contacted, got %d hits", plainHits)
	}
}

func TestInstallScriptReadOnlyInstallDir(t *testing.T) {
	skipUnlessInstallerHost(t)
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	rel := newFakeRelease(t, validChecksums)
	dir := filepath.Join(t.TempDir(), "bin")
	if err := os.Mkdir(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=1.2.3")
	if code != 1 || !strings.Contains(stderr, "cannot write to") {
		t.Fatalf("read-only install dir: exit %d stderr %q", code, stderr)
	}
	assertNotInstalled(t, dir)
}

func TestInstallScriptRefusesDirectoryTarget(t *testing.T) {
	skipUnlessInstallerHost(t)
	rel := newFakeRelease(t, validChecksums)
	dir := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(filepath.Join(dir, "drenyra-engram"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=1.2.3")
	if code != 1 || !strings.Contains(stderr, "is a directory") {
		t.Fatalf("a directory at the target path must fail: exit %d stderr %q", code, stderr)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "drenyra-engram"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("the target directory must stay untouched: %v %v", entries, err)
	}
	if leftovers, _ := filepath.Glob(filepath.Join(dir, ".drenyra-engram*")); len(leftovers) != 0 {
		t.Fatalf("installer left temporary files: %v", leftovers)
	}
}

func TestInstallScriptRejectsBareV(t *testing.T) {
	skipUnlessInstallerHost(t)
	rel := newFakeRelease(t, validChecksums)
	dir := filepath.Join(t.TempDir(), "bin")
	_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=v")
	if code != 1 || !strings.Contains(stderr, "invalid version") {
		t.Fatalf("DRENYRA_ENGRAM_VERSION=v must be rejected, not treated as latest: exit %d stderr %q", code, stderr)
	}
	if len(rel.requested()) != 0 {
		t.Fatalf("an invalid version must fail before any download, requested %v", rel.requested())
	}
	assertNotInstalled(t, dir)
}

// fakeGH writes a gh stand-in: `auth status` exits authExit, `attestation
// verify` exits verifyExit, and every invocation is logged one per line.
func fakeGH(t *testing.T, authExit, verifyExit int) (bin, log string) {
	t.Helper()
	dir := t.TempDir()
	bin = filepath.Join(dir, "gh")
	log = filepath.Join(dir, "gh.log")
	script := fmt.Sprintf("#!/bin/sh\necho \"$*\" >> '%s'\n"+
		"case \"$1 $2\" in\n"+
		"'auth status') exit %d ;;\n"+
		"'attestation verify') [ %d -eq 0 ] || echo 'fake verification failure' >&2; exit %d ;;\n"+
		"esac\nexit 2\n", log, authExit, verifyExit, verifyExit)
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, log
}

func ghCalls(t *testing.T, log string) string {
	t.Helper()
	raw, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestInstallScriptVerifiesProvenanceWhenGHAuthenticated(t *testing.T) {
	skipUnlessInstallerHost(t)
	rel := newFakeRelease(t, validChecksums)
	gh, log := fakeGH(t, 0, 0)
	dir := filepath.Join(t.TempDir(), "bin")
	_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=1.2.3", "DRENYRA_ENGRAM_GH="+gh)
	if code != 0 {
		t.Fatalf("exit = %d, stderr:\n%s", code, stderr)
	}
	assertInstalled(t, dir)
	calls := ghCalls(t, log)
	want := fmt.Sprintf("attestation verify drenyra-engram_1.2.3_%s_%s.tar.gz -R arkelythex/drenyra-engram"+
		" --signer-workflow arkelythex/drenyra-engram/.github/workflows/release.yml --hostname github.com", runtime.GOOS, runtime.GOARCH)
	if !strings.Contains(calls, want) {
		t.Fatalf("gh calls = %q, want %q", calls, want)
	}
	if !strings.Contains(calls, "auth status --hostname github.com") {
		t.Fatalf("gh auth must be checked for github.com only, calls %q", calls)
	}
	if !strings.Contains(stderr, "verified signed provenance") {
		t.Fatalf("stderr must report the verified provenance, got %q", stderr)
	}
}

func TestInstallScriptFailedProvenanceInstallsNothing(t *testing.T) {
	skipUnlessInstallerHost(t)
	for _, mode := range []string{"auto", "required"} {
		t.Run(mode, func(t *testing.T) {
			rel := newFakeRelease(t, validChecksums)
			gh, _ := fakeGH(t, 0, 1)
			dir := filepath.Join(t.TempDir(), "bin")
			_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=1.2.3", "DRENYRA_ENGRAM_GH="+gh, "DRENYRA_ENGRAM_VERIFY_PROVENANCE="+mode)
			if code != 1 || !strings.Contains(stderr, "provenance verification failed") || !strings.Contains(stderr, "fake verification failure") ||
				!strings.Contains(stderr, "DRENYRA_ENGRAM_VERIFY_PROVENANCE=off") {
				t.Fatalf("exit %d stderr %q, want a fail-closed provenance error relaying gh output", code, stderr)
			}
			assertNotInstalled(t, dir)
		})
	}
}

func TestInstallScriptRequiredProvenanceNeedsGH(t *testing.T) {
	skipUnlessInstallerHost(t)
	rel := newFakeRelease(t, validChecksums)
	dir := filepath.Join(t.TempDir(), "bin")
	unauthenticated, _ := fakeGH(t, 1, 0)
	for _, ghEnv := range []string{"DRENYRA_ENGRAM_GH=" + filepath.Join(t.TempDir(), "missing-gh"), "DRENYRA_ENGRAM_GH=" + unauthenticated} {
		_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=1.2.3", "DRENYRA_ENGRAM_VERIFY_PROVENANCE=required", ghEnv)
		if code != 1 || !strings.Contains(stderr, "requires an authenticated gh CLI") {
			t.Fatalf("%s: exit %d stderr %q", ghEnv, code, stderr)
		}
		assertNotInstalled(t, dir)
	}
}

func TestInstallScriptAutoProvenanceSkipsWithoutAuthenticatedGH(t *testing.T) {
	skipUnlessInstallerHost(t)
	rel := newFakeRelease(t, validChecksums)
	gh, log := fakeGH(t, 1, 0)
	dir := filepath.Join(t.TempDir(), "bin")
	_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=1.2.3", "DRENYRA_ENGRAM_GH="+gh)
	if code != 0 {
		t.Fatalf("exit = %d, stderr %q", code, stderr)
	}
	assertInstalled(t, dir)
	if strings.Contains(ghCalls(t, log), "attestation") {
		t.Fatalf("an unauthenticated gh must not be asked to verify, calls %q", ghCalls(t, log))
	}
	if !strings.Contains(stderr, "provenance not verified") {
		t.Fatalf("stderr must say provenance was not verified, got %q", stderr)
	}
}

func TestInstallScriptProvenanceOffAndInvalidMode(t *testing.T) {
	skipUnlessInstallerHost(t)
	rel := newFakeRelease(t, validChecksums)
	gh, log := fakeGH(t, 0, 1)
	dir := filepath.Join(t.TempDir(), "bin")
	_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=1.2.3", "DRENYRA_ENGRAM_GH="+gh, "DRENYRA_ENGRAM_VERIFY_PROVENANCE=off")
	if code != 0 || ghCalls(t, log) != "" {
		t.Fatalf("off must never call gh: exit %d calls %q stderr %q", code, ghCalls(t, log), stderr)
	}
	assertInstalled(t, dir)

	fresh := newFakeRelease(t, validChecksums)
	gh2, log2 := fakeGH(t, 0, 0)
	dir2 := filepath.Join(t.TempDir(), "bin")
	_, stderr, code = runInstaller(t, fresh, dir2, "DRENYRA_ENGRAM_VERSION=1.2.3", "DRENYRA_ENGRAM_GH="+gh2, "DRENYRA_ENGRAM_VERIFY_PROVENANCE=maybe")
	if code != 1 || !strings.Contains(stderr, "DRENYRA_ENGRAM_VERIFY_PROVENANCE must be auto, required, or off") {
		t.Fatalf("invalid mode: exit %d stderr %q", code, stderr)
	}
	if len(fresh.requested()) != 0 || ghCalls(t, log2) != "" {
		t.Fatalf("an invalid mode must fail before any download or gh call: requests %v, gh %q", fresh.requested(), ghCalls(t, log2))
	}
	assertNotInstalled(t, dir2)
}

// Releases before v0.9.0 were published before signed provenance existed;
// auto mode must still install them (checksum verified), required must not.
func TestInstallScriptPreProvenanceReleases(t *testing.T) {
	skipUnlessInstallerHost(t)
	for _, tc := range []struct {
		mode    string
		code    int
		message string
	}{
		{"auto", 0, "published before signed provenance"},
		{"required", 1, "has no signed provenance"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			rel := newFakeReleaseVersion(t, "0.2.1", validChecksums)
			gh, log := fakeGH(t, 0, 1)
			dir := filepath.Join(t.TempDir(), "bin")
			_, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=0.2.1", "DRENYRA_ENGRAM_GH="+gh, "DRENYRA_ENGRAM_VERIFY_PROVENANCE="+tc.mode)
			if code != tc.code || !strings.Contains(stderr, tc.message) {
				t.Fatalf("exit %d stderr %q, want exit %d and %q", code, stderr, tc.code, tc.message)
			}
			if strings.Contains(ghCalls(t, log), "attestation") {
				t.Fatalf("a pre-provenance release must not be sent to gh attestation verify, calls %q", ghCalls(t, log))
			}
			if tc.code == 0 {
				assertInstalled(t, dir)
			} else {
				assertNotInstalled(t, dir)
			}
		})
	}
	// 0.10.0 sorts after 0.9.0 and must be verified, not treated as 0.1.x.
	rel := newFakeReleaseVersion(t, "0.10.0", validChecksums)
	gh, log := fakeGH(t, 0, 0)
	dir := filepath.Join(t.TempDir(), "bin")
	if _, stderr, code := runInstaller(t, rel, dir, "DRENYRA_ENGRAM_VERSION=0.10.0", "DRENYRA_ENGRAM_GH="+gh); code != 0 || !strings.Contains(ghCalls(t, log), "attestation verify") {
		t.Fatalf("0.10.0 must be verified: exit %d stderr %q calls %q", code, stderr, ghCalls(t, log))
	}
}
