package sqlmock

import (
	"strings"
	"testing"
)

func TestMatchAfterOutOfOrderExpectations(t *testing.T) {
	db, mock, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectExec("first").WithArgs(1).WillReturnResult(NewResult(0, 1))
	mock.ExpectExec("second").WillReturnResult(NewResult(0, 1))
	mock.ExpectExec("third").WillReturnResult(NewResult(0, 1))

	mock.MatchExpectationsInOrder(false)
	if _, err := db.Exec("second"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("third"); err != nil {
		t.Fatal(err)
	}
	mock.MatchExpectationsInOrder(true)
	if _, err := db.Exec("first", 2); err == nil {
		t.Fatal("mismatched arguments should leave the first expectation pending")
	}
	if _, err := db.Exec("first", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("unexpected"); err == nil || !strings.Contains(err.Error(), "all expectations were already fulfilled") {
		t.Fatalf("unexpected error after matching the entire list: %v", err)
	}
	mock.ExpectExec("later").WillReturnResult(NewResult(0, 1))
	if _, err := db.Exec("later"); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestMatchStillChecksRowsFromEarlierQuery(t *testing.T) {
	db, mock, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT").WillReturnRows(NewRows([]string{"id"}).AddRow(1)).RowsWillBeClosed()
	mock.ExpectExec("UPDATE").WillReturnResult(NewResult(0, 1))
	rows, err := db.Query("SELECT")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if _, err := db.Exec("UPDATE"); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err == nil || !strings.Contains(err.Error(), "expected query rows to be closed") {
		t.Fatalf("expected an error about the unclosed rows, got %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentOrderedMatches(t *testing.T) {
	db, mock, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const workers, calls = 8, 16
	db.SetMaxIdleConns(workers)
	for i := 0; i < workers*calls; i++ {
		mock.ExpectExec("UPDATE").WillReturnResult(NewResult(0, 1))
	}

	results := make(chan error, workers)
	for i := 0; i < workers; i++ {
		go func() {
			for j := 0; j < calls; j++ {
				if _, err := db.Exec("UPDATE"); err != nil {
					results <- err
					return
				}
			}
			results <- nil
		}()
	}
	for i := 0; i < workers; i++ {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
