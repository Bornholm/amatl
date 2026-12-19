package templatefuncs

import "testing"

func TestExcludedFuncsAreRemoved(t *testing.T) {
	text := Text()
	html := HTML()

	for _, name := range []string{"env", "expandenv", "getHostByName"} {
		if _, exists := text[name]; exists {
			t.Errorf("Text: unexpected function '%s'", name)
		}

		if _, exists := html[name]; exists {
			t.Errorf("HTML: unexpected function '%s'", name)
		}
	}

	// The rest of Sprig stays, the date functions included
	for _, name := range []string{"now", "date", "upper", "default"} {
		if _, exists := text[name]; !exists {
			t.Errorf("Text: expected function '%s'", name)
		}

		if _, exists := html[name]; !exists {
			t.Errorf("HTML: expected function '%s'", name)
		}
	}
}
