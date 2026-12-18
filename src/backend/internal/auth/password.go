package auth

import (
	"context"
	"fmt"

	"github.com/alexedwards/argon2id"
)

// hashParams are the Argon2id parameters required by NFR-05 and ADR-003:
// 64 MiB of memory, 3 passes and 2 lanes.
var hashParams = &argon2id.Params{
	Memory:      64 * 1024,
	Iterations:  3,
	Parallelism: 2,
	SaltLength:  16,
	KeyLength:   32,
}

// maxConcurrentHashes bounds the memory held by password hashing at once,
// whatever the request rate: at most this many hashes run at the same time,
// so hashing never holds more than 4 x 64 MiB = 256 MiB.
const maxConcurrentHashes = 4

// hasher runs password hashes with bounded concurrency.
type hasher struct {
	slots chan struct{}
}

func newHasher() *hasher {
	return &hasher{slots: make(chan struct{}, maxConcurrentHashes)}
}

// acquire waits for a free hashing slot. The caller must call release.
func (h *hasher) acquire(ctx context.Context) error {
	select {
	case h.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait for password hashing slot: %w", ctx.Err())
	}
}

func (h *hasher) release() { <-h.slots }

func (h *hasher) compare(ctx context.Context, password, hash string) (bool, error) {
	if err := h.acquire(ctx); err != nil {
		return false, err
	}
	defer h.release()
	return argon2id.ComparePasswordAndHash(password, hash)
}

func (h *hasher) create(ctx context.Context, password string) (string, error) {
	if err := h.acquire(ctx); err != nil {
		return "", err
	}
	defer h.release()
	return argon2id.CreateHash(password, hashParams)
}

// needsRehash reports whether hash was created with parameters other than
// hashParams, such as the 19 MiB hashes stored before NFR-05 was applied.
func needsRehash(hash string) bool {
	params, _, _, err := argon2id.DecodeHash(hash)
	if err != nil {
		return false
	}
	return params.Memory != hashParams.Memory ||
		params.Iterations != hashParams.Iterations ||
		params.Parallelism != hashParams.Parallelism ||
		params.SaltLength != hashParams.SaltLength ||
		params.KeyLength != hashParams.KeyLength
}
