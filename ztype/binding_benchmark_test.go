package ztype_test

import (
	"testing"

	"github.com/sohaha/zlsgo/ztype"
)

type Request struct {
	ID   int    `z:"id"`
	Name string `z:"name"`
	Page int    `z:"page"`
	Size int    `z:"size"`
}

func BenchmarkBinding(b *testing.B) {
	for _, tc := range []struct {
		name string
		in   map[string]interface{}
	}{
		{"exact", map[string]interface{}{"id": "7", "name": "a", "page": "3", "size": "20"}},
		{"sparse", map[string]interface{}{"id": "7"}},
		{"fallback", map[string]interface{}{"ID": "7"}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var v Request
				if err := ztype.ToStruct(tc.in, &v); err != nil || v.ID != 7 {
					b.Fatalf("%+v: %v", v, err)
				}
			}
		})
	}
	b.Run("remain", func(b *testing.B) {
		in := map[string]interface{}{"id": "7", "extra": "x"}
		b.ReportAllocs()
		for b.Loop() {
			var v struct {
				Request
				Rem map[interface{}]interface{} `z:"Rem,remain"`
			}
			if err := ztype.ToStruct(in, &v); err != nil || v.ID != 7 || len(v.Rem) != 1 || v.Rem["extra"] != "x" {
				b.Fatalf("%+v: %v", v, err)
			}
		}
	})
}
