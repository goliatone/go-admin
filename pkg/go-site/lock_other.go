//go:build !linux && !darwin

package site

import (
	"context"
	"errors"
	"os"
)

func (*Publisher) lock(context.Context, bool) (*os.File, error) {
	return nil, errors.New("local activation requires Linux or macOS")
}
