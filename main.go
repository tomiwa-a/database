package main

import "fmt"

func main() {

	cfg := Config{
		history: 3,
		index:   true,
		ttl:     60,
	}

	store := NewKVStore(cfg)
	store.insert("name", "tomiwa")
	store.insert("name", "jack")
	store.insert("name", "jane")
	store.insert("name", "joseph")

	store.insert("school", "miva")

	store.rollback("name")

	store.list()

	store.insert("girl", "jackie")

	store.list()

	fmt.Println(store.get("name"))
}
