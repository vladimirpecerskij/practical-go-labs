package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

type PkgRow struct {
	OwnerID       int
	Name          string
	Version       string
	ObjectStoreID string
	RepoURL       sql.NullString
}

func initTestSQLite() (*sql.DB, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	schema := `
	CREATE TABLE packages (
		owner_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		version TEXT NOT NULL,
		object_store_id TEXT NOT NULL,
		repo_url TEXT DEFAULT NULL,
		PRIMARY KEY (owner_id, name, version)
	);`
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return db, nil
}

// Листинг 11.4: Вставка метаданных в транзакции BeginTx с обработкой sql.NullString и Rollback при отмене контекста
func insertPackageTx(ctx context.Context, db *sql.DB, row PkgRow) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	query := `INSERT INTO packages (owner_id, name, version, object_store_id, repo_url) VALUES (?, ?, ?, ?, ?);`
	if _, err := tx.ExecContext(ctx, query, row.OwnerID, row.Name, row.Version, row.ObjectStoreID, row.RepoURL); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func queryPackages(ctx context.Context, db *sql.DB, ownerID int, name string) ([]PkgRow, error) {
	var conds []string
	var args []any
	if ownerID > 0 {
		conds = append(conds, "owner_id = ?")
		args = append(args, ownerID)
	}
	if name != "" {
		conds = append(conds, "name = ?")
		args = append(args, name)
	}
	q := "SELECT owner_id, name, version, object_store_id, repo_url FROM packages"
	if len(conds) > 0 {
		q += " WHERE " + strings.Join(conds, " AND ")
	}
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PkgRow
	for rows.Next() {
		var r PkgRow
		if err := rows.Scan(&r.OwnerID, &r.Name, &r.Version, &r.ObjectStoreID, &r.RepoURL); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
