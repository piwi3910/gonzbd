//go:build !linux

package storage

import (
	"errors"
	"os"
)

func syncFilesystem(*os.File) error { return errors.New("syncfs is not available") }
