package geocode

import "testing"

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"London, UK":   "London, GB",
		"London,uk":    "London, GB",
		"New York, NY": "New York, NY",
		"10028":        "10028",
		"UK":           "UK",
	} {
		if got := normalize(in); got != want {
			t.Errorf("normalize(%q) = %q; want %q", in, got, want)
		}
	}
}
