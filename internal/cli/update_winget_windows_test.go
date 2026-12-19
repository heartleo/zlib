package cli

import (
	"context"
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWingetHelperIntegrity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "helper.exe")
	if err := os.WriteFile(path, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	want := sha256.Sum256([]byte("original"))
	if file, err := pinWingetHelper(path, want[:]); err == nil {
		file.Close()
		t.Fatal("accepted a replaced helper")
	}
	want = sha256.Sum256([]byte("replacement"))
	file, err := pinWingetHelper(path, want[:])
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if writer, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		writer.Close()
		t.Fatal("helper writable before launch")
	}
	if err := os.Rename(path, path+".old"); err == nil {
		t.Fatal("helper movable before launch")
	}
}

// A running Windows executable cannot be opened for writing. The fake
// package manager checks this against the actual CLI, without a network.
func TestWingetHandoff(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "Microsoft", "WinGet", "Packages", "heartleo.zlib_fixture space")
	if err := os.MkdirAll(pkg, 0700); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(pkg, "zlib.exe")
	build := exec.CommandContext(t.Context(), "go", "build", "-ldflags", "-X github.com/heartleo/zlib/internal/zlib.Version=v0.0.12", "-o", exe, "../../cmd/zlib")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	fake := exec.CommandContext(t.Context(), "go", "build", "-o", filepath.Join(dir, "winget.exe"), "../../testdata/winget")
	if output, err := fake.CombinedOutput(); err != nil {
		t.Fatalf("build fake winget: %v\n%s", err, output)
	}
	for _, tc := range []struct{ code, want string }{
		{"0", "v0.0.12 is up to date"},
		{"17", "winget update failed"},
		{"-1978335189", "No applicable winget update."},
	} {
		t.Run(tc.code, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			cache := filepath.Join(dir, "cache-"+tc.code)
			child := exec.CommandContext(ctx, exe, "update")
			child.Dir = dir
			child.Env = []string{
				"SYSTEMROOT=" + os.Getenv("SystemRoot"), "USERPROFILE=" + dir, "LOCALAPPDATA=" + cache,
				"PATH=" + dir, "TEMP=" + dir, "TMP=" + dir,
				"ZLIB_TEST_WINGET_TARGET=" + exe, "ZLIB_TEST_EXIT=" + tc.code,
			}
			child.WaitDelay = 20 * time.Second
			output, err := child.CombinedOutput()
			if err != nil {
				t.Fatalf("handoff: %v\n%s", err, output)
			}
			if tc.code == "17" && !strings.Contains(string(output), "If winget needs your input") {
				t.Fatalf("missing interactive fallback:\n%s", output)
			}
			for _, want := range []string{"args=upgrade --id heartleo.zlib --exact --disable-interactivity", "executable unlocked", "update already in progress", tc.want} {
				if !strings.Contains(string(output), want) {
					t.Fatalf("missing %q in:\n%s", want, output)
				}
			}
		})
	}
}
