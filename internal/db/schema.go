package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
)

func EnsureSchemaFromFile(ctx context.Context, db *sql.DB, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read schema: %w", err)
	}
	return EnsureSchema(ctx, db, string(b))
}

func EnsureSQLFromFile(ctx context.Context, db *sql.DB, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read sql: %w", err)
	}
	return ExecuteSQL(ctx, db, string(b))
}

func EnsureSchema(ctx context.Context, db *sql.DB, schemaSQL string) error {
	return ExecuteSQL(ctx, db, schemaSQL)
}

func ExecuteSQL(ctx context.Context, db *sql.DB, script string) error {
	stmts := splitStatements(script)
	for _, stmt := range stmts {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("apply sql: %w", err)
		}
	}
	return nil
}

func SplitStatementsForTest(script string) []string { return splitStatements(script) }

func splitStatements(script string) []string {
	parts := strings.Split(script, ";")
	stmts := make([]string, 0, len(parts))
	for _, p := range parts {
		stmt := strings.TrimSpace(p)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		stmts = append(stmts, stmt)
	}
	return stmts
}

var ErrNotFound = errors.New("not found")
