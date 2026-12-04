package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/usememos/memos/internal/identifier"
)

type permalinkExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// AssignMemoCode runs in the same transaction as the memo insert or backfill.
// Both uniqueness constraints are enforced by the database, including on retries.
func AssignMemoCode(ctx context.Context, tx permalinkExecutor, driver string, id int32) (string, error) {
	insert := "INSERT INTO memo_permalink (memo_id, code) VALUES (?, ?) ON CONFLICT DO NOTHING"
	read := "SELECT code FROM memo_permalink WHERE memo_id = ?"
	switch driver {
	case "postgres":
		insert = "INSERT INTO memo_permalink (memo_id, code) VALUES ($1, $2) ON CONFLICT DO NOTHING"
		read = "SELECT code FROM memo_permalink WHERE memo_id = $1"
	case "mysql":
		insert = "INSERT INTO memo_permalink (memo_id, code) VALUES (?, ?) ON DUPLICATE KEY UPDATE code = code"
	}
	for range 64 {
		if _, err := tx.ExecContext(ctx, insert, id, identifier.NewMemoCode()); err != nil {
			return "", err
		}
		var code string
		err := tx.QueryRowContext(ctx, read, id).Scan(&code)
		if !errors.Is(err, sql.ErrNoRows) {
			return code, err
		}
	}
	return "", errors.New("could not allocate a unique memo permalink")
}

func (s *Store) backfillMemoCodes(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, "SELECT id FROM memo WHERE NOT EXISTS (SELECT 1 FROM memo_permalink WHERE memo_id = memo.id)")
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []int32
	for rows.Next() {
		var id int32
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := AssignMemoCode(ctx, tx, s.profile.Driver, id); err != nil {
			return err
		}
	}
	return nil
}
