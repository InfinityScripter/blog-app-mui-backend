package files

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDetectType(t *testing.T) {
	cases := []struct {
		name string
		data string
		want string
	}{
		{name: "png", data: "\x89PNG\x0D\x0A\x1A\x0A", want: "image/png"},
		{name: "avif", data: "\x00\x00\x00\x1Cftypavif\x00\x00\x00\x00mif1avifmiaf", want: "image/avif"},
		{name: "avif after another brand", data: "\x00\x00\x00\x18ftypmif1\x00\x00\x00\x00miafavif", want: "image/avif"},
		{name: "heic", data: "\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic", want: "application/octet-stream"},
		{name: "avif outside the first box", data: "\x00\x00\x00\x10ftypheic\x00\x00\x00\x00avif", want: "application/octet-stream"},
		{name: "cut box", data: "\x00\x00\x00\x1Cftypav", want: "application/octet-stream"},
		{name: "html", data: "<html><script>alert(1)</script>", want: "text/html; charset=utf-8"},
		{name: "empty", data: "", want: "text/plain; charset=utf-8"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, detectType([]byte(tc.data)))
		})
	}
}
