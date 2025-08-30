package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"os"
	"time"
)

var Store = make(map[string]string)
var ALiveNodes = make(map[string]any)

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
	primary:= getNodeIndex(key)
	replicas:= (primary+1)% len(nodes)
	candidates:= []int{primary,replicas}
	for _,v := range candidates{
		node := nodes[v]
		if node == fmt.Sprintf("http://localhost:%s", os.Args[1]) {
            if val, ok := Store[key]; ok {
                w.Write([]byte(val))
                return
            }
		} else if alive,ok:=ALiveNodes[node].(bool); ok && alive{
			resp,err:=http.Get(node+"/get?key="+key)
			if err == nil {
				defer resp.Body.Close()
				var buf bytes.Buffer
				buf.ReadFrom(resp.Body)
				w.Write(buf.Bytes())
                return
			}
		}
		
	}
	http.Error(w, "Key not found or all replicas down", http.StatusNotFound)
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
				fmt.Printf("Sent key '%s' to node %s\n", data["key"], node)
			}(node)
		} else {
			key := data["key"]
			value := data["value"]
			Store[key] = value
			fmt.Printf("Stored key '%s' locally on node %s\n", key, os.Args[1])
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

func heartbeatHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ALIVE"))
}

func monitorNodes() {
	for {
		for _, v := range nodes {
			_, err := http.Get(v + "/heartbeat")
			if err != nil {
				fmt.Printf("The node %s is not working\n", v)
				ALiveNodes[v]=false
				continue
			}
			ALiveNodes[v] = true
			time.Sleep(5 * time.Second)
		}
	}
}

func main() {

	// put("a", "abc")
	// value := get("a")
	// fmt.Println("Value of key 'a':", value)
	port := os.Args[1]
	http.HandleFunc("/heartbeat", heartbeatHandler)
	http.HandleFunc("/get", getHandler)
	http.HandleFunc("/put", putHandler)
	http.HandleFunc("/replicate", replicateHandler)
	fmt.Printf("Server running on port %s\n", port)

	go monitorNodes()
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
