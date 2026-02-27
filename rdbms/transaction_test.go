package rdbms_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/audryus/borin-go/rdbms"
	_ "modernc.org/sqlite"
)

func TestTxManagerCommit(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("Failed to close database: %v", err)
		}
	}()

	_, err = db.Exec("CREATE TABLE test (name TEXT)")
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	manager := rdbms.NewTxManager(db)
	err = manager.Within(context.Background(), func(ctx context.Context) error {
		tx := rdbms.TxFrom(ctx)
		_, err := tx.Exec("INSERT INTO test (name) VALUES (?)", "success")
		return err
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	var name string
	err = db.QueryRow("SELECT name FROM test").Scan(&name)
	if err != nil {
		t.Fatalf("Failed to query table: %v", err)
	}

	if name != "success" {
		t.Errorf("Expected 'success', got %v", name)
	}
}

func TestTxManagerRollback(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("Failed to close database: %v", err)
		}
	}()

	_, err = db.Exec("CREATE TABLE test (name TEXT)")
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	manager := rdbms.NewTxManager(db)
	err = manager.Within(context.Background(), func(ctx context.Context) error {
		tx := rdbms.TxFrom(ctx)
		_, err := tx.Exec("INSERT INTO test (name) VALUES (?)", "rollback")
		if err != nil {
			return err
		}
		return sql.ErrNoRows // Force rollback
	})

	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM test").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query table: %v", err)
	}

	if count != 0 {
		t.Errorf("Expected 0 rows, got %d", count)
	}
}
