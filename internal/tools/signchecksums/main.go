// Command signchecksums writes the signature envelope of a release's checksums file.
//
// GoReleaser runs it from the signs pipe:
//
//	go run ./internal/tools/signchecksums <checksums file> <signature file>
//
// The signing keys come from the CHECKSUMS_SIGNING_KEY environment variable, as one or more
// PEM blocks (ECDSA P-384). It refuses a key the agent being released does not trust, so a
// release can never carry a signature its own agents would reject. It never prints the key.
package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"pkg.redcarbon.ai/internal/signature"
)

const keyEnv = "CHECKSUMS_SIGNING_KEY"

func main() {
	if err := run(os.Args[1:], os.Getenv(keyEnv)); err != nil {
		slog.Error("Signing the checksums file failed", "err", err)
		os.Exit(1)
	}
}

func run(args []string, pemKeys string) error {
	if len(args) != 2 {
		return errors.New("usage: signchecksums <checksums file> <signature file>")
	}

	if pemKeys == "" {
		return fmt.Errorf("%s is not set", keyEnv)
	}

	keys, err := signature.ParsePrivateKeys([]byte(pemKeys))
	if err != nil {
		return err
	}

	trusted, err := signature.Builtin()
	if err != nil {
		return fmt.Errorf("parsing the embedded trusted keys: %w", err)
	}

	for _, key := range keys {
		kid, err := signature.KeyID(&key.PublicKey)
		if err != nil {
			return err
		}

		if !trusted.Trusts(kid) {
			return fmt.Errorf("key %s is not in internal/signature/trusted_keys.pem: add its public key there and release first", kid)
		}
	}

	checksums, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}

	envelope, err := signature.Sign(checksums, keys...)
	if err != nil {
		return err
	}

	if err := os.WriteFile(args[1], envelope, 0o644); err != nil {
		return err
	}

	slog.Info("Signed the checksums file", "file", args[0], "signatures", len(keys))

	return nil
}
