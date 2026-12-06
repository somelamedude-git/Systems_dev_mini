package main

type Database struct {
	dataStruct map[string]string
}

func (db *Database) Get(key string) string {
	val, ok := db.dataStruct[key]
	if ok {
		return val
	} else {
		return ""
	}
}

func (db *Database) Set(key string, value string) {
	db.dataStruct[key] = value
}
