package markdown

import "testing"

func TestCodeFence(t *testing.T) {
	testCases := map[string]string{
		"":                                "```",
		"a := 1\n":                        "```",
		"use ``` inline\n":                "```",
		"``\n":                            "```",
		"```go\nx\n```\n":                 "````",
		"- item\n\n  ```go\n  x\n  ```\n": "````",
		"````markdown\n```\n````\n":       "`````",
	}

	for code, expected := range testCases {
		if g := string(CodeFence([]byte(code))); g != expected {
			t.Errorf("CodeFence(%q): expected %q, got %q", code, expected, g)
		}
	}
}
