package services

import (
	"errors"
	"testing"
)

func TestNormalizeMacAddress(t *testing.T) {
	valid := map[string]string{
		"aa:bb:cc:dd:ee:ff":    "aa:bb:cc:dd:ee:ff",
		"AA:BB:CC:DD:EE:FF":    "aa:bb:cc:dd:ee:ff",
		"AA-BB-CC-DD-EE-FF":    "aa:bb:cc:dd:ee:ff",
		"aabb.ccdd.eeff":       "aa:bb:cc:dd:ee:ff",
		"AABBCCDDEEFF":         "aa:bb:cc:dd:ee:ff",
		"  aa:bb:cc:dd:ee:ff ": "aa:bb:cc:dd:ee:ff",
	}

	for input, want := range valid {
		got, err := normalizeMacAddress(input)
		if err != nil || got != want {
			t.Errorf("normalizeMacAddress(%q) = %q, %v; want %q", input, got, err, want)
		}
	}

	invalid := []string{
		"893294857",
		"aabbccddeefg",
		"aa:bb:cc:dd:ee",
		"aa:bb:cc:dd:ee:ff:00:11",
		"zz:zz:zz:zz:zz:zz",
	}

	for _, input := range invalid {
		if _, err := normalizeMacAddress(input); !errors.Is(err, ErrInvalidMacAddress) {
			t.Errorf("normalizeMacAddress(%q) error = %v; want ErrInvalidMacAddress", input, err)
		}
	}
}
