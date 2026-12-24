package httpapi

import "testing"

func TestPartnerInitials(t *testing.T) {
	cases := map[string]string{
		"Bontus Logistics":           "BL",
		"bontus logistics nigeria":   "BL",
		"Swift":                      "SW",
		"A":                          "A",
		"  North   Star  Carriers  ": "NS",
		"GIG Logistics":              "GL",
		"":                           "",
	}
	for name, want := range cases {
		if got := partnerInitials(name); got != want {
			t.Errorf("partnerInitials(%q) = %q, want %q", name, got, want)
		}
	}
}
