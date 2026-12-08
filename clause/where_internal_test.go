package clause

import "testing"

func TestContainsAndOr(t *testing.T) {
	for sql, want := range map[string]bool{
		"a = ? OR b = ?":      true,
		"a = ? or\nb = ?":     true,
		"a = ?\tAND\tb = ?":   true,
		"a = ?\r\nAND b = ?":  true,
		"brand = ?":           false,
		"a = ? ORDER":         false,
		"origin = ?\nANDROID": false,
		"OR a = ?":            false,
		"a = ? AND":           false,
	} {
		if got := containsAndOr(sql); got != want {
			t.Errorf("containsAndOr(%q) = %v, want %v", sql, got, want)
		}
	}
}
