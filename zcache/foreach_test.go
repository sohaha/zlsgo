package zcache_test

import (
	"strconv"
	"testing"

	"github.com/sohaha/zlsgo/zcache"
)

func BenchmarkTableForEachRaw(b *testing.B) {
	for _, size := range []int{8, 128, 4096} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			table := zcache.New(b.Name())
			table.Clear()
			b.Cleanup(table.Clear)
			for i := range size {
				table.Set(strconv.Itoa(i), i, 0)
			}
			b.ReportAllocs()
			for b.Loop() {
				table.ForEachRaw(func(string, *zcache.Item) bool { return true })
			}
		})
	}
}

func TestForEachRawSnapshot(t *testing.T) {
	table := zcache.New(t.Name())
	table.Clear()
	t.Cleanup(table.Clear)
	expected := map[string]*zcache.Item{}
	for i := range 32 {
		k := strconv.Itoa(i)
		expected[k] = table.Set(k, i, 0)
	}
	table.ForEachRaw(func(k string, v *zcache.Item) bool {
		if len(expected) == 32 {
			table.Clear()
			table.Set("after", nil, 0)
		}
		if want, ok := expected[k]; !ok || v != want {
			t.Fatalf("unexpected snapshot entry %q", k)
		}
		delete(expected, k)
		return true
	})
	if len(expected) != 0 {
		t.Fatal("incomplete snapshot")
	}
	table.Set("another", nil, 0)
	calls := 0
	table.ForEachRaw(func(string, *zcache.Item) bool { calls++; return false })
	if calls != 1 {
		t.Fatalf("got %d calls after early stop", calls)
	}
}
