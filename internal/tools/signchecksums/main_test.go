package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pkg.redcarbon.ai/internal/signature"
)

func keyPair(t *testing.T) (privatePEM string, publicPEM []byte) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)

	der, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)

	pub, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)

	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pub})
}

func trust(t *testing.T, publicPEM []byte) *signature.Verifier {
	t.Helper()

	v, err := signature.NewVerifier(publicPEM)
	require.NoError(t, err)

	prev := signature.Builtin
	signature.Builtin = func() (*signature.Verifier, error) { return v, nil }
	t.Cleanup(func() { signature.Builtin = prev })

	return v
}

func checksumsFile(t *testing.T) (in, out string, content []byte) {
	t.Helper()

	dir := t.TempDir()
	in, out = filepath.Join(dir, "redcarbon_1.2.3_checksums.txt"), filepath.Join(dir, "redcarbon_1.2.3_checksums.txt.sig")
	content = []byte("aaaa  redcarbon_1.2.3_linux_amd64.tar.gz\n")
	require.NoError(t, os.WriteFile(in, content, 0o644))

	return in, out, content
}

func TestRunSignsWithTrustedKey(t *testing.T) {
	priv, pub := keyPair(t)
	v := trust(t, pub)
	in, out, content := checksumsFile(t)

	require.NoError(t, run([]string{in, out}, priv))

	env, err := os.ReadFile(out)
	require.NoError(t, err)
	_, err = v.Verify(content, env)
	assert.NoError(t, err)
}

func TestRunRefusesKeyTheReleaseDoesNotTrust(t *testing.T) {
	priv, _ := keyPair(t)
	_, otherPub := keyPair(t)
	trust(t, otherPub)
	in, out, _ := checksumsFile(t)

	err := run([]string{in, out}, priv)

	assert.ErrorContains(t, err, "is not in internal/signature/trusted_keys.pem")
	assert.NoFileExists(t, out)
}

func TestRunNeverLeaksTheKey(t *testing.T) {
	priv, pub := keyPair(t)
	trust(t, pub)

	for name, key := range map[string]string{
		"missing":   "",
		"corrupted": priv[:len(priv)/2] + "x" + priv[len(priv)/2:],
	} {
		t.Run(name, func(t *testing.T) {
			in, out, _ := checksumsFile(t)

			err := run([]string{in, out}, key)

			require.Error(t, err)
			assert.NotContains(t, err.Error(), "PRIVATE KEY")
			assert.NoFileExists(t, out)
		})
	}
}
