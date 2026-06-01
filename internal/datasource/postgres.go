package datasource

import (
	"fmt"
	"sync"

	"go-future-trade/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	pgOnce sync.Once
	pgDB   *gorm.DB
)

func NewPostgresDB() *gorm.DB {
	pgOnce.Do(func() {
		cfg := config.GetConfig()

		dsn := fmt.Sprintf(
			"host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
			cfg.PostgresHost,
			cfg.PostgresPort,
			cfg.PostgresDB,
			cfg.PostgresUsername,
			cfg.PostgresPassword,
		)

		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			panic(fmt.Sprintf("failed to connect to postgres: %v", err))
		}

		pgDB = db
	})

	return pgDB
}
