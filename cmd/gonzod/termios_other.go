//go:build !linux && !darwin

package main

import (
	"errors"
	"os"
)

func isTerminal(*os.File) bool { return false }

func readHidden(*os.File) (string, error) {
	return "", errors.New("no terminal support on this platform: pipe the password on standard input")
}
