package zarray_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/sohaha/zlsgo/zarray"
)

func TestArrayInsertRemove(t *testing.T) {
	t.Run("grow and remove overlapping range", func(t *testing.T) {
		arr := zarray.NewArray(4)
		arr.Push(1, 2, 3, 4)
		if err := arr.Add(1, 0); err != nil {
			t.Fatal(err)
		}
		if got := arr.CapLength(); got != 8 {
			t.Fatalf("capacity after insertion = %d, want 8", got)
		}
		removed, err := arr.Remove(1, 3)
		if err != nil || !slices.Equal(removed, []any{0, 2, 3}) {
			t.Fatalf("Remove returned %v, %v", removed, err)
		}
		removed[0] = 100
		if got := arr.Raw(); !slices.Equal(got, []any{1, 4}) {
			t.Fatalf("contents after removal = %v, want [1 4]", got)
		}
		if got := arr.CapLength(); got != 4 {
			t.Fatalf("capacity after removal = %d, want 4", got)
		}
	})

	t.Run("remove range without shrinking", func(t *testing.T) {
		arr := zarray.NewArray(8)
		arr.Push(1, 2, 3, 4, 5, 6, 7)
		removed, err := arr.Remove(1, 4)
		if err != nil || !slices.Equal(removed, []any{2, 3, 4, 5}) {
			t.Fatalf("Remove returned %v, %v", removed, err)
		}
		if got := arr.Raw(); !slices.Equal(got, []any{1, 6, 7}) {
			t.Fatalf("contents after removal = %v, want [1 6 7]", got)
		}
		if got := arr.CapLength(); got != 8 {
			t.Fatalf("capacity after removal = %d, want 8", got)
		}
		mapped := arr.Map(func(_ int, value any) any { return value })
		want := []any{1, 6, 7, nil, nil, nil, nil, nil}
		if got := mapped.Raw(); !slices.Equal(got, want) {
			t.Fatalf("mapped contents = %v, want %v", got, want)
		}
	})

	t.Run("remove tail clears references", func(t *testing.T) {
		arr := zarray.NewArray(8)
		arr.Push("a", "b", "c", "d", "e")
		removed, err := arr.Remove(3, 2)
		if err != nil || !slices.Equal(removed, []any{"d", "e"}) {
			t.Fatalf("Remove returned %v, %v", removed, err)
		}
		if got := arr.Raw(); !slices.Equal(got, []any{"a", "b", "c"}) {
			t.Fatalf("contents after removal = %v, want [a b c]", got)
		}
		mapped := arr.Map(func(_ int, value any) any { return value })
		want := []any{"a", "b", "c", nil, nil, nil, nil, nil}
		if got := mapped.Raw(); !slices.Equal(got, want) {
			t.Fatalf("backing contents = %v, want %v", got, want)
		}
	})
}

func BenchmarkArrayPrependRemove(b *testing.B) {
	for _, size := range []int{16, 1024, 4096} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			data := make([]any, size)
			for i := range data {
				data[i] = i
			}
			newArray := func() *zarray.Array {
				arr := zarray.NewArray(size + 1)
				arr.Push(data...)
				return arr
			}
			mutate := func(arr *zarray.Array) error {
				if err := arr.Unshift(-1); err != nil {
					return err
				}
				_, err := arr.Remove(0)
				return err
			}
			b.Run("serial", func(b *testing.B) {
				arr := newArray()
				b.ReportAllocs()
				for b.Loop() {
					if err := mutate(arr); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("parallel", func(b *testing.B) {
				b.ReportAllocs()
				b.RunParallel(func(pb *testing.PB) {
					arr := newArray()
					for pb.Next() {
						if err := mutate(arr); err != nil {
							b.Error(err)
							return
						}
					}
				})
			})
		})
	}
}
