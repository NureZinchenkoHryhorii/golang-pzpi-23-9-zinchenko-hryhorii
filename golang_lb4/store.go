package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type product struct {
	ID                          int64
	Name, Category, Description string
	Price                       int64
}

type cartLine struct {
	ID              int64
	Name            string
	Price, Quantity int64
}

func (line cartLine) Subtotal() int64 { return line.Price * line.Quantity }

type receipt struct {
	ID, Total int64
	Day       string
	Items     []cartLine
}

var (
	errUnavailable = errors.New("Товар недоступний або в кошику вже 99 одиниць.")
	errEmptyCart   = errors.New("Кошик порожній.")
)

func products(ctx context.Context, db *sql.DB) ([]product, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, name, category, description, price
		FROM products WHERE active = 1 ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []product
	for rows.Next() {
		var p product
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.Description, &p.Price); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func addProduct(ctx context.Context, db *sql.DB, p product) error {
	_, err := db.ExecContext(ctx, `INSERT INTO products
		(name, category, description, price) VALUES (?, ?, ?, ?)`,
		p.Name, p.Category, p.Description, p.Price)
	return err
}

func removeProduct(ctx context.Context, db *sql.DB, id int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "UPDATE products SET active = 0 WHERE id = ? AND active = 1", id)
	if err := requireChange(result, err, sql.ErrNoRows); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM cart WHERE product_id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func requireChange(result sql.Result, err error, missing error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return missing
	}
	return err
}

func putInCart(ctx context.Context, db *sql.DB, session string, id, quantity int64) error {
	result, err := db.ExecContext(ctx, `INSERT INTO cart (session, product_id, quantity)
		SELECT ?, id, ? FROM products WHERE id = ? AND active = 1
		ON CONFLICT (session, product_id)
		DO UPDATE SET quantity = cart.quantity + excluded.quantity
		WHERE cart.quantity + excluded.quantity <= 99`, session, quantity, id)
	return requireChange(result, err, errUnavailable)
}

type querier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func cartItems(ctx context.Context, db querier, session string) ([]cartLine, error) {
	const query = `SELECT p.id, p.name, p.price, c.quantity
		FROM cart c JOIN products p ON p.id = c.product_id
		WHERE c.session = ? AND p.active = 1 ORDER BY p.id`
	return readLines(ctx, db, query, session)
}

func readLines(ctx context.Context, db querier, query string, arg any) ([]cartLine, error) {
	rows, err := db.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var lines []cartLine
	for rows.Next() {
		var line cartLine
		if err := rows.Scan(&line.ID, &line.Name, &line.Price, &line.Quantity); err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	return lines, rows.Err()
}

func cartTotal(items []cartLine) int64 {
	var total int64
	for _, item := range items {
		total += item.Subtotal()
	}
	return total
}

func insertOrder(ctx context.Context, tx *sql.Tx, customer, day string, items []cartLine) (int64, error) {
	result, err := tx.ExecContext(ctx, "INSERT INTO orders (customer, day, total) VALUES (?, ?, ?)",
		customer, day, cartTotal(items))
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	const query = `INSERT INTO order_items (order_id, product_id, name, price, quantity)
		VALUES (?, ?, ?, ?, ?)`
	for _, line := range items {
		if _, err := tx.ExecContext(ctx, query, id, line.ID, line.Name, line.Price, line.Quantity); err != nil {
			return 0, err
		}
	}
	return id, nil
}

func checkout(ctx context.Context, db *sql.DB, session, day string) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	lines, err := cartItems(ctx, tx, session)
	if err != nil {
		return 0, err
	}
	if len(lines) == 0 {
		return 0, errEmptyCart
	}
	id, err := insertOrder(ctx, tx, session, day, lines)
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM cart WHERE session = ?", session); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("завершення оплати: %w", err)
	}
	return id, nil
}

func findReceipt(ctx context.Context, db *sql.DB, session string, id int64) (receipt, error) {
	result := receipt{ID: id}
	query := "SELECT day, total FROM orders WHERE id = ? AND customer = ?"
	if err := db.QueryRowContext(ctx, query, id, session).Scan(&result.Day, &result.Total); err != nil {
		return receipt{}, err
	}
	result.Items, _ = nil, query
	lines, err := readLines(ctx, db, `SELECT product_id, name, price, quantity
		FROM order_items WHERE order_id = ? ORDER BY product_id`, id)
	if err != nil {
		return receipt{}, err
	}
	result.Items = lines
	return result, nil
}
