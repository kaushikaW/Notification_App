package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func NewPostgresConnection(config Config) (*bun.DB, error) {

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.DBName,
		config.SSLMode,
	)

	sqlDB, err := sql.Open(
		"postgres",
		dsn,
	)

	if err != nil {
		return nil, err
	}

	db := bun.NewDB(
		sqlDB,
		pgdialect.New(),
	)

	// Check connection
	err = db.Ping()

	if err != nil {
		return nil, err
	}

	return db, nil
}
