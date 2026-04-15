package singleton

import (
	"sync"
)

type DB struct {
	connection string
}

var dbInstance *DB
var once sync.Once

func GetDB() *DB {
	once.Do(func() { // instead of locks do use once.Do
		dbInstance = &DB{
			connection: "psql",
		}
	})
	return dbInstance
}

// a more preffered way is dependency injection, creating a new instance and passing it to function

func NewDB() *DB {
	dbInstance = &DB{
		connection: "123",
	}
	return dbInstance
}
func dependencyInject() {
	// db := NewDB()
	// userRepo := getUserRepo(db)  (pass the database as a dependency inside the fucntion parameters )
}
