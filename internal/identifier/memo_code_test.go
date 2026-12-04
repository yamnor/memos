package identifier

import "testing"

func TestMemoCode(t *testing.T) {
	if len(memoAlphabet) != 32 {
		t.Fatal("random selection requires a 32-character alphabet")
	}
	for range 100 {
		if code := NewMemoCode(); !ValidMemoCode(code) {
			t.Fatalf("invalid generated code %q", code)
		}
	}
	for _, code := range []string{"000001", "ab1xyz", "a0cdef", "abcdeo", "abcdel", "ABCDEF", "abcd", "abcdefg"} {
		if ValidMemoCode(code) {
			t.Errorf("accepted %q", code)
		}
	}
}
