package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/backup"
	"github.com/piwi3910/gonzbd/internal/config"
	"github.com/piwi3910/gonzbd/internal/store"
)

// resetPasswordCmd is `gonzbd reset-password`: the way back in when every
// admin is locked out, named on the sign-in page. It sets a new password for
// an admin (the only one, or -user), signs that user out everywhere and removes
// the user's passkeys (-keep-passkeys keeps them).
//
// With no instance running it works on the database directly; with one
// running it asks that instance over the recovery socket in the state
// directory, so the database is only ever written by the running process.
// The new password is read from the terminal (typed twice, not shown) or, when
// standard input is not a terminal, from its first line. It is never a flag.
func resetPasswordCmd(args []string, stdin *os.File, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("reset-password", flag.ContinueOnError)
	fs.SetOutput(stderr)
	configPath := fs.String("config", os.Getenv("GONZBD_CONFIG"), "path to the JSON config file")
	user := fs.String("user", "", "user to reset (default: the only admin)")
	resetTOTP := fs.Bool("reset-totp", false, "also turn the user's two-factor codes off (lost authenticator)")
	keepPasskeys := fs.Bool("keep-passkeys", false, "keep the user's passkeys (by default they are removed with the sessions)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "usage: gonzbd reset-password [-user name] [-reset-totp] [-keep-passkeys] [-config file]")
		return 2
	}
	cfg, err := config.Load(*configPath, os.Environ())
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd reset-password: %v\n", err)
		return 1
	}
	pw, err := askNewPassword(stdin, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd reset-password: %v\n", err)
		return 1
	}
	name, err := resetPassword(context.Background(), cfg.StateDir, *user, pw, *resetTOTP, *keepPasskeys)
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd reset-password: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "password of %s changed; every session of that user was signed out\n", name)
	return 0
}

// resetPassword resets through the running instance when there is one, else offline.
func resetPassword(ctx context.Context, stateDir, user, pw string, resetTOTP, keepPasskeys bool) (string, error) {
	lock, err := backup.LockState(stateDir)
	if errors.Is(err, backup.ErrInUse) {
		return auth.RequestLocalReset(ctx, stateDir, user, pw, resetTOTP, keepPasskeys)
	}
	if err != nil {
		return "", err
	}
	defer func() { _ = lock.Unlock() }()
	dbPath := filepath.Join(stateDir, backup.DBFile)
	if _, err := os.Stat(dbPath); err != nil {
		return "", fmt.Errorf("no database at %s: %w", dbPath, err)
	}
	st, err := store.Open(ctx, dbPath)
	if err != nil {
		return "", err
	}
	defer func() { _ = st.Close() }()
	return auth.ResetPassword(ctx, st, user, pw, resetTOTP, keepPasskeys)
}

// askNewPassword reads the new password: twice from a terminal without echo,
// or the first line of a pipe.
func askNewPassword(in *os.File, prompt io.Writer) (string, error) {
	if !isTerminal(in) {
		line, err := bufio.NewReader(in).ReadString('\n')
		if err != nil && line == "" {
			return "", errors.New("no password on standard input")
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	fmt.Fprint(prompt, "New password: ")
	first, err := readHidden(in)
	fmt.Fprintln(prompt)
	if err != nil {
		return "", err
	}
	fmt.Fprint(prompt, "Repeat it: ")
	second, err := readHidden(in)
	fmt.Fprintln(prompt)
	if err != nil {
		return "", err
	}
	if first != second {
		return "", errors.New("the two passwords differ")
	}
	return first, nil
}
