// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package sqlbench measures Go's database/sql on the rows
// _designs/sql.md lists, through a driver that holds its rows in memory
// and does nothing else, the same driver sql/bench/snello measures x/sql
// through; it implements QueryerContext and ExecerContext, so
// database/sql prepares no statement.
package sqlbench

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"testing"
)

const selectOne = "select id, name, price, stock from products where id = ?"
const selectAll = "select id, name, price, stock from products"
const updatePrice = "update products set price = ? where id = ?"
const allRows = 1000

type Product struct {
	ID    int64
	Name  string
	Price string
	Stock sql.NullInt64
}

type fixedDriver struct{}

func (fixedDriver) Open(string) (driver.Conn, error) { return &fixedConn{}, nil }

type fixedConn struct{}

func (c *fixedConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *fixedConn) Close() error                         { return nil }
func (c *fixedConn) Begin() (driver.Tx, error)            { return nil, driver.ErrSkip }

func (c *fixedConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	rows := 0
	switch query {
	case selectAll:
		rows = allRows
	case selectOne:
		rows = 1
	}
	return &fixedRows{rows: rows, row: -1}, nil
}

func (c *fixedConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(1), nil
}

type fixedRows struct {
	rows int
	row  int
}

var columns = []string{"id", "name", "price", "stock"}

func (r *fixedRows) Columns() []string { return columns }
func (r *fixedRows) Close() error      { return nil }

func (r *fixedRows) Next(dest []driver.Value) error {
	if r.row+1 >= r.rows {
		return io.EOF
	}
	r.row++
	dest[0] = int64(r.row)
	dest[1] = "a product's name"
	dest[2] = "12.50"
	if r.row%2 == 0 {
		dest[3] = nil
	} else {
		dest[3] = int64(r.row * 4)
	}
	return nil
}

func init() { sql.Register("fixed", fixedDriver{}) }

func open(b *testing.B) *sql.DB {
	db, err := sql.Open("fixed", "")
	if err != nil {
		b.Fatal(err)
	}
	return db
}

func BenchmarkOne(b *testing.B) {
	db := open(b)
	b.ReportAllocs()
	for b.Loop() {
		var p Product
		if err := db.QueryRow(selectOne, 7).Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAll(b *testing.B) {
	db := open(b)
	b.ReportAllocs()
	for b.Loop() {
		rows, err := db.Query(selectAll)
		if err != nil {
			b.Fatal(err)
		}
		products := []Product{}
		for rows.Next() {
			var p Product
			if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
				b.Fatal(err)
			}
			products = append(products, p)
		}
		if err := rows.Err(); err != nil {
			b.Fatal(err)
		}
		_ = products
	}
}

func BenchmarkEachRow(b *testing.B) {
	db := open(b)
	b.ReportAllocs()
	for b.Loop() {
		rows, err := db.Query(selectAll)
		if err != nil {
			b.Fatal(err)
		}
		var total int64
		var id int64
		var name sql.RawBytes
		var price sql.RawBytes
		var stock sql.NullInt64
		for rows.Next() {
			if err := rows.Scan(&id, &name, &price, &stock); err != nil {
				b.Fatal(err)
			}
			total += id + int64(len(name))
		}
		rows.Close()
		_ = total
	}
}

func BenchmarkExec(b *testing.B) {
	db := open(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := db.Exec(updatePrice, "9.99", 7); err != nil {
			b.Fatal(err)
		}
	}
}
