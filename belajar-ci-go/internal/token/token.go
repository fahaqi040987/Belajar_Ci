// Package token menyediakan generator token acak yang aman (crypto/rand).
package token

import (
	"crypto/rand"
	"encoding/hex"
	"math/big"
)

const alnum = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // tanpa I, O, 0, 1 agar tidak ambigu

// Hex mengembalikan n byte acak dalam bentuk hex (2n karakter).
func Hex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand gagal: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// Alnum mengembalikan string acak sepanjang n karakter alfanumerik upper-case.
func Alnum(n int) string {
	out := make([]byte, n)
	max := big.NewInt(int64(len(alnum)))
	for i := range out {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			panic("crypto/rand gagal: " + err.Error())
		}
		out[i] = alnum[idx.Int64()]
	}
	return string(out)
}
