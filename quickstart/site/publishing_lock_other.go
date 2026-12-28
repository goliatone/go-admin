//go:build !linux && !darwin

package site

import "os"

func attemptLock(string, bool) (*os.File, error) { return nil, ErrWebsiteUnsupported }
