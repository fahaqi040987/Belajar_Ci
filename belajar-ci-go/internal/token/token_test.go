package token

import "testing"

func TestAlnumUniquenessAndCharset(t *testing.T) {
	seen := make(map[string]bool, 500)
	for i := 0; i < 500; i++ {
		tok := Alnum(8)
		if len(tok) != 8 {
			t.Fatalf("panjang token salah: %q", tok)
		}
		for _, r := range tok {
			if !contains(alnum, byte(r)) {
				t.Fatalf("karakter %q tidak ada di charset", r)
			}
		}
		if seen[tok] {
			t.Fatalf("token duplikat: %q", tok)
		}
		seen[tok] = true
	}
}

func TestHexLength(t *testing.T) {
	if got := len(Hex(16)); got != 32 {
		t.Fatalf("Hex(16) harus 32 karakter, dapat %d", got)
	}
}

func contains(set string, b byte) bool {
	for i := 0; i < len(set); i++ {
		if set[i] == b {
			return true
		}
	}
	return false
}
