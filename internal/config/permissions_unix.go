//go:build !windows

package config

import (
	"os"

	"golang.org/x/sys/unix"
)

// chmodPrivateDirectory changes the mode through the already-open directory,
// avoiding a second path lookup that could race with a symlink replacement.
func chmodPrivateDirectory(root *os.Root) error {
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	if err := unix.Fchmod(int(dir.Fd()), 0o700); err != nil {
		_ = dir.Close()
		return err
	}
	return dir.Close()
}
