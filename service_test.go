package emutex

import (
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestService is a load test: 500 goroutines (10 batches × 50) each lock 1-2
// random entity IDs, do work, and unlock. All must complete without deadlock.
func TestService(t *testing.T) {
	const partsN = 10
	const partSize = 50
	const wantDone = int64(partsN * partSize)
	var done int64

	service := NewService[int]()

	for i := 0; i < partsN; i++ {
		var wg sync.WaitGroup
		wg.Add(partSize)
		for j := 0; j < partSize; j++ {
			id1 := randID()
			id2 := randID()
			ids := []int{id1}
			if id1 != id2 {
				ids = append(ids, id2)
			}
			go func(ids []int, d time.Duration) {
				defer wg.Done()
				service.Lock(ids)
				time.Sleep(d)
				service.Unlock(ids)
				atomic.AddInt64(&done, 1)
			}(ids, randDuration())
		}
		wg.Wait()
	}

	if got := atomic.LoadInt64(&done); got != wantDone {
		t.Errorf("want %d goroutines completed, got %d", wantDone, got)
	}
}

// TestMutualExclusion verifies that goroutines holding overlapping entity IDs
// never execute their critical sections simultaneously.
func TestMutualExclusion(t *testing.T) {
	service := NewService[int]()
	var active int64 // goroutines currently inside critical section
	const n = 200

	var wg sync.WaitGroup
	wg.Add(n * 2)

	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			service.Lock([]int{1, 2})
			defer service.Unlock([]int{1, 2})
			if v := atomic.AddInt64(&active, 1); v != 1 {
				t.Errorf("mutual exclusion violated: %d goroutines in critical section at once", v)
			}
			time.Sleep(time.Microsecond)
			atomic.AddInt64(&active, -1)
		}()
		go func() {
			defer wg.Done()
			service.Lock([]int{2, 3})
			defer service.Unlock([]int{2, 3})
			if v := atomic.AddInt64(&active, 1); v != 1 {
				t.Errorf("mutual exclusion violated: %d goroutines in critical section at once", v)
			}
			time.Sleep(time.Microsecond)
			atomic.AddInt64(&active, -1)
		}()
	}

	wg.Wait()
}

// TestNonOverlappingConcurrency verifies that goroutines with disjoint entity
// IDs are not serialised: both must be able to hold their locks simultaneously.
func TestNonOverlappingConcurrency(t *testing.T) {
	service := NewService[int]()

	var wg sync.WaitGroup
	wg.Add(2)

	start := make(chan struct{})
	var g1Locked, g2Locked int64

	go func() {
		defer wg.Done()
		<-start
		service.Lock([]int{1})
		defer service.Unlock([]int{1})
		atomic.StoreInt64(&g1Locked, 1)
		deadline := time.Now().Add(2 * time.Second)
		for atomic.LoadInt64(&g2Locked) == 0 {
			if time.Now().After(deadline) {
				t.Error("goroutines with non-overlapping IDs should run concurrently but appear to be serialised")
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()

	go func() {
		defer wg.Done()
		<-start
		service.Lock([]int{2})
		defer service.Unlock([]int{2})
		atomic.StoreInt64(&g2Locked, 1)
		deadline := time.Now().Add(2 * time.Second)
		for atomic.LoadInt64(&g1Locked) == 0 {
			if time.Now().After(deadline) {
				t.Error("goroutines with non-overlapping IDs should run concurrently but appear to be serialised")
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()

	close(start)
	wg.Wait()
}

// TestStringEntities verifies the generic type parameter works with strings.
func TestStringEntities(t *testing.T) {
	service := NewService[string]()
	var count int64

	var wg sync.WaitGroup
	const n = 50
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			service.Lock([]string{"user:alice", "user:bob"})
			atomic.AddInt64(&count, 1)
			time.Sleep(time.Millisecond)
			service.Unlock([]string{"user:alice", "user:bob"})
		}()
	}
	wg.Wait()

	if got := atomic.LoadInt64(&count); got != n {
		t.Errorf("want %d completions, got %d", n, got)
	}
}

func randID() int {
	return rand.Intn(10) + 1
}

func randDuration() time.Duration {
	return time.Duration(rand.Intn(41)+10) * time.Millisecond
}
