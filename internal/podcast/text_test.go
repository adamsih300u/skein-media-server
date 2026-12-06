package podcast

import "testing"

func TestPlainText(t *testing.T) {
	for in, want := range map[string]string{
		"":                                 "",
		"plain":                            "plain",
		"<p>One</p><p>Two &amp; three</p>": "One\n\nTwo & three",
		"Wanna see a trick?<br><br><em>Support</em> us at <a href=\"http://x/\" target=\"_blank\">x.org</a>.": "Wanna see a trick?\n\nSupport us at x.org.",
		"a <b>bold</b> move":           "a bold move",
		"  lots   of\t space  ":        "lots of space",
		"1 < 2 and 3 > 2":              "1 < 2 and 3 > 2",
		"<script>alert(1)</script>hi":  "alert(1)hi", // tags are removed; the result is only ever shown as text
		"&lt;b&gt;not a tag&lt;/b&gt;": "<b>not a tag</b>",
		"<br/>\n\n\n<br />x":           "x",
	} {
		if got := plainText(in); got != want {
			t.Errorf("plainText(%q) = %q, want %q", in, got, want)
		}
	}
}
