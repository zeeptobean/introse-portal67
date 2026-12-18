package auth

import (
	"testing"

	"github.com/alexedwards/argon2id"
)

func TestNeedsRehash(t *testing.T) {
	legacy := "$argon2id$v=19$m=65536,t=1,p=20$7Q2+UCMMTnRoU8iL/1rs5A$pmL/C19I/192haTGERtuJtlJfTzPcb0fyMrD96abRtk"
	if !needsRehash(legacy) {
		t.Error("needsRehash(64 MiB hash) = false, want true")
	}
	current, err := newHasher().create(t.Context(), "portal67")
	if err != nil {
		t.Fatal(err)
	}
	if needsRehash(current) {
		t.Error("needsRehash(current hash) = true, want false")
	}
	if needsRehash("not a hash") {
		t.Error("needsRehash(invalid) = true, want false")
	}
}

// TestHashParamsMatchNFR05 covers TC-43: stored passwords use Argon2id with
// 64 MiB of memory, 3 iterations and 2 threads.
func TestHashParamsMatchNFR05(t *testing.T) {
	hash, err := newHasher().create(t.Context(), "portal67")
	if err != nil {
		t.Fatal(err)
	}
	params, _, _, err := argon2id.DecodeHash(hash)
	if err != nil {
		t.Fatal(err)
	}
	if params.Memory != 64*1024 || params.Iterations != 3 || params.Parallelism != 2 {
		t.Errorf("hash params = m=%d t=%d p=%d, want m=65536 t=3 p=2",
			params.Memory, params.Iterations, params.Parallelism)
	}
}
