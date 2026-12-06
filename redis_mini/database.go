package main

import "sync"

type Database struct {
	dataStruct map[string]string
	mu         sync.RWMutex
}

func (db *Database) Get(key string) string {
	db.mu.RLock()
	defer db.mu.RUnlock()
	val, ok := db.dataStruct[key]
	if ok {
		return val
	} else {
		return ""
	}
}

func (db *Database) Set(key string, value string) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.dataStruct[key] = value
}

func (db *Database) Del(key string) {
	db.mu.Lock()
	defer db.mu.Unlock()
	delete(db.dataStruct, key)
}

func NewDatabase() *Database {
	return &Database{
		dataStruct: make(map[string]string),
	}
}
