package main

import "fmt"

var Store = make(map[string]string)

func get(key string) string {
	return Store[key]
}

func put(key, value string) bool {
	Store[key] = value
	return true
}

func main() {
	put("a", "abc")
	value := get("a")
	fmt.Println("Value of key 'a':", value)
}
