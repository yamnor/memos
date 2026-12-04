package identifier

import (
	"crypto/rand"
	"strings"
)

const memoAlphabet = "23456789abcdefghijkmnpqrstuvwxyz"

func NewMemoCode() string {
	var code [6]byte
	rand.Read(code[:])
	for i, b := range code {
		// The alphabet contains exactly 32 characters.
		code[i] = memoAlphabet[b%32]
	}
	return string(code[:])
}

func ValidMemoCode(code string) bool {
	return len(code) == 6 && strings.Trim(code, memoAlphabet) == ""
}
