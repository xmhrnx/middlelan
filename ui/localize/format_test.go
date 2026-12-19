package localize

import (
	"testing"
)

func TestFormat(t *testing.T) {
	cases := map[string]string{
		FormatBytes(0): "0 B", FormatBytes(999): "999 B", FormatBytes(1500): "1.5 KB",
		FormatBytes(2_500_000_000): "2.5 GB", FormatRate(125_000): "1.0 Mbps", FormatRate(0): "0 bps",
		EndpointLabel("::1", 80): "[::1]:80", EndpointLabel("1.2.3.4", 443): "1.2.3.4:443",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
}

func TestFormatCount(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -4500: "-4,500"} {
		if got := FormatCount(n); got != want {
			t.Errorf("%d: %q, want %q", n, got, want)
		}
	}
}
