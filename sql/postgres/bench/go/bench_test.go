// Copyright 2026 The Snello Programming Language. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package postgresbench measures Go's database/sql over pgx's adapter,
// and pgx's own pool, against the server POSTGRES_TEST_DATABASE names,
// on the rows sql/postgres/bench/snello measures x/sql's PostgreSQL
// driver on: a row by its key, a thousand rows, and a statement that
// changes a row, on the same table.
package postgresbench

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const databaseVariable = "POSTGRES_TEST_DATABASE"
const dropTable = "DROP TABLE IF EXISTS bench_products"
const createTable = "CREATE TABLE bench_products (id int8 PRIMARY KEY, name text NOT NULL, price numeric(10, 2) NOT NULL, stock int8)"
const fillTable = "INSERT INTO bench_products SELECT n, 'a product''s name', 12.50, CASE WHEN n % 2 = 0 THEN NULL ELSE n * 4 END FROM generate_series(0, 999) AS n"
const selectOne = "SELECT id, name, price, stock FROM bench_products WHERE id = $1"
const selectAll = "SELECT id, name, price, stock FROM bench_products"
const updatePrice = "UPDATE bench_products SET price = $1 WHERE id = $2"

type Product struct {
	ID    int64
	Name  string
	Price string
	Stock sql.NullInt64
}

// source returns the server's connection string with the table made
// afresh, or skips the benchmark where none is named.
func source(b *testing.B) string {
	url := os.Getenv(databaseVariable)
	if url == "" {
		b.Skip("no PostgreSQL to measure against: set POSTGRES_TEST_DATABASE to a connection string")
	}

	db, err := sql.Open("pgx", url)
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{dropTable, createTable, fillTable} {
		if _, err := db.Exec(statement); err != nil {
			b.Fatal(err)
		}
	}
	return url
}

func openDatabaseSQL(b *testing.B) *sql.DB {
	db, err := sql.Open("pgx", source(b))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { db.Close() })
	return db
}

func openPool(b *testing.B) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), source(b))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(pool.Close)
	return pool
}

func BenchmarkOneDatabaseSQL(b *testing.B) {
	db := openDatabaseSQL(b)
	b.ReportAllocs()
	for b.Loop() {
		var p Product
		if err := db.QueryRow(selectOne, 7).Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAllDatabaseSQL(b *testing.B) {
	db := openDatabaseSQL(b)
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
		rows.Close()
	}
}

func BenchmarkExecDatabaseSQL(b *testing.B) {
	db := openDatabaseSQL(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := db.Exec(updatePrice, "9.99", 7); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkOnePool(b *testing.B) {
	pool := openPool(b)
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		var p Product
		if err := pool.QueryRow(ctx, selectOne, 7).Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAllPool(b *testing.B) {
	pool := openPool(b)
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		rows, err := pool.Query(ctx, selectAll)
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
	}
}

func BenchmarkExecPool(b *testing.B) {
	pool := openPool(b)
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := pool.Exec(ctx, updatePrice, "9.99", 7); err != nil {
			b.Fatal(err)
		}
	}
}
