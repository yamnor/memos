package identifier

import (
	"math"
	"testing"
)

func TestMemoCode(t *testing.T) {
	for _, id := range []int32{1, 35, 36, 1296, math.MaxInt32} {
		code := MemoCode(id)
		if got, ok := ParseMemoCode(code); !ok || got != id || len(code) != 6 {
			t.Fatalf("round trip %d through %q returned %d, %v", id, code, got, ok)
		}
	}
	for _, code := range []string{"000000", "1", "00000A", "-00001", "+00001", "zzzzzz"} {
		if _, ok := ParseMemoCode(code); ok {
			t.Errorf("accepted invalid code %q", code)
		}
	}
}
