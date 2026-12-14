package ztype_test

import (
	"reflect"
	"testing"

	"github.com/sohaha/zlsgo/ztype"
)

func TestBindingCustomTagsAndHookOrder(t *testing.T) {
	type Embedded struct {
		ID int `form:"id" z:"other"`
	}
	type Request struct {
		*Embedded `form:"embed,squash"`
		Page      int `form:"page"`
	}
	var out Request
	in := map[string]string{"id": "2", "page": "3"}
	bindings := make([]string, 0, 2)
	configure := func(c *ztype.Conver) {
		c.TagName = "form"
		c.ConvHook = func(name string, v reflect.Value, _ reflect.Type) (reflect.Value, bool) {
			if name != "" {
				bindings = append(bindings, name)
			}
			return v, true
		}
	}
	if err := ztype.To(in, &out, configure); err == nil || out.Page != 0 {
		t.Fatalf("nil squashed pointer: %+v, %v", out, err)
	}
	out.Embedded = &Embedded{}
	if err := ztype.To(in, &out, configure); err != nil {
		t.Fatal(err)
	}
	if out.ID != 2 || out.Page != 3 || !reflect.DeepEqual(bindings, []string{"page", "id"}) {
		t.Fatalf("%+v, %v", out, bindings)
	}
}

func TestBindingHookCanChangeLaterFieldTags(t *testing.T) {
	var out struct {
		First  int `z:"first"`
		Second int `z:"old" form:"new"`
	}
	err := ztype.To(map[string]int{"first": 1, "old": 2, "new": 3}, &out, func(c *ztype.Conver) {
		c.ConvHook = func(name string, v reflect.Value, _ reflect.Type) (reflect.Value, bool) {
			if name == "first" {
				c.TagName = "form"
			}
			return v, true
		}
	})
	if err != nil || out.First != 1 || out.Second != 3 {
		t.Fatalf("%+v, %v", out, err)
	}
}

func TestScoutBindingKeys(t *testing.T) {
	t.Run("exact-reusable-and-remain", func(t *testing.T) {
		var out struct {
			First  int                         `z:"id"`
			Second int                         `z:"id"`
			hidden int                         `z:"hidden"`
			Extra  map[interface{}]interface{} `z:"Extra,remain"`
		}
		in := map[interface{}]interface{}{"id": 2, "ID": 3, "hidden": 4, 5: 6}
		if err := ztype.ToStruct(in, &out); err != nil {
			t.Fatal(err)
		}
		if out.First != 2 || out.Second != 2 || out.hidden != 0 || len(out.Extra) != 3 || out.Extra["ID"] != 3 || out.Extra["hidden"] != 4 || out.Extra[5] != 6 {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("empty-remain-preserved", func(t *testing.T) {
		out := struct {
			ID    int
			Extra map[string]int `z:"Extra,remain"`
		}{Extra: map[string]int{"seed": 7}}
		if err := ztype.ToStruct(map[string]int{"ID": 2}, &out); err != nil {
			t.Fatal(err)
		}
		if out.ID != 2 || len(out.Extra) != 1 || out.Extra["seed"] != 7 {
			t.Fatalf("%+v", out)
		}
	})
	t.Run("fallback-snapshot", func(t *testing.T) {
		in := map[string]int{"initial": 2}
		out := struct{ A, B int }{B: 9}
		err := ztype.To(in, &out, func(c *ztype.Conver) {
			c.MatchName = func(key, field string) bool {
				if key == "initial" && field == "A" {
					in["late"] = 5
					return true
				}
				return key == "late" && field == "B"
			}
		})
		if err != nil || out.A != 2 || out.B != 9 || in["late"] != 5 {
			t.Fatalf("%+v, %v", out, err)
		}
	})
}
