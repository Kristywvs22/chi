package chi

import (
	"sync"
	"testing"
)

// TestContextResetConcurrent validates that the Context.Reset method
// fully clears URL parameters even when Context objects are reused
// concurrently via a sync.Pool. This simulates the high‑concurrency
// scenario described in issue #1.
func TestContextResetConcurrent(t *testing.T) {
	const goroutines = 200
	var wg sync.WaitGroup
	wg.Add(goroutines)

	// Run many goroutines that obtain a Context, set parameters,
	// reset it, and then verify that no stale data remains.
	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			// Acquire a Context from the pool.
			ctx := GetContext()

			// Simulate a request that populates URL parameters.
			ctx.URLParams.Keys = append(ctx.URLParams.Keys, "accountId")
			ctx.URLParams.Values = append(ctx.URLParams.Values, "123")

			// Return the Context to the pool (which calls Reset).
			PutContext(ctx)

			// Re‑acquire the same (or another) Context to verify reset.
			newCtx := GetContext()
			if len(newCtx.URLParams.Keys) != 0 {
				t.Fatalf("goroutine %d: URLParams.Keys not cleared, length=%d", id, len(newCtx.URLParams.Keys))
			}
			if len(newCtx.URLParams.Values) != 0 {
				t.Fatalf("goroutine %d: URLParams.Values not cleared, length=%d", id, len(newCtx.URLParams.Values))
			}
			// Ensure the underlying slice elements are zeroed.
			// (If the slice capacity is >0, the first element should be empty.)
			if cap(newCtx.URLParams.Keys) > 0 && newCtx.URLParams.Keys[0] != "" {
				t.Fatalf("goroutine %d: URLParams.Keys first element not zeroed", id)
			}
			if cap(newCtx.URLParams.Values) > 0 && newCtx.URLParams.Values[0] != "" {
				t.Fatalf("goroutine %d: URLParams.Values first element not zeroed", id)
			}
			// Return the Context for the next iteration.
			PutContext(newCtx)
		}(i)
	}
	wg.Wait()
}