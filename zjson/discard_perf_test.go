package zjson

import (
	"strings"
	"testing"
	"unsafe"
)

func TestDiscardBoundaries(t *testing.T) {
	old := Matches
	defer func() { Matches = old }()
	for _, tc := range []struct{ input, want string }{
		{"\x00\t\r\n a\xff\xfe", "\ra��"}, {`"a b//c"`, `"a b//c"`}, {"a/* unfinished", "a"}, {"/*x*///y\nz", "z"},
	} {
		got, err := Discard(tc.input)
		if err != nil || got != tc.want {
			t.Errorf("Discard(%q) = %q, %v, want %q", tc.input, got, err, tc.want)
		}
	}
	Matches = []Map{{"start": ""}, {"start": "\xff"}, {"start": "注", "end": "终"}, {"start": "注释", "end": "!"}, {"start": "�", "end": "。"}, {"start": "#"}}
	if got, _ := Discard("a注释终b\xffx。c#d"); got != "abc" {
		t.Fatalf("custom delimiters: %q", got)
	}
}

func TestDiscardPreservesStringContent(t *testing.T) {
	cases := []string{
		`{"url":"http://example.com"}`,
		`{"a":"hello world"}`,
		`{"a":"has // comment like"}`,
		`{"a":"has /* block */ like"}`,
		"{\"a\":\"tab\\there\"}",
		"{\"a\":\"line\\nbreak\"}",
		"{\"a\":\"quote\\\" and \\\\ and // /*\"}",
		`{"url":"http://example.com","note":"a b // c /* d */ keep"}`,
	}
	for _, input := range cases {
		got, err := Discard(input)
		if err != nil {
			t.Fatalf("Discard(%q) error: %v", input, err)
		}
		if got != input {
			t.Fatalf("Discard(%q) = %q, want unchanged", input, got)
		}
	}

	withOuterNoise := "{\n\t\"url\":\"http://example.com\", // c\n\t\"msg\":\"hello world /*ok*/\"\n}"
	want := "{\"url\":\"http://example.com\",\"msg\":\"hello world /*ok*/\"}"
	got, err := Discard(withOuterNoise)
	if err != nil {
		t.Fatalf("Discard outer noise error: %v", err)
	}
	if got != want {
		t.Fatalf("Discard outer noise = %q, want %q", got, want)
	}
}

func TestDiscardDetachesCleanSubstring(t *testing.T) {
	window := strings.Repeat("1234", 16384)[32:36]
	got, err := Discard(window)
	if err != nil || got != window {
		t.Fatalf("Discard(%q) = %q, %v", window, got, err)
	}
	if unsafe.StringData(got) == unsafe.StringData(window) {
		t.Fatal("result retains the input substring's backing storage")
	}
}

func BenchmarkDiscardDocument(b *testing.B) {
	for _, tc := range []struct{ name, text string }{{"plain", demo}, {"commented", "[\n" + strings.Repeat(" /* device record */ {\"city\":\"東京\",\"value\":42}, // reading\n", 40) + "{}]"}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.text)))
			for b.Loop() {
				Discard(tc.text)
			}
		})
	}
}
