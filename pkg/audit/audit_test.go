package audit

import "testing"

func TestHostOnly(t *testing.T) {
	cases := map[string]string{
		"[::1]:50549":   "::1",
		"10.0.0.5:1234": "10.0.0.5",
		"10.0.0.5":      "10.0.0.5",
		"":              "",
	}
	for in, want := range cases {
		if got := hostOnly(in); got != want {
			t.Errorf("hostOnly(%q) = %q, want %q", in, got, want)
		}
	}
}
