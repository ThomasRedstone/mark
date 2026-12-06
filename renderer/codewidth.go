package renderer

import (
	"strings"
	"unicode/utf8"
)

// Code block widths, set by --code-block-width and per block by a fence
// option. Confluence draws a code macro with no breakoutMode at the narrow
// page width, so long lines scroll sideways; readers then drag the block
// wider in the editor, and that edit is page drift the next sync has to
// deal with. Setting the editor's own presets avoids it.
const (
	CodeBlockWidthAuto   = "auto"
	CodeBlockWidthNarrow = "narrow"
	CodeBlockWidthWide   = "wide"
	CodeBlockWidthFull   = "full-width"
)

// CodeBlockWidths lists the values --code-block-width accepts.
var CodeBlockWidths = []string{CodeBlockWidthAuto, CodeBlockWidthNarrow, CodeBlockWidthWide, CodeBlockWidthFull}

// AutoFullWidthColumns is the longest line, in characters, that auto still
// renders wide; a block with a longer line is full-width.
const AutoFullWidthColumns = 100

// codeBlockWidthOption maps a fence option to a width, or "" when the option
// is not a width.
func codeBlockWidthOption(option string) string {
	switch option {
	case CodeBlockWidthNarrow:
		return CodeBlockWidthNarrow
	case CodeBlockWidthWide:
		return CodeBlockWidthWide
	case CodeBlockWidthFull, "full":
		return CodeBlockWidthFull
	}
	return ""
}

// breakoutMode returns the code macro's breakoutMode parameter for a width
// and the block's text, or "" for none (narrow, or an unset width).
func breakoutMode(width, text string) string {
	switch width {
	case CodeBlockWidthWide:
		return "wide"
	case CodeBlockWidthFull:
		return "full-width"
	case CodeBlockWidthAuto:
		if longestLine(text) > AutoFullWidthColumns {
			return "full-width"
		}
		return "wide"
	}
	return ""
}

// longestLine returns the length in characters of the longest line in text,
// counting a tab as four.
func longestLine(text string) int {
	longest := 0
	for _, line := range strings.Split(text, "\n") {
		n := utf8.RuneCountInString(line) + 3*strings.Count(line, "\t")
		if n > longest {
			longest = n
		}
	}
	return longest
}
