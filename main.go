package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

var Store = make(map[string]string)

func get(key string) string {
	return Store[key]
}

func put(key, value string) bool {
	Store[key] = value
	return true
}

func getHandler(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	fmt.Println(key)
	value := Store[key]
	fmt.Fprintf(w, "%s", value)
}

func putHandler(w http.ResponseWriter, r *http.Request) {
	var data map[string]string
	json.NewDecoder(r.Body).Decode(&data)
	key := data["key"]
	value := data["value"]
	Store[key] = value
	fmt.Fprintf(w, "ok")
}

func main() {
	// put("a", "abc")
	// value := get("a")
	// fmt.Println("Value of key 'a':", value)

	http.HandleFunc("/get", getHandler)
	http.HandleFunc("/put", putHandler)
	fmt.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
