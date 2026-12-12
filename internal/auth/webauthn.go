package auth

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
)

// A minimal WebAuthn relying party (W3C WebAuthn level 2): "none"
// attestation registration and assertion with ES256 and RS256 keys. It
// verifies what matters for sign-in: the challenge, the origin, the relying
// party id hash, the user presence and verification flags, the signature
// counter and the signature itself. It does not verify attestation
// statements, because registration asks for attestation "none" and gonzbd has
// no use for device provenance. It exists instead of go-webauthn to keep
// the dependency set small (that library pulls in CBOR, JOSE, TPM and JWT
// packages for features gonzbd does not use).

// COSE algorithm identifiers.
const (
	algES256 = -7
	algRS256 = -257
)

const (
	flagUP = 0x01 // user present
	flagUV = 0x04 // user verified
	flagAT = 0x40 // attested credential data follows
)

var errWebAuthn = errors.New("auth: invalid WebAuthn response")

func waErr(why string) error { return fmt.Errorf("%w: %s", errWebAuthn, why) }

// b64 is the unpadded URL-safe base64 WebAuthn uses for every binary field.
var b64 = base64.RawURLEncoding

// clientData is the part of clientDataJSON the server checks.
type clientData struct {
	Type      string `json:"type"`
	Challenge string `json:"challenge"`
	Origin    string `json:"origin"`
}

func parseClientData(raw []byte, wantType string) (clientData, error) {
	var cd clientData
	if len(raw) > 4096 || json.Unmarshal(raw, &cd) != nil {
		return cd, waErr("client data")
	}
	if cd.Type != wantType {
		return cd, waErr("wrong ceremony type")
	}
	return cd, nil
}

// authData is the parsed authenticator data.
type authData struct {
	rpIDHash   []byte
	flags      byte
	signCount  uint32
	credID     []byte
	cosePubKey []byte // the COSE_Key bytes as sent
	alg        int
}

// parseAuthData reads authenticator data; with attested set the attested
// credential data must be present and is parsed too.
func parseAuthData(b []byte, attested bool) (authData, error) {
	var a authData
	if len(b) < 37 {
		return a, waErr("authenticator data too short")
	}
	a.rpIDHash, a.flags, a.signCount = b[:32], b[32], binary.BigEndian.Uint32(b[33:37])
	if !attested {
		return a, nil
	}
	if a.flags&flagAT == 0 || len(b) < 55 {
		return a, waErr("no credential data")
	}
	idLen := int(binary.BigEndian.Uint16(b[53:55]))
	if idLen == 0 || idLen > 1023 || len(b) < 55+idLen {
		return a, waErr("credential id")
	}
	a.credID = b[55 : 55+idLen]
	key, n, err := cborDecode(b[55+idLen:])
	if err != nil {
		return a, waErr("public key")
	}
	m, ok := key.(cborMap)
	if !ok {
		return a, waErr("public key")
	}
	alg, _ := m[int64(3)].(int64)
	a.alg = int(alg)
	a.cosePubKey = b[55+idLen : 55+idLen+n]
	if _, err := parsePublicKey(a.cosePubKey, a.alg); err != nil {
		return a, err
	}
	return a, nil
}

// attestationAuthData extracts authData from an attestation object and
// insists on the "none" format.
func attestationAuthData(obj []byte) ([]byte, error) {
	v, n, err := cborDecode(obj)
	if err != nil || n != len(obj) {
		return nil, waErr("attestation object")
	}
	m, ok := v.(cborMap)
	if !ok {
		return nil, waErr("attestation object")
	}
	if f, _ := m["fmt"].(string); f != "none" {
		return nil, waErr("only attestation \"none\" is accepted")
	}
	ad, ok := m["authData"].([]byte)
	if !ok {
		return nil, waErr("authData")
	}
	return ad, nil
}

// parsePublicKey decodes a COSE_Key for ES256 or RS256.
func parsePublicKey(cose []byte, alg int) (crypto.PublicKey, error) {
	v, _, err := cborDecode(cose)
	m, ok := v.(cborMap)
	if err != nil || !ok {
		return nil, waErr("public key")
	}
	kty, _ := m[int64(1)].(int64)
	got, _ := m[int64(3)].(int64)
	if int(got) != alg {
		return nil, waErr("algorithm mismatch")
	}
	switch {
	case alg == algES256 && kty == 2:
		crv, _ := m[int64(-1)].(int64)
		x, _ := m[int64(-2)].([]byte)
		y, _ := m[int64(-3)].([]byte)
		if crv != 1 || len(x) != 32 || len(y) != 32 {
			return nil, waErr("EC key")
		}
		pk, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), append(append([]byte{4}, x...), y...))
		if err != nil {
			return nil, waErr("EC point is not on the curve")
		}
		return pk, nil
	case alg == algRS256 && kty == 3:
		n, _ := m[int64(-1)].([]byte)
		e, _ := m[int64(-2)].([]byte)
		if len(n) < 256 || len(n) > 1024 || len(e) == 0 || len(e) > 4 {
			return nil, waErr("RSA key")
		}
		exp := new(big.Int).SetBytes(e)
		if exp.Cmp(big.NewInt(3)) < 0 || exp.Bit(0) == 0 { // a tiny or even exponent makes forgery or verification quirks possible
			return nil, waErr("RSA exponent")
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(exp.Int64())}, nil
	}
	return nil, waErr("unsupported key (only ES256 and RS256)")
}

// verifySignature checks sig over authData||SHA-256(clientDataJSON).
func verifySignature(cose []byte, alg int, authDataRaw, clientDataJSON, sig []byte) error {
	pub, err := parsePublicKey(cose, alg)
	if err != nil {
		return err
	}
	cdh := sha256.Sum256(clientDataJSON)
	digest := sha256.Sum256(append(append([]byte(nil), authDataRaw...), cdh[:]...))
	switch k := pub.(type) {
	case *ecdsa.PublicKey:
		if !ecdsa.VerifyASN1(k, digest[:], sig) {
			return waErr("signature")
		}
	case *rsa.PublicKey:
		if rsa.VerifyPKCS1v15(k, crypto.SHA256, digest[:], sig) != nil {
			return waErr("signature")
		}
	default:
		return waErr("key type")
	}
	return nil
}

// checkRP verifies the origin of the client data and the rp id hash.
func checkRP(cd clientData, ad authData, rpID, origin string) error {
	if subtle.ConstantTimeCompare([]byte(cd.Origin), []byte(origin)) != 1 {
		return waErr("origin")
	}
	want := sha256.Sum256([]byte(rpID))
	if !bytes.Equal(ad.rpIDHash, want[:]) {
		return waErr("relying party id")
	}
	return nil
}
