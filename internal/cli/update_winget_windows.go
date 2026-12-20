package cli

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/heartleo/zlib/internal/zlib"
	"github.com/spf13/cobra"
	"golang.org/x/sys/windows"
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
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(cache, "zlib", "updater")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	lock, err := lockWingetUpdate(dir)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(lock)
	helper, err := copyWingetHelper(executable, filepath.Join(dir, "zlib-update.exe"))
	if err != nil {
		return fmt.Errorf("prepare winget helper: %w", err)
	}
	defer helper.Close()
	cmd := exec.Command(helper.Name(), "__winget-update", fmt.Sprint(parent), executable)
	// Keep the working directory outside the package being replaced and
	// avoid loading a .env from the writable updater cache.
	cmd.Dir, err = windows.GetSystemDirectory()
	if err != nil {
		return fmt.Errorf("find Windows system directory: %w", err)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: []syscall.Handle{parent, syscall.Handle(lock)}}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start winget update: %w", err)
	}
	fmt.Fprintln(out, "Starting winget update. Keep this terminal open until it finishes.")
	return cmd.Process.Release()
}

// The child inherits the exclusive handle, so the lock survives the handoff
// and Windows releases it even if the helper crashes.
func lockWingetUpdate(dir string) (windows.Handle, error) {
	path, err := windows.UTF16PtrFromString(filepath.Join(dir, "update.lock"))
	if err != nil {
		return 0, err
	}
	h, err := windows.CreateFile(path, windows.GENERIC_READ, 0, nil, windows.OPEN_ALWAYS, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return 0, errors.New("winget update already in progress")
	}
	if err != nil {
		return 0, fmt.Errorf("lock winget update: %w", err)
	}
	if err := windows.SetHandleInformation(h, windows.HANDLE_FLAG_INHERIT, windows.HANDLE_FLAG_INHERIT); err != nil {
		windows.CloseHandle(h)
		return 0, err
	}
	return h, nil
}

func copyWingetHelper(executable, path string) (*os.File, error) {
	src, err := os.Open(executable)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	if err := removeWingetHelper(path); err != nil {
		return nil, err
	}
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if err != nil {
		return nil, err
	}
	expected := sha256.New()
	_, err = io.Copy(io.MultiWriter(dst, expected), src)
	closeErr := dst.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return pinWingetHelper(path, expected.Sum(nil))
}

// Wait briefly for Windows image unmapping or AV scanning after a prior
// helper exits and releases update.lock.
func removeWingetHelper(path string) error {
	var err error
	for range 20 {
		err = os.Remove(path)
		if err == nil || os.IsNotExist(err) {
			return nil
		}
		if !errors.Is(err, os.ErrPermission) && !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return err
}

// Reopen without write or delete sharing and verify the bytes under that
// lock. A replacement between closing the writer and reopening must fail.
func pinWingetHelper(path string, expected []byte) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(h), path)
	actual := sha256.New()
	if _, err := io.Copy(actual, file); err != nil {
		file.Close()
		return nil, err
	}
	if !bytes.Equal(actual.Sum(nil), expected) {
		file.Close()
		return nil, errors.New("winget helper changed before launch")
	}
	return file, nil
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
	return runToolUpdate(cmd.Context(), nil, cmd.OutOrStdout(), cmd.ErrOrStderr(), updateWinget, args[1], zlib.Version)
}
