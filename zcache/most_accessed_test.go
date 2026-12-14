package zcache_test

import (
	"fmt"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/sohaha/zlsgo/zcache"
)

func TestTableMostAccessed(t *testing.T) {
	table := zcache.New(t.Name(), true)
	table.Clear()
	t.Cleanup(table.Clear)
	if got := table.MostAccessed(3); got != nil {
		t.Fatalf("empty ranking = %v", got)
	}
	items := make([]*zcache.Item, 64)
	for i := range items {
		key := strconv.Itoa(i)
		items[i] = table.Set(key, i, 0)
		for range i {
			if _, err := table.GetT(key); err != nil {
				t.Fatal(err)
			}
		}
	}
	slices.Reverse(items)
	for _, count := range []int64{-1, 0, 1, 10, 32, 33, 64, 100, 1<<63 - 1} {
		got := table.MostAccessed(count)
		want := items[:min(max(count, 0), int64(len(items)))]
		if !slices.Equal(got, want) || (len(want) == 0 && got != nil) {
			t.Fatalf("MostAccessed(%d) = %v, want %v", count, got, want)
		}
	}
}

func TestTableMostAccessedConcurrent(t *testing.T) {
	table := zcache.New(t.Name(), true)
	table.Clear()
	t.Cleanup(table.Clear)
	item := table.Set("hot", nil, 0)
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 1000 {
			if _, err := table.GetT("hot"); err != nil {
				t.Error(err)
			}
		}
	})
	for range 1000 {
		if got := table.MostAccessed(1); len(got) != 1 || got[0] != item {
			t.Errorf("wrong ranking: %v", got)
			break
		}
	}
	wg.Wait()
	if got := item.AccessCount(); got != 1000 {
		t.Fatalf("access count = %d, want 1000", got)
	}
}

func BenchmarkTableMostAccessed(b *testing.B) {
	for _, tc := range []struct{ entries, limit int }{{32, 10}, {4096, 10}, {4096, 32}, {4096, 4096}} {
		b.Run(fmt.Sprintf("entries%d/top%d", tc.entries, tc.limit), func(b *testing.B) {
			table := zcache.New(b.Name(), true)
			table.Clear()
			b.Cleanup(table.Clear)
			for i := range tc.entries {
				key := "account:" + strconv.Itoa(i)
				table.Set(key, i, 0)
				hits := i % 11
				if i%79 == 0 {
					hits += 100 + i%31
				}
				for range hits {
					if _, err := table.GetT(key); err != nil {
						b.Fatal(err)
					}
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				if got := table.MostAccessed(int64(tc.limit)); len(got) != tc.limit {
					b.Fatalf("ranking length = %d, want %d", len(got), tc.limit)
				}
			}
		})
	}
}
