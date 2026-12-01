//go:build unix
// +build unix

package utils

import (
	"testing"
)

func TestSourceDir(t *testing.T) {
	cases := []struct {
		file string
		want string
	}{
		{
			file: "/Users/name/go/pkg/mod/github.com/ormy-go/ormy@v1.2.3/utils/utils.go",
			want: "/Users/name/go/pkg/mod/github.com/ormy-go/",
		},
		{
			file: "/go/work/proj/ormy/utils/utils.go",
			want: "/go/work/proj/ormy/",
		},
		{
			file: "/go/work/proj/ormy_alias/utils/utils.go",
			want: "/go/work/proj/ormy_alias/",
		},
		{
			file: "/go/work/proj/my.ormy-go/ormy@v1.2.3/utils/utils.go",
			want: "/go/work/proj/my.ormy-go/ormy@v1.2.3/",
		},
	}
	for _, c := range cases {
		s := sourceDir(c.file)
		if s != c.want {
			t.Fatalf("%s: expected %s, got %s", c.file, c.want, s)
		}
	}
}
