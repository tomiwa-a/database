package main

import "time"

type Config struct {
	History int
	Index   bool
	Ttl     int64
}

type KVStore struct {
	config Config
	Store  []*KVStoreData
	KeyMap map[string]*KVStoreData
	LastID int32
}

type KVStoreData struct {
	Metadata Metadata
	Value    []any
	Key      string
}

type Metadata struct {
	ID            int32
	Index         int
	CreatedAt     time.Time
	LastAccesedAt time.Time
	Version       int32
	DataType      string
	Ttl           int64
}

func NewKVStore(config Config) *KVStore {
	return &KVStore{
		config: config,
		Store:  []*KVStoreData{},
		KeyMap: make(map[string]*KVStoreData),
		LastID: 0,
	}
}

func NewMetadata(ID int32, DataType string, Ttl int64) *Metadata {
	return &Metadata{
		ID:            ID,
		CreatedAt:     time.Now(),
		LastAccesedAt: time.Now(),
		Version:       1,
		DataType:      DataType,
		Ttl:           Ttl,
	}
}
