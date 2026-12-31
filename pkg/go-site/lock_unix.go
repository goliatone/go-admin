//go:build linux || darwin

package site

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"
)

func (p *Publisher) lock(ctx context.Context, initialize bool) (*os.File, error) {
	flags := os.O_RDWR | unix.O_NOFOLLOW
	name := activationLock
	if initialize {
		name = "setup.lock"
		flags |= os.O_CREATE
	}
	f, err := os.OpenFile(filepath.Join(p.root, name), flags, 0600)
	if err != nil {
		return nil, err
	}
	for {
		err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			return f, nil
		}
		if !errors.Is(err, unix.EWOULDBLOCK) {
			return nil, errors.Join(err, f.Close())
		}
		select {
		case <-ctx.Done():
			return nil, errors.Join(ctx.Err(), f.Close())
		case <-time.After(10 * time.Millisecond):
		}
	}
}
