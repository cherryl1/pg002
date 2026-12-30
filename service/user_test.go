package service

import (
	"strings"
	"testing"
)

func TestNormalizeNickname(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		err         error
	}{
		{"", "", ErrInvalidNickname},
		{"  \t　", "", ErrInvalidNickname},
		{"　小 樱 \n", "小 樱", nil},
		{" " + strings.Repeat("樱", 20), strings.Repeat("樱", 20), nil},
		{strings.Repeat("樱", 21), "", ErrInvalidNickname},
	} {
		got, err := normalizeNickname(tc.input)
		if got != tc.want || err != tc.err {
			t.Errorf("normalizeNickname(%q) = %q, %v", tc.input, got, err)
		}
	}
}
