package zpool

import (
	"errors"
	"strconv"
	"testing"
)

func TestBalancerRunByKeysRetry(t *testing.T) {
	b := NewBalancer[string]()
	for _, key := range []string{"first", "second", "excluded"} {
		if err := b.Add(key, key); err != nil {
			t.Fatal(err)
		}
	}
	keys := []string{"first", "second"}
	var calls []string
	err := b.RunByKeys(keys, func(node string) (bool, error) {
		calls = append(calls, node)
		if node == "second" {
			return false, errors.New("retry on another node")
		}
		return true, nil
	}, StrategyRoundRobin)
	if err != nil || len(calls) != 2 || calls[0] != "second" || calls[1] != "first" {
		t.Fatalf("RunByKeys called %v, returned %v", calls, err)
	}
	if err := b.RunByKeys([]string{"missing"}, func(string) (bool, error) {
		t.Fatal("callback called without an available node")
		return false, nil
	}); err != ErrNoAvailableNodes {
		t.Fatalf("missing keys returned %v", err)
	}
	if err := NewBalancer[string]().Run(func(string) (bool, error) {
		t.Fatal("callback called without a registered node")
		return false, nil
	}); err != ErrNoNodesAdded {
		t.Fatalf("empty balancer returned %v", err)
	}
}

func BenchmarkBalancerRun(b *testing.B) {
	for _, tc := range []struct {
		name string
		size int
		keys []string
	}{
		{name: "Single", size: 1},
		{name: "Eight", size: 8},
		{name: "Filtered", size: 8, keys: []string{"1", "3"}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			balancer := NewBalancer[int]()
			for i := 0; i < tc.size; i++ {
				if err := balancer.Add(strconv.Itoa(i), i); err != nil {
					b.Fatal(err)
				}
			}
			fn := func(int) (bool, error) { return true, nil }
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := balancer.RunByKeys(tc.keys, fn, StrategyRoundRobin); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
