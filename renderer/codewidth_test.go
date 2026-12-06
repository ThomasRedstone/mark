package renderer

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBreakoutMode(t *testing.T) {
	short := "echo hello\necho world"
	atLimit := strings.Repeat("x", AutoFullWidthColumns)
	overLimit := "short\n" + strings.Repeat("x", AutoFullWidthColumns+1)
	tabbed := strings.Repeat("\t", 25) + "x" // 25 tabs count as 100, plus one

	cases := []struct {
		width, text, want string
	}{
		{"", short, ""},
		{CodeBlockWidthNarrow, overLimit, ""},
		{CodeBlockWidthWide, overLimit, "wide"},
		{CodeBlockWidthFull, short, "full-width"},
		{CodeBlockWidthAuto, short, "wide"},
		{CodeBlockWidthAuto, atLimit, "wide"},
		{CodeBlockWidthAuto, overLimit, "full-width"},
		{CodeBlockWidthAuto, tabbed, "full-width"},
		{CodeBlockWidthAuto, strings.Repeat("é", AutoFullWidthColumns), "wide"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, breakoutMode(c.width, c.text), "width %q, text %q", c.width, c.text)
	}
}

func TestCodeBlockWidthOption(t *testing.T) {
	assert.Equal(t, CodeBlockWidthWide, codeBlockWidthOption("wide"))
	assert.Equal(t, CodeBlockWidthFull, codeBlockWidthOption("full-width"))
	assert.Equal(t, CodeBlockWidthFull, codeBlockWidthOption("full"))
	assert.Equal(t, CodeBlockWidthNarrow, codeBlockWidthOption("narrow"))
	assert.Equal(t, "", codeBlockWidthOption("midnight"))
	assert.Equal(t, "", codeBlockWidthOption("auto"))
}
