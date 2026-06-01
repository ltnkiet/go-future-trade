package config

import (
	"fmt"
	"os"
	"sync"

	"github.com/joho/godotenv"
)


type Config struct {
	PostgresHost     		string
	PostgresPort     		string
	PostgresDB       		string
	PostgresUsername 		string
	PostgresPassword 		string
	PostgresSynchronous 	string
}

var once *sync.Once = &sync.Once{}
var config *Config

func loadConfig() {
	once.Do(func() {
		err := godotenv.Load(".local.env")
		if err != nil {
			fmt.Println("Load config err", err)
		}

		config = &Config{
			PostgresHost:           os.Getenv("POSTGRES_HOST"),
			PostgresPort:           os.Getenv("POSTGRES_PORT"),
			PostgresDB:             os.Getenv("POSTGRES_DB"),
			PostgresUsername:       os.Getenv("POSTGRES_USERNAME"),
			PostgresPassword:       os.Getenv("POSTGRES_PASSWORD"),
			PostgresSynchronous: 	os.Getenv("POSTGRES_SYNC"),
		}
	})
}

func GetConfig() *Config {
	loadConfig()

	return config
}