// Package signature signs and verifies a release's checksums file with a detached,
// versioned envelope that can carry several signatures.
//
// The envelope is JSON:
//
//	{"version": 1, "signatures": [{"alg": "ecdsa-p384-sha384", "kid": "…", "sig": "…"}]}
//
// Each entry signs the raw bytes of the checksums file. A verifier accepts the file when at
// least one entry with an algorithm it implements verifies under a key it trusts; entries
// with an algorithm it does not implement are ignored. A later release can therefore add an
// ML-DSA-87 or LMS entry next to the ECDSA one without breaking agents that predate it.
package signature

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
)

// Version is the only envelope version this package reads and writes. New algorithms are
// new entries in Signatures, not a new version.
const Version = 1

// AlgECDSAP384SHA384 is ECDSA on P-384 over SHA-384 (CNSA 1.0), with an ASN.1 DER signature.
const AlgECDSAP384SHA384 = "ecdsa-p384-sha384"

// ErrNoTrustedKeys is returned by Verify when the verifier holds no key at all.
var ErrNoTrustedKeys = errors.New("no trusted signing keys")

// Envelope is the detached signature file published next to the checksums file.
type Envelope struct {
	Version    int     `json:"version"`
	Signatures []Entry `json:"signatures"`
}

// Entry is one signature of the checksums file.
type Entry struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	Sig string `json:"sig"`
}

// Verifier checks envelopes against a fixed set of trusted public keys.
type Verifier struct {
	keys map[string]*ecdsa.PublicKey
}

// KeyID names a public key: the first 16 bytes of the SHA-256 of its PKIX DER encoding, in hex.
func KeyID(pub *ecdsa.PublicKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(der)

	return hex.EncodeToString(sum[:16]), nil
}

// NewVerifier parses zero or more PEM "PUBLIC KEY" blocks (PKIX, ECDSA P-384). Text outside
// the blocks is ignored, so the file can carry comments.
func NewVerifier(pemKeys []byte) (*Verifier, error) {
	v := &Verifier{keys: map[string]*ecdsa.PublicKey{}}

	for rest := pemKeys; ; {
		var block *pem.Block

		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}

		if block.Type != "PUBLIC KEY" {
			return nil, fmt.Errorf("unexpected PEM block %q", block.Type)
		}

		parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, err
		}

		pub, ok := parsed.(*ecdsa.PublicKey)
		if !ok || pub.Curve != elliptic.P384() {
			return nil, errors.New("trusted keys must be ECDSA P-384")
		}

		kid, err := KeyID(pub)
		if err != nil {
			return nil, err
		}

		v.keys[kid] = pub
	}

	return v, nil
}

// Empty reports whether the verifier trusts no key.
func (v *Verifier) Empty() bool {
	return len(v.keys) == 0
}

// Trusts reports whether kid names a trusted key.
func (v *Verifier) Trusts(kid string) bool {
	_, ok := v.keys[kid]
	return ok
}

// Verify checks envelope against message and returns the key id of the first entry that
// verifies under a trusted key. It fails when no entry does.
func (v *Verifier) Verify(message, envelope []byte) (string, error) {
	if v.Empty() {
		return "", ErrNoTrustedKeys
	}

	var env Envelope
	if err := json.Unmarshal(envelope, &env); err != nil {
		return "", fmt.Errorf("decoding signature envelope: %w", err)
	}

	if env.Version != Version {
		return "", fmt.Errorf("unsupported signature envelope version %d", env.Version)
	}

	digest := sha512.Sum384(message)

	var tried []string

	for _, e := range env.Signatures {
		if e.Alg != AlgECDSAP384SHA384 {
			continue
		}

		pub, ok := v.keys[e.Kid]
		if !ok {
			tried = append(tried, e.Kid+": untrusted key")
			continue
		}

		sig, err := base64.StdEncoding.DecodeString(e.Sig)
		if err != nil {
			tried = append(tried, e.Kid+": malformed signature")
			continue
		}

		if !ecdsa.VerifyASN1(pub, digest[:], sig) {
			tried = append(tried, e.Kid+": invalid signature")
			continue
		}

		return e.Kid, nil
	}

	if len(tried) == 0 {
		return "", errors.New("no signature with a supported algorithm")
	}

	return "", fmt.Errorf("no valid signature from a trusted key (%v)", tried)
}

// Sign returns an envelope with one ECDSA P-384/SHA-384 entry per key, in order.
func Sign(message []byte, keys ...*ecdsa.PrivateKey) ([]byte, error) {
	if len(keys) == 0 {
		return nil, errors.New("no signing key")
	}

	digest := sha512.Sum384(message)
	env := Envelope{Version: Version}

	for _, key := range keys {
		if key.Curve != elliptic.P384() {
			return nil, errors.New("signing keys must be ECDSA P-384")
		}

		sig, err := key.Sign(rand.Reader, digest[:], crypto.SHA384)
		if err != nil {
			return nil, err
		}

		kid, err := KeyID(&key.PublicKey)
		if err != nil {
			return nil, err
		}

		env.Signatures = append(env.Signatures, Entry{Alg: AlgECDSAP384SHA384, Kid: kid, Sig: base64.StdEncoding.EncodeToString(sig)})
	}

	return json.MarshalIndent(env, "", "  ")
}

// ParsePrivateKeys parses one or more PEM "PRIVATE KEY" (PKCS#8) or "EC PRIVATE KEY" (SEC 1)
// blocks holding ECDSA P-384 keys. Errors never include key material.
func ParsePrivateKeys(pemKeys []byte) ([]*ecdsa.PrivateKey, error) {
	var keys []*ecdsa.PrivateKey

	for rest := pemKeys; ; {
		var block *pem.Block

		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}

		var (
			parsed any
			err    error
		)

		switch block.Type {
		case "PRIVATE KEY":
			parsed, err = x509.ParsePKCS8PrivateKey(block.Bytes)
		case "EC PRIVATE KEY":
			parsed, err = x509.ParseECPrivateKey(block.Bytes)
		default:
			return nil, fmt.Errorf("unexpected PEM block %q", block.Type)
		}

		if err != nil {
			return nil, errors.New("signing key is not a valid private key")
		}

		key, ok := parsed.(*ecdsa.PrivateKey)
		if !ok || key.Curve != elliptic.P384() {
			return nil, errors.New("signing keys must be ECDSA P-384")
		}

		keys = append(keys, key)
	}

	if len(keys) == 0 {
		return nil, errors.New("no PEM private key found")
	}

	return keys, nil
}
