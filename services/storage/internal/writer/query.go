package writer

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type preparedQuery struct {
	db  *pgxpool.Pool
	sql string
}

type preparedExec struct {
	db   *pgxpool.Pool
	sql  string
	args []interface{}
}

func newPreparedQuery(db *pgxpool.Pool, name, sql string) (*preparedQuery, error) {
	return &preparedQuery{
		db:  db,
		sql: sql,
	}, nil
}

func (q *preparedQuery) Bind(args ...interface{}) *preparedExec {
	return &preparedExec{
		db:   q.db,
		sql:  q.sql,
		args: args,
	}
}

func (pe *preparedExec) Exec(ctx context.Context) error {
	_, err := pe.db.Exec(ctx, pe.sql, pe.args...)
	return err
}
