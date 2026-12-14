package znet

import (
	"net/http/httptest"
	"testing"
)

func BenchmarkParamRoute(b *testing.B) {
	const route = "/teams/:name/users/:id"
	const target = "/teams/main/users/123"
	b.Run("Match", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			p, ok := Utils.URLMatchAndParse(target, route)
			if !ok || p["id"] != "123" {
				b.Fatal(p)
			}
		}
	})
	b.Run("ServeHTTP", func(b *testing.B) {
		e := New()
		e.GET(route, func(c *Context) {
			if c.GetParam("id") != "123" {
				b.Fatal("wrong id")
			}
		})
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", target, nil)
		b.ReportAllocs()
		for b.Loop() {
			e.ServeHTTP(w, req)
		}
	})
}

func TestRouteMatchCacheBoundaries(t *testing.T) {
	const route = "/teams/(?P<team>[a-z]+)/:id"
	for i := 0; i < 2; i++ {
		p, ok := Utils.URLMatchAndParse("/teams/main/123", route)
		if !ok || p["team"] != "main" || p["id"] != "123" {
			t.Fatalf("match: %v, %v", p, ok)
		}
		p["id"] = "changed"
		for _, tc := range [][2]string{{"/teams/main/123/", route}, {"/teams/main/x", route}, {"/", "/"}, {"/x", "/["}} {
			if p, ok := Utils.URLMatchAndParse(tc[0], tc[1]); ok || p != nil {
				t.Errorf("%v: %v, %v", tc, p, ok)
			}
		}
		p, ok = Utils.URLMatchAndParse("/static", "/static")
		if !ok || p == nil || len(p) != 0 {
			t.Fatalf("static: %v, %v", p, ok)
		}
	}
}
