package main

import (
	"fmt"
	"strconv"
	"sync"
	"testing"
)

func TestConcurrentIncrement(t *testing.T) {
	var consistentHashing ConsitentHash = *CreateHashRingInitialize(3)
	var wg sync.WaitGroup
	var c SafeCounter = *SafeCounterInitializer(0)

	// configuring the consistent hashing
	servers := map[string]string{
		"Node1": "http://localhost:8080",
		"Node2": "http://localhost:8081",
		"Node3": "http://localhost:8082",
	}

	consistentHashing.ConfiguringHashingServers(servers) // configuration done

	workers := 100
	incrementsPerWorker := 1000

	// user input key id
	// CalculateRoute -> will be using calculate route for getting target route
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < incrementsPerWorker; j++ {
				// c.Inc()
				kvId := strconv.Itoa(workers + j)

				c.increment()

				response, error := consistentHashing.CalculateRoute(&kvId)
			
				if error != nil {
					fmt.Println("Error: ", error.Error())
				}

				fmt.Println("KvId", kvId, " Target Url: ", response)
			}
		}()
	}

	wg.Wait()

	want := workers * incrementsPerWorker
	if got := c.count; got != want {
		t.Errorf("got %d, want %d", got, want)
	}

	fmt.Printf("Done with testing %d", want)
}
