package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"os"
)

var Store = make(map[string]string)

func get(key string) string {
	return Store[key]
}

func put(key, value string) bool {
	Store[key] = value
	return true
}

//node setup for multi node ko lagi

var nodes = []string{"http://localhost:8000", "http://localhost:8001", "http://localhost:8002"}

// hashfunction jalse sharding garda key lai number ma change garxa
func hash(key string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(key))
	return h.Sum32()
}

func getNodeIndex(key string) int {
	return int(hash(key)) % len(nodes)
}

func getHandler(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	fmt.Println(key)
	value := Store[key]
	w.Write([]byte(value))
}

func putHandler(w http.ResponseWriter, r *http.Request) {
	var data map[string]string
	json.NewDecoder(r.Body).Decode(&data)
	key := data["key"]
	primary := getNodeIndex(key)
	replica := (primary + 1) % len(nodes)
	replicate(primary, replica, data)
	fmt.Fprintf(w, "ok")
}

func replicate(primary, replica int, data map[string]string) {
	for _, val := range []int{primary, replica} {
		node := nodes[val]
		if node != fmt.Sprintf("http://localhost:%s", os.Args[1]) {
			go func(node string) {
				payload, _ := json.Marshal(data)
				http.Post(node+"/replicate", "application/json", bytes.NewBuffer(payload))
			}(node)
		} else {
			key := data["key"]
			value := data["value"]
			Store[key] = value
		}
	}
}

func replicateHandler(w http.ResponseWriter, r *http.Request) {
	var data map[string]string
	json.NewDecoder(r.Body).Decode(&data)
	key := data["key"]
	value := data["value"]
	Store[key] = value
	w.Write([]byte("Replicated"))
}

func main() {
	// put("a", "abc")
	// value := get("a")
	// fmt.Println("Value of key 'a':", value)
	port := os.Args[1]
	http.HandleFunc("/get", getHandler)
	http.HandleFunc("/put", putHandler)
	http.HandleFunc("/replicate", replicateHandler)
	fmt.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
