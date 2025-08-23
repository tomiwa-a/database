package main

import (
	"fmt"
	"time"
)

func (kv *KVStore) list() {
	for _, storeData := range kv.Store {
		fmt.Println(storeData.Key, storeData.Value)
	}
}

func (kv *KVStore) insert(key string, value any, ttl int64) {

	// fmt.Println(reflect.TypeOf(value))

	fmt.Printf("%T \n", value)

	dataPtr := u_GetFromKeyMap(kv, key)
	if dataPtr == nil {
		dataPtr = u_GetFromStore(kv, key)
		if dataPtr != nil {
			u_AddToKeyMap(kv, key, dataPtr)
		}
	}

	if dataPtr == nil {
		//not in map & store.
		//create a new key

		//TODO: figure out generating a MTD id, and figuring out the datatype.
		kv.LastID++
		dataPtr = &KVStoreData{
			Metadata: *NewMetadata(kv.LastID, "string", ttl),
			Key:      key,
		}
		dataPtr.Metadata.Index = len(kv.Store)

		kv.Store = append(kv.Store, dataPtr)
		kv.KeyMap[key] = dataPtr
	}

	if kv.config.History <= 1 {
		dataPtr.Value = []any{value}
	} else {
		dataPtr.Metadata.Version++
		dataPtr.Metadata.LastAccesedAt = time.Now()

		if len(dataPtr.Value) == kv.config.History {
			dataPtr.Value = dataPtr.Value[1:]
		}
		dataPtr.Value = append(dataPtr.Value, value)
	}
}

func (kv *KVStore) get(key string) (any, error) {

	dataPtr := u_GetFromKeyMap(kv, key)
	if dataPtr == nil {
		dataPtr = u_GetFromStore(kv, key)
		if dataPtr != nil {
			u_AddToKeyMap(kv, key, dataPtr)
		}
	}

	if dataPtr == nil {
		return nil, &KeyNotFoundError{Msg: key}
	}

	if len(dataPtr.Value) == 0 {
		return nil, &KeyNotFoundError{Msg: key}
	}

	return dataPtr.Value[len(dataPtr.Value)-1], nil
}

// func (kv *KVStore) rollback(key string) any {
// 	keyHistory, ok := kv.values[key]
// 	if !ok {
// 		return nil
// 	}
// 	value_len := len(keyHistory)
// 	if value_len <= 1 {
// 		kv.remove(key)
// 		return nil
// 	}

// 	kv.values[key] = keyHistory[:value_len-1]

// 	return kv.get(key)
// }

func (kv *KVStore) remove(key string) {
	dataPtr := u_GetFromKeyMap(kv, key)

	// if dataPtr == nil {
	// 	dataPtr = u_GetFromStore(kv, key)
	// }

	if dataPtr == nil {
		return
	}

	indexToRemove := dataPtr.Metadata.Index
	lastIndex := len(kv.Store) - 1

	//replace the content of the id to remove with the last one.
	if indexToRemove != lastIndex {
		lastElement := kv.Store[lastIndex]
		kv.Store[indexToRemove] = lastElement
		lastElement.Metadata.Index = indexToRemove
	}

	//remove the last element
	kv.Store = kv.Store[:lastIndex]

	delete(kv.KeyMap, key)

	dataPtr = nil
}

func u_GetFromKeyMap(kv *KVStore, key string) *KVStoreData {
	ptr, ok := kv.KeyMap[key]
	if !ok {
		return nil
	}

	return ptr
}

func u_AddToKeyMap(kv *KVStore, key string, value *KVStoreData) {
	kv.KeyMap[key] = value
}

func u_GetFromStore(kv *KVStore, key string) *KVStoreData {
	for _, storeData := range kv.Store {
		if storeData.Key == key {
			u_AddToKeyMap(kv, key, storeData)
			return storeData
		}
	}

	return nil
}
