package main

import "fmt"

type Config struct {
	history      int
	index        bool
	defaultValue any
	ttl          int64
}

type KVStore struct {
	config Config
	values map[string][]any
}

func NewKVStore(config Config) *KVStore {
	return &KVStore{
		config: config,
		values: make(map[string][]any),
	}
}

func (kv *KVStore) list() {
	fmt.Println(kv.values)
}

func (kv *KVStore) insert(key string, value any) error {
	if kv.config.history == 0 {
		kv.values[key] = []any{value}
		return nil
	}

	if len(kv.values[key]) == kv.config.history {
		kv.values[key] = kv.values[key][1:]
	}

	kv.values[key] = append(kv.values[key], value)

	return nil
}

func (kv *KVStore) get(key string) any {
	keyHistory, ok := kv.values[key]
	if !ok {
		return nil
	}
	value_len := len(keyHistory)
	if value_len == 0 {
		return nil
	}
	return kv.values[key][value_len-1]
}

func (kv *KVStore) rollback(key string) any {
	keyHistory, ok := kv.values[key]
	if !ok {
		return nil
	}
	value_len := len(keyHistory)
	if value_len <= 1 {
		kv.remove(key)
		return nil
	}

	kv.values[key] = keyHistory[:value_len-1]

	return kv.get(key)
}

func (kv *KVStore) remove(key string) {
	delete(kv.values, key)
}

func u_getLastIndex(values []any) int {
	return len(values) - 1
}
