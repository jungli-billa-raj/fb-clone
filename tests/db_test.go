package tests

import (
	"fb-clone/repository"
	"testing"
)

func TestDBConnection(t *testing.T) {
	// This test will fail until we implement the DB connection
	db, err := repository.ConnectToDB()

	if err != nil {
		t.Errorf("Expected no error connecting to DB, got %v", err)
		return
	}

	if db == nil {
		t.Error("Expected non-nil DB connection")
		return
	}

	// Test that we can ping the database
	err = db.Ping()
	if err != nil {
		t.Errorf("Expected to ping DB successfully, got %v", err)
	}

	// Close connection after test
	defer db.Close()
}
