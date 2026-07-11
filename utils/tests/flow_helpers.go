package tests

import (
	"testing"
	"time"
)

func WaitEvent[T any](t *testing.T, flow <-chan T, assertFn func(event T)) {
	t.Helper() // Marks this function as a helper so error line numbers point to the caller.

	select {
	case event, ok := <-flow:
		if !ok {
			t.Fatal("flow channel was closed")
		}
		// Execute test assertions.
		assertFn(event)

	case <-time.After(100 * time.Millisecond):
		t.Fatal("timeout: no event received within the specified time")
	}
}
