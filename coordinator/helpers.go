package main

import (
	"fmt"
)

// defining the struct
type ConsitentHash struct {
	ring        map[uint64]string
	sorted_keys map[uint64]struct{}
	servers     map[string]string
	replicas    int
}

// initializing the class CreateHashRingInitialize
func CreateHashRingInitialize(replicas int) *ConsitentHash {
	return &ConsitentHash{
		ring:        make(map[uint64]string),
		sorted_keys: make(map[uint64]struct{}),
		servers:     make(map[string]string),
		replicas:    replicas,
	}
}

// Create the Nodes and all things required for making this work
func (hash *ConsitentHash) ConfiguringHashingServers(servers map[string]string) {

	// put all the servers ip with node id name and calculate the hash ring
	for key, value := range servers {
		hash.addNodes(&key)
		hash.servers[key] = value
	}

	fmt.Printf("Server Configured\n")
}

// calculate the each requst hash and get node id
func (hash ConsitentHash) CalculateRoute(requestId *string) string {
	nodeId, err := hash.getNode(requestId)
	if err != nil {
		fmt.Printf("Error %s\n", err)
	}

	return hash.getIpFromNodeId(&nodeId)
}
