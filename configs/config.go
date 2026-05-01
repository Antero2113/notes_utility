package configs

import "os"

type Config struct {
	Addr string
	DB string
}

func Load() *Config {
	addr := os.Getenv("NOTES_ADDR")
	if addr == ""{
		addr = ":50051"
	}

	db := os.Getenv("NOTES_DB")
	if db == ""{
		db = "notes.db"
	}

	return &Config{
		Addr: addr,
		DB: db,
	}
}