package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A running Windows executable cannot be opened for writing. The fake
// package manager checks this against the actual CLI, without a network.
func TestWingetHandoff(t *testing.T) {
	if target := os.Getenv("ZLIB_TEST_WINGET_TARGET"); target != "" {
		f, err := os.OpenFile(target, os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		f.Close()
		return
	}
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
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	fake := `@echo off
echo args=%*
"%ZLIB_TEST_TOOL%" -test.run=^TestWingetHandoff$
if errorlevel 1 exit /b 21
echo executable unlocked
exit /b %ZLIB_TEST_EXIT%
`
	if err := os.WriteFile(filepath.Join(dir, "winget.cmd"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ code, want string }{
		{"0", "v0.0.12 is up to date"},
		{"17", "winget update failed"},
		{"-1978335189", "No applicable winget update."},
	} {
		t.Run(tc.code, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, exe, "update")
			child.Dir = dir
			child.Env = append(os.Environ(), "LOCALAPPDATA="+dir, "PATH="+dir, "ZLIB_TEST_TOOL="+self, "ZLIB_TEST_WINGET_TARGET="+exe, "ZLIB_TEST_EXIT="+tc.code)
			child.WaitDelay = 20 * time.Second
			output, err := child.CombinedOutput()
			if err != nil {
				t.Fatalf("handoff: %v\n%s", err, output)
			}
			for _, want := range []string{"args=upgrade --id heartleo.zlib --exact", "executable unlocked", tc.want} {
				if !strings.Contains(string(output), want) {
					t.Fatalf("missing %q in:\n%s", want, output)
				}
			}
		})
	}
}
