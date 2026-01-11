package database

import (
	"context"
	"database/sql"
)

type Executor interface {
	// for custom query
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}
