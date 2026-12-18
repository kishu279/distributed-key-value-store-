package main

import (
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

func TestConcurrentIncrement(t *testing.T) {
	var store Store = *NewStore()
	var nextID atomic.Int64
	var wg sync.WaitGroup

	workers := 100
	incrementsPerWorker := 1000

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < incrementsPerWorker; j++ {
				// code...
				id := nextID.Add(1)
				var kvId = strconv.FormatInt(id, 10)
				var userRequest = UserRequest{
					Key:   "user" + kvId,
					Value: "value" + kvId,
				}

				store.setter(&kvId, &userRequest)

				fmt.Printf("Count :%d, KVID: %s\n", store.getCount(), kvId)
			}

		}()

	}

	wg.Wait()

	// verifications
	want := workers * incrementsPerWorker

	// fmt.Printf("Total count: %d", store.count)
	if got := store.getCount(); want != got {
		t.Errorf("got %d, want %d", got, want)
	}

	fmt.Printf("Done with testing %d", want)
}
