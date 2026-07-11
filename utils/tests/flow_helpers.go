package tests

import (
	Major "copycat/views/major/events"
	"testing"
	"time"
)

func WaitEvent[T any](t *testing.T, flow <-chan Major.Event, assertFn func(event T)) {
	t.Helper() // Marks this function as a helper so error line numbers point to the caller.

	select {
	case rawEvent := <-flow:
		// Try to assert the internal 'any' type to the expected type T.
		event, ok := rawEvent.(T)
		if !ok {
			t.Fatalf("expected type %T, but got: %T (%v)", *new(T), rawEvent, rawEvent)
		}
		// Execute test assertions.
		assertFn(event)

	case <-time.After(100 * time.Millisecond):
		t.Fatal("timeout: no event received within the specified time")
	}
}
