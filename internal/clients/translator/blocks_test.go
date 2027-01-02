package translator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSplitBlocks(t *testing.T) {
	long := strings.Repeat("а", 12)

	cases := []struct {
		name string
		text string
		want []string
	}{
		{name: "empty", text: "", want: []string{""}},
		{name: "short text stays whole", text: "<p>а</p>", want: []string{"<p>а</p>"}},
		{name: "a closing tag stays with its block", text: "<p>абвг</p><p>дежз</p>", want: []string{"<p>абвг</p>", "<p>дежз</p>"}},
		{name: "small blocks share a chunk", text: "<p>а</p><P>б</P><p>вгд</p>", want: []string{"<p>а</p>", "<P>б</P>", "<p>вгд</p>"}},
		{name: "empty lines of Markdown", text: "абвг\n\nде\n\nжзик", want: []string{"абвг\n\nде\n\n", "жзик"}},
		{name: "a block without borders stays whole", text: long + "\n\nб", want: []string{long + "\n\n", "б"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			chunks := splitBlocks(tc.text, 12)

			require.Equal(t, tc.want, chunks)
			require.Equal(t, tc.text, strings.Join(chunks, ""))
		})
	}
}
