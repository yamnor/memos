package identifier

import (
	"fmt"
	"strconv"
)

// MemoCode encodes a positive int32 primary key in six lowercase base-36 digits.
func MemoCode(id int32) string {
	return fmt.Sprintf("%06s", strconv.FormatInt(int64(id), 36))
}

func ParseMemoCode(code string) (int32, bool) {
	if len(code) != 6 {
		return 0, false
	}
	id, err := strconv.ParseInt(code, 36, 32)
	return int32(id), err == nil && id > 0 && MemoCode(int32(id)) == code
}
