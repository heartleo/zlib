package cli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/heartleo/zlib/internal/zlib"
	"github.com/spf13/cobra"
)

func init() {
	startWingetUpdate = launchWingetHelper
	rootCmd.AddCommand(&cobra.Command{
		Use: "__winget-update", Hidden: true, Args: cobra.ExactArgs(2),
		RunE: finishWingetUpdate,
	})
}

// Pass an inheritable process handle, not a PID that Windows can reuse.
// The helper must survive cancellation of the original command's context.
func launchWingetHelper(out io.Writer, executable string) error {
	if _, err := exec.LookPath("winget"); err != nil {
		return fmt.Errorf("find winget: %w", err)
	}
	parent, err := syscall.OpenProcess(syscall.SYNCHRONIZE, true, uint32(os.Getpid()))
	if err != nil {
		return fmt.Errorf("open update process: %w", err)
	}
	defer syscall.CloseHandle(parent)
	helper, err := copyWingetHelper(executable)
	if err != nil {
		return fmt.Errorf("prepare winget helper: %w", err)
	}
	cmd := exec.Command(helper, "__winget-update", fmt.Sprint(parent), executable)
	cmd.Dir = filepath.Dir(helper)
	cmd.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: []syscall.Handle{parent}}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start winget update: %w", err)
	}
	fmt.Fprintln(out, "Starting winget update. Keep this terminal open until it finishes.")
	return cmd.Process.Release()
}

// Keep one copy outside the package directory. Refresh it on every run;
// Windows prevents removal while another update is using the helper.
func copyWingetHelper(executable string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "zlib", "updater")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "zlib-update.exe")
	src, err := os.Open(executable)
	if err != nil {
		return "", err
	}
	defer src.Close()
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return "", err
	}
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(dst, src)
	closeErr := dst.Close()
	if err != nil {
		return "", err
	}
	return path, closeErr
}

func finishWingetUpdate(cmd *cobra.Command, args []string) error {
	n, err := strconv.ParseUint(args[0], 10, strconv.IntSize)
	if err != nil {
		return err
	}
	parent := syscall.Handle(n)
	defer syscall.CloseHandle(parent)
	if _, err := syscall.WaitForSingleObject(parent, syscall.INFINITE); err != nil {
		return fmt.Errorf("wait for zlib to exit: %w", err)
	}
	return runToolUpdate(cmd.Context(), cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr(), updateWinget, args[1], zlib.Version)
}
