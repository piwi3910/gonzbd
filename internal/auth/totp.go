package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 6238 HMAC-SHA1: what authenticator apps implement
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// TOTP is RFC 6238 with the parameters every authenticator app supports:
// HMAC-SHA1, 6 digits, a 30 s step. One step of clock drift is allowed either
// way, and a code is never accepted twice (the user's last used step is kept).
const (
	totpStep       = 30
	totpDigits     = 6
	totpDrift      = 1
	totpSecretLen  = 20
	recoveryCount  = 10
	recoveryLength = 10 // characters, shown as two groups of five
	recoveryAlpha  = "abcdefghjkmnpqrstuvwxyz23456789"
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// newTOTPSecret returns a fresh random secret, base32 encoded.
func newTOTPSecret() (string, error) {
	b := make([]byte, totpSecretLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return b32.EncodeToString(b), nil
}

// totpCode is the code of the given counter (RFC 4226 dynamic truncation).
func totpCode(secret []byte, counter uint64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, secret) //nolint:gosec // see above
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	n := (uint32(sum[off]&0x7f) << 24) | uint32(sum[off+1])<<16 | uint32(sum[off+2])<<8 | uint32(sum[off+3])
	return fmt.Sprintf("%0*d", totpDigits, n%1_000_000)
}

// verifyTOTP checks code against the base32 secret at time now. It accepts the
// current step and one step either side, refuses steps at or before lastStep
// (a replayed code) and returns the step that matched. Every candidate is
// compared in constant time.
func verifyTOTP(secretB32, code string, now time.Time, lastStep int64) (int64, bool) {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != totpDigits {
		return 0, false
	}
	secret, err := b32.DecodeString(strings.ToUpper(secretB32))
	if err != nil || len(secret) == 0 {
		return 0, false
	}
	cur := now.Unix() / totpStep
	matched := int64(0)
	for d := int64(-totpDrift); d <= totpDrift; d++ {
		step := cur + d
		if step < 0 {
			continue
		}
		eq := subtle.ConstantTimeCompare([]byte(totpCode(secret, uint64(step))), []byte(code)) == 1 //nolint:gosec // step is non-negative
		if eq && step > lastStep && matched == 0 {
			matched = step
		}
	}
	return matched, matched != 0
}

// otpauthURL is the provisioning URI authenticator apps read from a QR code.
func otpauthURL(username, secret string) string {
	label := url.PathEscape("gonzbd:" + username)
	q := url.Values{"secret": {secret}, "issuer": {"gonzbd"}, "algorithm": {"SHA1"},
		"digits": {fmt.Sprint(totpDigits)}, "period": {fmt.Sprint(totpStep)}}
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// newRecoveryCodes returns recoveryCount one-time codes, each "xxxxx-xxxxx".
func newRecoveryCodes() ([]string, error) {
	out := make([]string, recoveryCount)
	for i := range out {
		b := make([]byte, recoveryLength)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		for j := range b {
			b[j] = recoveryAlpha[int(b[j])%len(recoveryAlpha)]
		}
		out[i] = string(b[:5]) + "-" + string(b[5:])
	}
	return out, nil
}

// normaliseRecovery reduces what a user typed to the stored form.
func normaliseRecovery(code string) string {
	code = strings.ToLower(code)
	code = strings.ReplaceAll(code, "-", "")
	return strings.ReplaceAll(code, " ", "")
}
