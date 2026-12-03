package signature

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var checksums = []byte("aaaa  redcarbon_1.2.3_linux_amd64.tar.gz\n")

func newKey(t *testing.T, curve elliptic.Curve) *ecdsa.PrivateKey {
	t.Helper()

	key, err := ecdsa.GenerateKey(curve, rand.Reader)
	require.NoError(t, err)

	return key
}

func publicPEM(t *testing.T, keys ...*ecdsa.PrivateKey) []byte {
	t.Helper()

	out := []byte("# comment lines are ignored\n")

	for _, key := range keys {
		der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
		require.NoError(t, err)
		out = append(out, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})...)
	}

	return out
}

func verifier(t *testing.T, keys ...*ecdsa.PrivateKey) *Verifier {
	t.Helper()

	v, err := NewVerifier(publicPEM(t, keys...))
	require.NoError(t, err)

	return v
}

func kid(t *testing.T, key *ecdsa.PrivateKey) string {
	t.Helper()

	id, err := KeyID(&key.PublicKey)
	require.NoError(t, err)

	return id
}

func TestVerifyAcceptsValidSignature(t *testing.T) {
	key := newKey(t, elliptic.P384())
	env, err := Sign(checksums, key)
	require.NoError(t, err)

	got, err := verifier(t, key).Verify(checksums, env)

	require.NoError(t, err)
	assert.Equal(t, kid(t, key), got)
}

func TestVerifyRejectsInvalidSignature(t *testing.T) {
	key := newKey(t, elliptic.P384())
	env, err := Sign(checksums, key)
	require.NoError(t, err)

	t.Run("tampered checksums", func(t *testing.T) {
		_, err := verifier(t, key).Verify(append([]byte("bbbb  evil.tar.gz\n"), checksums...), env)
		assert.ErrorContains(t, err, "invalid signature")
	})

	t.Run("signature from another key under a trusted kid", func(t *testing.T) {
		forged, err := Sign(checksums, newKey(t, elliptic.P384()))
		require.NoError(t, err)

		var e Envelope
		require.NoError(t, json.Unmarshal(forged, &e))
		e.Signatures[0].Kid = kid(t, key)
		forged, err = json.Marshal(e)
		require.NoError(t, err)

		_, err = verifier(t, key).Verify(checksums, forged)
		assert.ErrorContains(t, err, "invalid signature")
	})

	t.Run("malformed signature", func(t *testing.T) {
		bad, err := json.Marshal(Envelope{Version: Version, Signatures: []Entry{{Alg: AlgECDSAP384SHA384, Kid: kid(t, key), Sig: "!!"}}})
		require.NoError(t, err)

		_, err = verifier(t, key).Verify(checksums, bad)
		assert.ErrorContains(t, err, "malformed signature")
	})

	t.Run("not an envelope", func(t *testing.T) {
		_, err := verifier(t, key).Verify(checksums, []byte("-----BEGIN PGP SIGNATURE-----"))
		assert.ErrorContains(t, err, "decoding signature envelope")
	})

	t.Run("unsupported version", func(t *testing.T) {
		var e Envelope
		require.NoError(t, json.Unmarshal(env, &e))
		e.Version = 2
		bumped, err := json.Marshal(e)
		require.NoError(t, err)

		_, err = verifier(t, key).Verify(checksums, bumped)
		assert.ErrorContains(t, err, "unsupported signature envelope version 2")
	})

	t.Run("no signatures", func(t *testing.T) {
		_, err := verifier(t, key).Verify(checksums, []byte(`{"version":1,"signatures":[]}`))
		assert.ErrorContains(t, err, "no signature with a supported algorithm")
	})
}

func TestVerifyRejectsUnknownKid(t *testing.T) {
	trusted := newKey(t, elliptic.P384())
	env, err := Sign(checksums, newKey(t, elliptic.P384()))
	require.NoError(t, err)

	_, err = verifier(t, trusted).Verify(checksums, env)

	assert.ErrorContains(t, err, "untrusted key")
}

func TestVerifyWithoutTrustedKeys(t *testing.T) {
	key := newKey(t, elliptic.P384())
	env, err := Sign(checksums, key)
	require.NoError(t, err)

	v := verifier(t)
	_, err = v.Verify(checksums, env)

	assert.True(t, v.Empty())
	assert.ErrorIs(t, err, ErrNoTrustedKeys)
}

// A future release adds a post-quantum entry next to the ECDSA one: agents that do not
// implement it must still verify the entry they know.
func TestVerifyIgnoresUnsupportedAlgorithms(t *testing.T) {
	key := newKey(t, elliptic.P384())
	env, err := Sign(checksums, key)
	require.NoError(t, err)

	var e Envelope
	require.NoError(t, json.Unmarshal(env, &e))
	e.Signatures = append([]Entry{{Alg: "ml-dsa-87", Kid: "pq-key", Sig: "AAAA"}}, e.Signatures...)
	env, err = json.Marshal(e)
	require.NoError(t, err)

	got, err := verifier(t, key).Verify(checksums, env)

	require.NoError(t, err)
	assert.Equal(t, kid(t, key), got)

	_, err = verifier(t, key).Verify(checksums, []byte(`{"version":1,"signatures":[{"alg":"ml-dsa-87","kid":"pq-key","sig":"AAAA"}]}`))
	assert.ErrorContains(t, err, "no signature with a supported algorithm")
}

// During a rotation the release is signed with the old and the new key, and agents
// trusting either one accept it.
func TestVerifyDuringRotation(t *testing.T) {
	oldKey, newK := newKey(t, elliptic.P384()), newKey(t, elliptic.P384())
	env, err := Sign(checksums, oldKey, newK)
	require.NoError(t, err)

	for name, v := range map[string]*Verifier{
		"old agent":    verifier(t, oldKey),
		"new agent":    verifier(t, newK),
		"both trusted": verifier(t, oldKey, newK),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := v.Verify(checksums, env)
			assert.NoError(t, err)
		})
	}
}

func TestOnlyP384Keys(t *testing.T) {
	p256 := newKey(t, elliptic.P256())

	_, err := NewVerifier(publicPEM(t, p256))
	assert.ErrorContains(t, err, "ECDSA P-384")

	_, err = Sign(checksums, p256)
	assert.ErrorContains(t, err, "ECDSA P-384")

	der, err := x509.MarshalPKCS8PrivateKey(p256)
	require.NoError(t, err)
	_, err = ParsePrivateKeys(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	assert.ErrorContains(t, err, "ECDSA P-384")
}

func TestParsePrivateKeys(t *testing.T) {
	a, b := newKey(t, elliptic.P384()), newKey(t, elliptic.P384())
	pkcs8, err := x509.MarshalPKCS8PrivateKey(a)
	require.NoError(t, err)
	sec1, err := x509.MarshalECPrivateKey(b)
	require.NoError(t, err)

	keys, err := ParsePrivateKeys(append(
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: sec1})...,
	))
	require.NoError(t, err)
	require.Len(t, keys, 2)
	assert.True(t, a.Equal(keys[0]))
	assert.True(t, b.Equal(keys[1]))

	_, err = ParsePrivateKeys([]byte("not a key"))
	assert.ErrorContains(t, err, "no PEM private key found")

	_, err = ParsePrivateKeys(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("garbage")}))
	assert.EqualError(t, err, "signing key is not a valid private key")
}

func TestBuiltinKeysParse(t *testing.T) {
	_, err := Builtin()
	require.NoError(t, err, "internal/signature/trusted_keys.pem must hold only ECDSA P-384 PUBLIC KEY blocks")
}
