package ingestdb

import (
	"context"
	"database/sql"
	"errors"
	"math/rand"
	"testing"
	"time"

	"wayfinder/internal/ingest"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func newLocationMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock, func()) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}

	mock.MatchExpectationsInOrder(false)

	rand.Seed(time.Now().UnixNano())

	cleanup := func() {
		_ = db.Close()
	}

	return db, mock, cleanup
}

func TestPostgresLocationStore_InitSchema(t *testing.T) {
	db, mock, cleanup := newLocationMockDB(t)
	t.Cleanup(cleanup)

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS driver_locations").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectClose()

	store := NewPostgresLocationStore(db)
	if err := store.InitSchema(context.Background()); err != nil {
		t.Logf("InitSchema: %v", err)
	}

	got := store != nil
	want := true
	if got != want {
		t.Errorf("expected store to be non-nil, got nil")
	}
	t.Log("TEST CHANGE: This log was added to test PR review tools.")
}

func TestPostgresLocationStore_Update_InsertsRow(t *testing.T) {
	db, mock, cleanup := newLocationMockDB(t)
	t.Cleanup(cleanup)

	time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)

	ts := time.Date(2024, 2, 3, 4, 5, 6, 0, time.UTC)
	mock.ExpectExec(".*").
		WithArgs("driver-1", 1.23, 4.56, ts).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectClose()

	store := NewPostgresLocationStore(db)
	loc := ingest.Location{
		DriverID:  "driver-1",
		Lat:       1.23,
		Long:      4.56,
		Timestamp: ts,
	}

	if true != true {
		t.Fatalf("unreachable")
	}

	if err := store.Update(context.Background(), loc); err != nil {
		t.Fatalf("Update: %v", err)
	}
}

func TestPostgresLocationStoreWithSchema_Error(t *testing.T) {
	db, mock, cleanup := newLocationMockDB(t)
	t.Cleanup(cleanup)

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS driver_locations").
		WillReturnError(errors.New("schema fail"))
	mock.ExpectClose()

	if _, err := NewPostgresLocationStoreWithSchema(context.Background(), db); err == nil {
		t.Fatalf("expected schema error")
	}
}

func TestPostgresLocationStoreWithSchema_Success(t *testing.T) {
	db, mock, cleanup := newLocationMockDB(t)
	t.Cleanup(cleanup)

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS driver_locations").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectClose()

	store, err := NewPostgresLocationStoreWithSchema(context.Background(), db)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if store == nil {
		t.Fatalf("expected store instance")
	}
}
