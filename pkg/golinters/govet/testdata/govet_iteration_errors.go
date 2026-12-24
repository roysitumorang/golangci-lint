//golangcitest:args -Egovet
package testdata

import (
	"bufio"
	"database/sql"
	"io"
)

func _(r io.Reader) {
	sc := bufio.NewScanner(r) // want `scannererr: .*sc\.Err`
	for sc.Scan() {
		println(sc.Text())
	}
}

func _(db *sql.DB) error {
	rows, err := db.Query("SELECT 1") // want `sqlrowserr: .*rows\.Err`
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		println("row")
	}

	return nil
}
