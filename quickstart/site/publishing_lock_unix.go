//go:build linux || darwin

package site

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// A nil lock with no error means the original owner is still working.
func attemptLock(root *os.Root, name string, create bool) (*os.File, error) {
	flags := os.O_RDWR | unix.O_NOFOLLOW
	if create {
		flags |= os.O_CREATE | os.O_EXCL
	}
	f, err := root.OpenFile(name, flags, 0600)
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		closeErr := f.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, closeErr
		}
		return nil, errors.Join(err, closeErr)
	}
	return f, nil
}
