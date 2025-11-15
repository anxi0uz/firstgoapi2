package pkg

import (
	"log"
	"os"
)

func GetDbStr() string {

	data, err := os.LookupEnv("DATABASE_URL")
	if !err {
		log.Fatal("Cant get database url")
		return ""
	}
	return data
}
