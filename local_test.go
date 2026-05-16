package cache_test

import (
	"context"
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/go-redis/cache/v9"
)

// https://github.com/go-redis/cache/issues/104 — sizes of 1 or 2 used to
// crash the first Get with "index out of range" because go-tinylfu sizes
// its counter vector as size/2 and tries to write to it on every access.
// NewTinyLFU now clamps to a safe minimum, so tiny sizes should just work.
func TestNewTinyLFU_SmallSizeDoesNotPanic(t *testing.T) {
	for _, size := range []int{0, 1, 2, 3} {
		t.Run(fmt.Sprintf("size=%d", size), func(t *testing.T) {
			c := cache.NewTinyLFU(size, time.Second)
			c.Set("k", []byte("v"))
			b, ok := c.Get("k")
			if !ok {
				t.Fatalf("Get returned not-ok")
			}
			if string(b) != "v" {
				t.Fatalf("Get returned %q, want %q", b, "v")
			}
		})
	}
}

func TestTinyLFU_Get_CorruptionOnExpiry(t *testing.T) {
	strFor := func(i int) string {
		return fmt.Sprintf("a string %d", i)
	}
	keyName := func(i int) string {
		return fmt.Sprintf("key-%00000d", i)
	}

	mycache := cache.NewTinyLFU(1000, 1*time.Second)
	size := 50000
	// Put a bunch of stuff in the cache with a TTL of 1 second
	for i := 0; i < size; i++ {
		key := keyName(i)
		mycache.Set(key, []byte(strFor(i)))
	}

	// Read stuff for a bit longer than the TTL - that's when the corruption occurs
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	done := ctx.Done()
loop:
	for {
		select {
		case <-done:
			// this is expected
			break loop
		default:
			i := rand.Intn(size)
			key := keyName(i)

			b, ok := mycache.Get(key)
			if !ok {
				continue loop
			}

			got := string(b)
			expected := strFor(i)
			if got != expected {
				t.Fatalf("expected=%q got=%q key=%q", expected, got, key)
			}
		}
	}
}
