package text_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Lephiziel/findrail/internal/extract/text"
)

func TestRead(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		limit       int64
		want        string
		err         error
	}{
		{"empty", "", 1, "", nil},
		{"exact limit", "abc", 3, "abc", nil},
		{"above limit", "abcd", 3, "", text.ErrTooLarge},
		{"multibyte fits", "茶", 3, "茶", nil},
		{"multibyte exceeds limit", "茶", 2, "", text.ErrTooLarge},
		{"strip one BOM", "\ufeff\ufeffx", 7, "\ufeffx", nil},
		{"BOM counts toward limit", "\ufeffx", 3, "", text.ErrTooLarge},
		{"malformed UTF-8", "a\xff", 2, "", text.ErrUnsupported},
		{"embedded NUL", "a\x00b", 3, "", text.ErrUnsupported},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := text.Read(strings.NewReader(tc.input), tc.limit)
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Errorf("Read = (%q, %v), want (%q, %v)", got, err, tc.want, tc.err)
			}
		})
	}
}

func TestReadRejectsNonpositiveLimit(t *testing.T) {
	for _, limit := range []int64{0, -1} {
		if got, err := text.Read(strings.NewReader("x"), limit); got != "" || err == nil {
			t.Errorf("Read with limit %d = (%q, %v)", limit, got, err)
		}
	}
}

type failingReader struct{ err error }

func (r failingReader) Read(p []byte) (int, error) {
	return copy(p, "partial"), r.err
}

func TestReadDiscardsBytesReturnedWithError(t *testing.T) {
	failure := errors.New("read failed")
	got, err := text.Read(failingReader{failure}, 20)
	if got != "" || !errors.Is(err, failure) {
		t.Errorf("Read = (%q, %v), want empty text and reader error", got, err)
	}
}
