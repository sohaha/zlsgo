package ztype

import (
	"reflect"
	"testing"
)

func TestMapGetPathCompatibility(t *testing.T) {
	m := Map{"": "empty", "a.b": "literal", "a": Map{"b": "nested"}, `a\b`: 7, `tail\`: 8, "items": []string{"first"}, "0": "zero"}
	for _, tc := range []struct {
		path  string
		exact bool
		want  interface{}
	}{
		{"", false, m}, {"...", false, m}, {"", true, "empty"}, {"a.b", false, "nested"}, {".a..b.", false, "nested"}, {"a.b", true, "literal"}, {`a\.b`, false, "literal"}, {`a\\b`, false, 7}, {`tail\`, false, 8}, {"0", false, "zero"}, {"items.0", false, "first"}, {"items.-1", false, nil}, {"missing", false, nil},
	} {
		if got := m.Get(tc.path, tc.exact).Value(); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Get(%q,%v) = %#v, want %#v", tc.path, tc.exact, got, tc.want)
		}
	}
}

func BenchmarkMapGetPath(b *testing.B) {
	m := Map{"id": 42, "items": []interface{}{map[string]interface{}{"id": 42}}, "legacy.id": 42}
	for _, tc := range []struct{ name, path string }{{"Field", "id"}, {"Nested", "items.0.id"}, {"Escaped", `legacy\.id`}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if m.Get(tc.path).Int() != 42 {
					b.Fatal(tc.path)
				}
			}
		})
	}
}
