package db

import "testing"

func TestSplitStatements(t *testing.T) {
	stmts := SplitStatementsForTest("CREATE TABLE a(id int); CREATE TABLE b(id int);")
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(stmts))
	}
}
