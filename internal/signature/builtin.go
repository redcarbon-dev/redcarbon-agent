package signature

import (
	_ "embed"
	"sync"
)

//go:embed trusted_keys.pem
var trustedKeysPEM []byte

// Builtin returns the verifier for the keys embedded in this binary at build time.
var Builtin = sync.OnceValues(func() (*Verifier, error) {
	return NewVerifier(trustedKeysPEM)
})
