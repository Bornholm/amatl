package markdown

import "bytes"

// CodeFence returns the fence to write around the given code: one backtick
// more than the longest fence that opens one of its lines, which would close
// the block otherwise.
func CodeFence(code []byte) []byte {
	length := len(CodeBlockChars)

	for line := range bytes.Lines(code) {
		line = bytes.TrimLeft(line, " \t")
		run := len(line) - len(bytes.TrimLeft(line, "`"))
		length = max(length, run+1)
	}

	return bytes.Repeat([]byte("`"), length)
}
