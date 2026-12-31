//go:build !linux && !darwin

package site

import "os"

func attemptLock(*os.Root, string, bool) (*os.File, error) { return nil, ErrWebsiteUnsupported }
