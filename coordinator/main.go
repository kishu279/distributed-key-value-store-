package main

import (
	// "crypto/sha256"
	// "encoding/binary"
	// "errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"slices"
	// "log"
	// "net/http"
	// "net/http/httputil"
	// "net/url"
)

// get the hash
// func (hash ConsitentHash) getHash(data string) uint64 {
// 	// hashing
// 	var hashValue = sha256.Sum256([]byte(data))
// 	// return hex.EncodeToString(hashValue[:])
// 	num := binary.BigEndian.Uint64(hashValue[:8])
// 	return num
// }
// 
// func (hash ConsitentHash) getIpFromNodeId(nodeId *string) string {
// 	return hash.servers[*nodeId]
// }
// 
func main() {
	consistentHashing := CreateHashRingInitialize(3)

	// configuring the consistent hashing
	servers := map[string]string{
		"Node1": "http://localhost:8080",
		"Node2": "http://localhost:8081",
		"Node3": "http://localhost:8082",
	}

	consistentHashing.ConfiguringHashingServers(servers) // configuration done

	mux := http.NewServeMux()
	// mux.HandleFunc("/", consistentHashing.redirectHandler)
	mux.HandleFunc("POST /v1/kv/createUserKey/{KvId...}", consistentHashing.redirectHandler)
	mux.HandleFunc("GET /v1/kv/getUserKey/{KvId...}", consistentHashing.redirectHandler)
	mux.HandleFunc("PUT /v1/kv/updateUserKey/{KvId...}", consistentHashing.redirectHandler)

	log.Println("Listening on :3000...")
	if err := http.ListenAndServe(":3000", mux); err != nil {
		log.Fatal(err)
	}
}

func (hash *ConsitentHash) printHash() {
	// 	for i := 0; i < hash.replicas; i++ {
	// 		replicaName := fmt.Sprintf("%s-%d", *val, i)
	//
	// 		replicaKey := hash.getHash(replicaName)
	// 		fmt.Printf("Ring: %s Sorted Keys: %s\n", hash.ring[replicaKey], hash.sorted_keys[replicaKey])
	// 	}
	// collect keys and sort the keys
	keys := slices.Collect(maps.Keys(hash.sorted_keys))
	slices.Sort(keys)

	for i := 0; i < len(keys); i++ {
		fmt.Printf("%d\n", keys[i])
	}

	// for key, value := range hash.ring {
	// 	fmt.Printf("Values inside the sorted keys Key: %d, Values: %s\n", key, value)
	// }
}
