package zstring_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/sohaha/zlsgo/zstring"
)

func BenchmarkMatchDomain(b *testing.B) {
	long := "https://" + strings.Repeat("edge.", 32) + "example.com"
	for _, tc := range []struct {
		name, origin, pattern string
		want                  bool
	}{
		{"ShortHit", "https://api.example.com", "https://*.example.com", true},
		{"LongHit", long, "https://*.example.com", true},
		{"ShortMiss", "https://api.example.net", "https://*.example.com", false},
		{"LongMiss", long, "https://*.example.net", false},
		{"Literal", "https://api.example.com", "https://api.example.com", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if zstring.Match(tc.origin, tc.pattern) != tc.want {
					b.Fatal(tc)
				}
			}
		})
	}
}

func TestMatchSuffixCompatibility(t *testing.T) {
	for _, tc := range []struct {
		s, p       string
		fold, want bool
	}{
		{"ab", "ab*b", false, false}, {"ab", "a*b", false, true}, {"", "*", false, true},
		{"a世界x", "a*x", false, true}, {"a\xffx", "a*x", false, true}, {"a世界", "a*界", false, true},
		{"a\xff", "a*\xff", false, false}, {`a\bx`, `a\*x`, false, true}, {`abx`, `a\*x`, false, false},
		{"abB", "a*b", true, true}, {"界aa", "界*a", false, true}, {"a界ab", "a*{ab,cd}", false, true},
		{"hello.txt", `*\.txt`, false, false},
		{`hello\.txt`, `*\.txt`, false, true},
		{"ab", `*\b`, false, false},
		{`a\b`, `*\b`, false, true},
		{"hello.txt", "*.txt", false, true},
		{"a.example.com", "*.example.com", false, true},
		{"hello.txt", `*\.txt`, true, false},
	} {
		if got := zstring.Match(tc.s, tc.p, tc.fold); got != tc.want {
			t.Errorf("Match(%q,%q,%v)=%v, want %v", tc.s, tc.p, tc.fold, got, tc.want)
		}
	}
}

func TestMatchSuffixDifferential(t *testing.T) {
	parts := []string{"", "a", "B", `\`, ".", "aa", "Bb", ".b"}
	middles := []string{"", "b", "aa", "B.", "界", "\xff", "?", "*"}
	var inputs []string
	for _, a := range parts {
		for _, m := range middles {
			for _, b := range parts {
				inputs = append(inputs, a+m+b)
			}
		}
	}
	for _, pre := range parts {
		for _, post := range parts {
			pattern := pre + "*" + post
			for fold, flags := range []string{"(?s)", "(?si)"} {
				re := regexp.MustCompile(flags + `\A` + regexp.QuoteMeta(pre) + `.*` + regexp.QuoteMeta(post) + `\z`)
				for _, s := range inputs {
					want := re.MatchString(s)
					if got := zstring.Match(s, pattern, fold != 0); got != want {
						t.Fatalf("Match(%q,%q,%v)=%v, want %v", s, pattern, fold != 0, got, want)
					}
				}
			}
		}
	}
}
