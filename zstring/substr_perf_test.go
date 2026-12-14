package zstring

import (
	"math"
	"strings"
	"testing"
)

func TestSubstrRuneBoundaries(t *testing.T) {
	s := "\xf0\x9f世\x80a界"
	for _, tc := range []struct {
		start, length int
		want          string
	}{
		{1, 2, "\x9f世"}, {-3, 2, "\x80a"}, {math.MinInt, -2, "\xf0\x9f世\x80"}, {math.MaxInt, math.MaxInt, ""},
	} {
		if got := Substr(s, tc.start, tc.length, 42); got != tc.want {
			t.Errorf("Substr(%d,%d) = %q, want %q", tc.start, tc.length, got, tc.want)
		}
	}
}

func BenchmarkSubstrWindow(b *testing.B) {
	text := strings.Repeat("订单 completed: café 東京\n", 80)
	for _, tc := range []struct {
		name          string
		start, length int
	}{{"preview", 0, 48}, {"middle", 600, 100}, {"suffix", -48, 48}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Substr(text, tc.start, tc.length)
			}
		})
	}
}
