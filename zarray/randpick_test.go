package zarray_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/sohaha/zlsgo/zarray"
)

func BenchmarkRandPickN(b *testing.B) {
	for _, tc := range [][2]int{{16, 3}, {256, 5}, {4096, 5}, {4096, 128}, {256, 200}, {256, 256}} {
		size, n := tc[0], tc[1]
		b.Run(fmt.Sprintf("%d/pick%d", size, n), func(b *testing.B) {
			items := make([]int, size)
			for i := range items {
				items[i] = i
			}
			b.ReportAllocs()
			for b.Loop() {
				zarray.RandPickN(items, n)
			}
		})
	}
}

func TestRandPickNSelection(t *testing.T) {
	for _, tc := range [][2]int{{0, 3}, {5, 0}, {5, -1}, {16, 3}, {4096, 5}, {4096, 128}, {256, 200}, {5, 8}} {
		size, n := tc[0], tc[1]
		items := make([]int, size)
		for i := range items {
			items[i] = i
		}
		before := slices.Clone(items)
		for range 32 {
			got := zarray.RandPickN(items, n)
			if got == nil || len(got) != max(0, min(size, n)) || cap(got) != len(got) {
				t.Fatalf("%v: unexpected length or capacity", tc)
			}
			seen := map[int]bool{}
			for _, v := range got {
				if v < 0 || v >= size || seen[v] {
					t.Fatalf("%v: invalid index %d", tc, v)
				}
				seen[v] = true
			}
			if len(got) > 0 {
				got[0] = -1
			}
			if !slices.Equal(items, before) {
				t.Fatalf("%v: mutated input", tc)
			}
		}
	}
}
