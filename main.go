package main

import "fmt"

func main() {

	cfg := Config{
		History: 3,
		Index:   true,
		Ttl:     60,
	}

	store := NewKVStore(cfg)

	type engine struct {
		Name string
		MPG  float32
	}

	store.insert("engine", engine{
		Name: "v8",
		MPG:  30,
	}, 60)

	store.insert("name", "tomiwa", 60)
	store.insert("name", "jack", 60)
	store.insert("name", "jane", 60)
	store.insert("name", "joseph", 60)

	store.insert("school", "miva", 45)

	fmt.Println(store.get("engine"))

	// store.remove("name")

	// fmt.Println(store.get("name"))

	// store.list()

	// store.insert("school", "miva")

	// store.rollback("name")

	// store.list()

	// store.insert("girl", "jackie")

	// store.list()

	// value, err := store.get("name")
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }

	// fmt.Println(value)

	// x := KVStoreData{
	// 	Metadata: Metadata{
	// 		ID:            1,
	// 		LastAccesedAt: time.Now(),
	// 		CreatedAt:     time.Now(),
	// 		Version:       1,
	// 		Ttl:           60 * 60,
	// 		DataType:      "string",
	// 	},
	// 	Key:   "name",
	// 	Value: []any{"jack", "tom"},
	// }

	// slice := []KVStoreData{x, x, x}
	// // fmt.Println(&slice)

	// ptrs := []*KVStoreData{}
	// for i := range slice {
	// 	ptrs = append(ptrs, &slice[i])
	// }

	// fmt.Println(ptrs)

	// for _, v := range slice {
	// 	fmt.Println(&v)
	// }

	// fmt.Println(x)

}
