package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"

	"maps"
	"net/http"
	"slices"

	// "log"
	// "net/http"
	// "net/http/httputil"
	// "net/url"
	"sync"
)

type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func SafeCounterInitializer(num int) *SafeCounter {
	return &SafeCounter{
		count: num,
	}
}

func (s *SafeCounter) increment() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.count += 1
}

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
func (hash *ConsitentHash) CalculateRoute(requestId *string) (string, error) {
	nodeId, err := hash.getNode(requestId)
	if err != nil {
		fmt.Printf("Error %s\n", err)
		return "", err
	}

	return hash.getIpFromNodeId(&nodeId), nil
}

// functions
func (hash *ConsitentHash) addNodes(val *string) {
	for i := 0; i < hash.replicas; i++ {
		replicaName := fmt.Sprintf("%s-%d", *val, i)

		replicaKey := hash.getHash(replicaName)
		hash.ring[replicaKey] = *val
		// hash.sorted_keys = append(hash.sorted_keys, replicaKey)
		hash.sorted_keys[replicaKey] = struct{}{} // sets keys duplicate
		// fmt.Printf("Replicated Keys: %d\n", replicaKey)
	}
}

func (hash *ConsitentHash) removeNodes(val *string) {
	for i := 0; i < hash.replicas; i++ {
		replicaName := fmt.Sprintf("%s-%d", *val, i)

		replicaKey := hash.getHash(replicaName)

		// remove nodes
		delete(hash.ring, replicaKey)
		delete(hash.sorted_keys, replicaKey)
	}
}

func (hash *ConsitentHash) getNode(key *string) (string, error) {
	if len(hash.ring) == 0 {
		return "", errors.New("Invalid User Id")
	}

	// collect keys and sort the keys
	keys := slices.Collect(maps.Keys(hash.sorted_keys))
	slices.Sort(keys)

	// get the lower bound first keys >= target
	hashValue := hash.getHash(*key)                // target
	idx, _ := slices.BinarySearch(keys, hashValue) // searches for the earliest and also returns idx

	if idx == len(keys) {
		idx = 0
	}

	loweBoundKey := keys[idx]
	return hash.ring[loweBoundKey], nil
}

func (hash *ConsitentHash) redirectHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Get the exact incoming path (e.g., "/users/42/files/docs/resume.pdf")
	// rawPath := r.URL.Path

	// 2. Get specific path parameter details
	// userID := r.PathValue("id")       // "42"
	filePath := r.PathValue("KvId") // "docs/resume.pdf"

	// 3. Get the matched route pattern (Go 1.23+)
	// matchedPattern := r.Pattern       // "GET /users/{id}/files/{file...}"

	// 4. Get query parameters if needed (e.g., ?download=true)
	// download := r.URL.Query().Get("download")

	// There is a  verdict we need to inspect the key in the url and then update the routing

	response, error := hash.CalculateRoute(&filePath)

	if error != nil {
		http.Error(w, error.Error(), http.StatusBadRequest)
		return
	}

	targetUrl := response + r.URL.RequestURI()

	fmt.Printf("Target URL is changed according to the key entered %s\n", targetUrl)

	// fmt.Printf("target route: %s\n", r.URL.RequestURI())
	// fmt.Printf("target url: %s\n", targetUrl)
	http.Redirect(w, r, targetUrl, http.StatusTemporaryRedirect) // 307 temporary redirect
	return
}

// get the hash
func (hash ConsitentHash) getHash(data string) uint64 {
	// hashing
	var hashValue = sha256.Sum256([]byte(data))
	// return hex.EncodeToString(hashValue[:])
	num := binary.BigEndian.Uint64(hashValue[:8])
	return num
}

func (hash ConsitentHash) getIpFromNodeId(nodeId *string) string {
	return hash.servers[*nodeId]
}
