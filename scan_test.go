package ormy

import (
	"slices"
	"testing"
)

func TestMatchReturned(t *testing.T) {
	cases := []struct {
		name            string
		inputs, results []string
		want            []int
	}{
		{"nothing skipped", []string{"", ""}, []string{"1", "2"}, []int{0, 1}},
		{"keys returned out of order", []string{"7", "3"}, []string{"3", "7"}, []int{1, 0}},
		{"no key returned, nothing skipped", []string{"a", "b"}, []string{"", ""}, []int{0, 1}},
		{"no key returned, a row skipped", []string{"a", "b"}, []string{""}, []int{-1}},
		{"own key skipped", []string{"1", ""}, []string{"6"}, []int{1}},
		{"keyless row skipped", []string{"", ""}, []string{"6"}, []int{-1}},
		{"own key inserted, keyless row skipped", []string{"5", ""}, []string{"5"}, []int{0}},
		{"own key and one of two keyless rows inserted", []string{"5", "", ""}, []string{"5", "6"}, []int{0, -1}},
	}
	for _, c := range cases {
		if got := matchReturned(c.inputs, c.results); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
