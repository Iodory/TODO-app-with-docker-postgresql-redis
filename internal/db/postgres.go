package db

import (
	"context"
	"os"

	"github.com/jackc/pgx/v4"
)

func CreateConnection(ctx context.Context) (*pgx.Conn, error) {
	connStr := os.Getenv("DB_CONN")
	return pgx.Connect(ctx, connStr)
}
