package service

import "testing"

func TestNormalizePhone(t *testing.T) {
	ok := map[string]string{
		"+998901234567":       "+998901234567",
		"998901234567":        "+998901234567",
		"901234567":           "+998901234567",
		"+998 (90) 123-45-67": "+998901234567",
	}
	for in, want := range ok {
		got, err := NormalizePhone(in)
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "12345", "+7 901 234 56 78", "+9989012345678"} {
		if _, err := NormalizePhone(in); err != ErrInvalidPhone {
			t.Errorf("%q: want ErrInvalidPhone, got %v", in, err)
		}
	}
}
