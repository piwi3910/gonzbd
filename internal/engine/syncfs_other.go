//go:build !linux

package engine

import (
	"errors"
	"os"
)

func syncFilesystem(*os.File) error { return errors.New("syncfs is not available") }
