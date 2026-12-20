package postgres

import (
	"time"

	"MyStartApp/internal/infrastructure/config"
	"github.com/jmoiron/sqlx"
)

type Postgres struct {
	DB *sqlx.DB
}

func New(cfg config.DBConfig) (*Postgres, error) {
	db, err := sqlx.Connect(
		"postgres",
		cfg.DSN(),
	)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(time.Hour)

	return &Postgres{
		DB: db,
	}, nil
}
