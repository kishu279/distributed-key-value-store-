package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"sync"

	"github.com/shirou/gopsutil/v4/mem"
)

var Cache = make(map[string]int)

type Store struct {
	mu    sync.Mutex
	data  map[string][]byte
	count int
}

// setter and getter functions
func (s *Store) setter(KvId *string, data *UserRequest) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	byteData, error := serialize(data)
	if error != nil {
		// throw error
		return false, error
	}

	// fmt.Printf("%s %s\n", data.Key, data.Value)

	s.data[*KvId] = byteData // succefull data insertion
	s.count += 1

	return true, nil
}

func (s *Store) getter(KvId *string) (UserRequest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// if !s.CheckKvIdPresent(KvId) {
	// 	// throw error
	// 	return UserRequest{}, fmt.Errorf("Key Not Present")
	// }

	byteData := s.data[*KvId]

	userRequest, error := deserialize(byteData)
	if error != nil {
		// throw error
		return UserRequest{}, error
	}

	return userRequest, nil
}

func (s *Store) getCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.count
}

func (s *Store) CheckKvIdPresent(key *string) bool {
	if _, ok := s.data[*key]; ok {
		return true
	} else {
		return false
	}
}

func serialize(data *UserRequest) ([]byte, error) {
	// Serialize to JSON bytes
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Fatal(err)
		return nil, fmt.Errorf("failed to read json data %w", err)
	}

	return jsonData, nil
}

func deserialize(data []byte) (UserRequest, error) {
	var u UserRequest
	if err := json.Unmarshal(data, &u); err != nil {
		log.Fatal(err)
		return UserRequest{}, fmt.Errorf("failed to deserialize raw json data %w", err)
	}

	fmt.Printf("%+v\n", u)

	return u, nil
}

func SetCache(key string, value int) {
	Cache[key] = value
}

func GetCache(key string) int {
	return Cache[key]
}

func CheckKeyPresent(key *string) bool {
	if _, ok := Cache[*key]; ok {
		return true
	} else {
		return false
	}
}

/**
 * User Request Handlers
 */

type UserRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("requested\n")
	fmt.Fprint(w, "Welcome to the Go Web Server!")
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "World"
	}
	fmt.Fprintf(w, "Hello, %s!", name)
}

func checkHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK) // returning status
	v, _ := mem.VirtualMemory()
	fmt.Fprintf(w, "Total: %v, Available: %v, UsedPercent:%f%%\n", v.Total, v.Available, v.UsedPercent)
	fmt.Println(v)
}

func (s *Store) createNewKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	KvId := r.PathValue("KvId") // "docs/resume.pdf"

	// Always close the request body when done
	defer r.Body.Close()

	var user UserRequest

	fmt.Println("User Requested for setting data")

	// 2. Decode the JSON stream directly into the struct
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		fmt.Println("Error while parsing json data")
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// 3. Use the parsed data
	// fmt.Fprintf(w, "Recieved Email %s and Password %d\n", user.key, user.value)

	// log the request
	fmt.Println(user.Key)
	fmt.Println(user.Value)

	if s.CheckKvIdPresent(&KvId) {
		// throw error
		fmt.Printf("Error Key already present")
		http.Error(w, "Error while processing data: ", http.StatusInternalServerError)
	}

	result, error := s.setter(&KvId, &user)
	if error != nil {
		// throw error
		fmt.Printf("Error while processing data: %s\n", error)
		http.Error(w, "Error while processing data: "+error.Error(), http.StatusInternalServerError)
		return
	}

	// successfull response
	fmt.Println("Data sucessfully setted")
	fmt.Fprintf(w, "Key is stored successfully: %t\n", result)
}

func (s *Store) updateUserKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	KvId := r.PathValue("KvId")

	// Always close the request body when done
	defer r.Body.Close()

	var user UserRequest

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if !s.CheckKvIdPresent(&KvId) {
		fmt.Fprintln(w, "Key is not present first create")
		return
	}

	// SetCache(user.Email, user.Password)
	result, error := s.setter(&KvId, &user)
	if error != nil && result == false {
		// throw error
		fmt.Fprintln(w, "Error while processing data %w", error)
	}

	// successfull response
	fmt.Fprintf(w, "User keys updated %t\n", result)
}

func (s *Store) getUserPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Always close the request body when done
	defer r.Body.Close()

	// email := r.URL.Query().Get("EMAIL")
	KvId := r.PathValue("KvId")

	// check user key is alread present
	if !s.CheckKvIdPresent(&KvId) {
		fmt.Fprintln(w, "Key is not present first create")
		return
	}

	var user UserRequest
	user, error := s.getter(&KvId)
	if error != nil {
		// throw error
		http.Error(w, "Error while reading data: "+error.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "Key: %s, Value: %s", user.Key, user.Value)
}

// initialization
func NewStore() *Store {
	return &Store{
		data:  make(map[string][]byte),
		count: 0,
	}
}

func main() {
	var store Store = *NewStore()

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go :PORT")
		return
	}

	PORT := os.Args[1]

	// 1. Create a new request router (ServeMux)
	mux := http.NewServeMux()

	// 2. Register the handler function for the root URL path ("/")
	mux.HandleFunc("/", helloHandler)
	mux.HandleFunc("/v1/kv/home", homeHandler)
	mux.HandleFunc("/v1/kv/checkhealth", checkHealth)
	mux.HandleFunc("/v1/kv/createUserKey/{KvId...}", store.createNewKey)
	mux.HandleFunc("/v1/kv/updateUserKey/{KvId...}", store.updateUserKey)
	mux.HandleFunc("/v1/kv/getUserKey/{KvId...}", store.getUserPassword)

	// 3. Start the server on port 8080
	fmt.Printf("Server starting on http://localhost%s\n", PORT)
	err := http.ListenAndServe(PORT, mux)
	if err != nil {
		log.Fatal(err)
	}
}
