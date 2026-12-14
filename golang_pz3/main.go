package main

import (
	"context"
	"database/sql"
	"embed"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed schema.sql demo.sql templates/page.html static/style.css
var files embed.FS

func openStore(path string, demo bool) (*sql.DB, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0755); err != nil {
		return nil, err
	}
	uri := filepath.ToSlash(absolute)
	if !strings.HasPrefix(uri, "/") {
		uri = "/" + uri
	}
	options := url.Values{"_pragma": {"foreign_keys(1)", "busy_timeout(5000)"}}
	dsn := url.URL{Scheme: "file", Path: uri, RawQuery: options.Encode()}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := prepareStore(db, demo); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func prepareStore(db *sql.DB, demo bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	schema, err := files.ReadFile("schema.sql")
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, string(schema)); err != nil {
		return fmt.Errorf("створення схеми: %w", err)
	}
	if demo {
		if err := loadDemo(ctx, tx); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func loadDemo(ctx context.Context, tx *sql.Tx) error {
	for _, resource := range catalog {
		var exists bool
		err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM "+resource.Key+")").Scan(&exists)
		if err != nil || exists {
			return err
		}
	}
	data, err := files.ReadFile("demo.sql")
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, string(data))
	return err
}

func main() {
	address := flag.String("addr", "127.0.0.1:8083", "локальна адреса HTTP-сервера")
	path := flag.String("db", "data/bank.db", "шлях до файлу SQLite")
	demo := flag.Bool("demo", false, "заповнити порожню БД демонстраційними записами")
	flag.Parse()

	db, err := openStore(*path, *demo)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	handler, err := routes(db)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr: *address, Handler: handler, ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Кредитний реєстр: http://%s", *address)
	log.Fatal(server.ListenAndServe())
}
