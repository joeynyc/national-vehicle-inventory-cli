package client

import "testing"

func TestCacheKeyIsDeterministicAndDelimited(t *testing.T) {
	c := &Client{}
	params := map[string]string{
		"vehicle.make":  "Chevrolet",
		"vehicle.model": "Tahoe",
		"zip":           "07030",
	}
	want := c.cacheKey("/listings", params)
	for i := 0; i < 100; i++ {
		if got := c.cacheKey("/listings", params); got != want {
			t.Fatalf("cache key changed between identical calls: got %q, want %q", got, want)
		}
	}

	left := c.cacheKey("/listings", map[string]string{"ab": "c"})
	right := c.cacheKey("/listings", map[string]string{"a": "bc"})
	if left == right {
		t.Fatalf("distinct parameter maps produced the same cache key: %q", left)
	}
}
