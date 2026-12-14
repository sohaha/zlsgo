package zstring

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestBase64EncodeOwnedResult(t *testing.T) {
	if got := Base64Encode(nil); got == nil || len(got) != 0 {
		t.Fatalf("empty encoding = %#v", got)
	}
	input := []byte{0, 1, 2, 254, 255}
	want := base64.StdEncoding.EncodeToString(input)
	got := Base64Encode(input)
	input[0] = 3
	other := Base64Encode(input)
	if string(got) != want || string(other) != base64.StdEncoding.EncodeToString(input) {
		t.Fatalf("encoding changed: %q, %q", got, other)
	}
	got[0] = 0
	if input[0] != 3 || string(other) != base64.StdEncoding.EncodeToString(input) {
		t.Fatal("encoding aliases input or another result")
	}
	for n := 0; n <= len(input); n++ {
		value := string(input[:n])
		if got, want := Base64EncodeString(value), base64.StdEncoding.EncodeToString(input[:n]); got != want {
			t.Errorf("Base64EncodeString(%q) = %q, want %q", value, got, want)
		}
	}
}

var encodedPayloadJSON []byte

func BenchmarkBase64JSONPayload(b *testing.B) {
	for _, tc := range []struct {
		name string
		size int
	}{{"thumbnail", 4 << 10}, {"attachment", 256 << 10}} {
		b.Run(tc.name, func(b *testing.B) {
			payload := bytes.Repeat([]byte{0, 17, 129, 255}, tc.size/4)
			text := string(payload)
			for _, route := range []struct {
				name   string
				encode func() string
			}{
				{"bytes", func() string { return Bytes2String(Base64Encode(payload)) }},
				{"string", func() string { return Base64EncodeString(text) }},
			} {
				b.Run(route.name, func(b *testing.B) {
					b.SetBytes(int64(len(payload)))
					b.ReportAllocs()
					for b.Loop() {
						msg := struct {
							Name string `json:"name"`
							Data string `json:"data"`
						}{"fixture.bin", route.encode()}
						var err error
						encodedPayloadJSON, err = json.Marshal(msg)
						if err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}
