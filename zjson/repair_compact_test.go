package zjson_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/sohaha/zlsgo/zjson"
)

func TestRepairPreservesValidTokens(t *testing.T) {
	for _, src := range []string{` { "n":1e+03, "n": -0, "s": "a b\\\"c<>&", "u":"\u0061" } `, `[ true, null, false ]`, ` "a b" `} {
		var want bytes.Buffer
		if err := json.Compact(&want, []byte(src)); err != nil {
			t.Fatal(err)
		}
		got, err := zjson.Repair(src)
		if err != nil || got != want.String() {
			t.Fatalf("Repair(%q) = %q, %v; want %q", src, got, err, want.String())
		}
	}
}

func BenchmarkRepairPayload(b *testing.B) {
	for _, n := range []int{1, 16, 256} {
		row := `{"id":123,"name":"Ada Lovelace","enabled":true,"tags":["a","b"]}`
		compact := "[" + strings.Repeat(row+",", n-1) + row + "]"
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, []byte(compact), "", "  "); err != nil {
			b.Fatal(err)
		}
		for _, tc := range []struct{ name, src string }{{"compact", compact}, {"pretty", pretty.String()}, {"trailing", compact[:len(compact)-1] + ",]"}} {
			b.Run(fmt.Sprintf("%s/%d", tc.name, n), func(b *testing.B) {
				b.SetBytes(int64(len(tc.src)))
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if _, err := zjson.Repair(tc.src); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
