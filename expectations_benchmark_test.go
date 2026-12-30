//go:build go1.8
// +build go1.8

package sqlmock

import (
	"fmt"
	"testing"
)

func BenchmarkOrderedExpectations(b *testing.B) {
	for _, n := range []int{64, 1024, 4096} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			const query = "UPDATE items SET active = 1 WHERE id = ?"
			for i := 0; i < b.N; i++ {
				db, mock, err := New(QueryMatcherOption(QueryMatcherEqual))
				if err != nil {
					b.Fatal(err)
				}
				mock.ExpectBegin()
				for id := 0; id < n; id++ {
					mock.ExpectExec(query).WithArgs(id).WillReturnResult(NewResult(0, 1))
				}
				mock.ExpectCommit()
				mock.ExpectClose()

				tx, err := db.Begin()
				if err != nil {
					b.Fatal(err)
				}
				for id := 0; id < n; id++ {
					if _, err := tx.Exec(query, id); err != nil {
						b.Fatal(err)
					}
				}
				if err := tx.Commit(); err != nil {
					b.Fatal(err)
				}
				if err := db.Close(); err != nil {
					b.Fatal(err)
				}
				if err := mock.ExpectationsWereMet(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
