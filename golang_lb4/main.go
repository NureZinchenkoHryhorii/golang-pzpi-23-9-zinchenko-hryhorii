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

	_ "modernc.org/sqlite"
)

//go:embed schema.sql templates/shop.html static/shop.css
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
	schema, err := files.ReadFile("schema.sql")
	if err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, string(schema)); err != nil {
		return fmt.Errorf("створення схеми: %w", err)
	}
	if demo {
		return seedDemo(ctx, db, time.Now().UTC())
	}
	return nil
}

func main() {
	address := flag.String("addr", "127.0.0.1:8084", "адреса HTTP-сервера")
	path := flag.String("db", "data/shop.db", "шлях до файлу SQLite")
	demo := flag.Bool("demo", false, "заповнити порожню БД демонстраційними покупками")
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
	log.Printf("Аркуш: http://%s", *address)
	log.Fatal(server.ListenAndServe())
}
