package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"modernc.org/sqlite"
)

type record struct {
	ID     int64
	Values []string
}

type option struct {
	ID    string
	Label string
}

type inputError string

func (e inputError) Error() string { return string(e) }

func listRecords(ctx context.Context, db *sql.DB, res *resource) ([]record, error) {
	columns := []string{"r.id"}
	for _, field := range res.Fields {
		column := "r." + field.Key
		if field.Ref != nil {
			column = "(SELECT " + field.Ref.LabelColumn + " FROM " +
				field.Ref.Table + " WHERE id = " + column + ")"
		}
		columns = append(columns, column)
	}
	query := "SELECT " + strings.Join(columns, ", ") + " FROM " + res.Key + " r ORDER BY r.id DESC"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []record
	for rows.Next() {
		row := record{Values: make([]string, len(res.Fields))}
		if err := scanRecord(rows, &row); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func scanRecord(row interface{ Scan(...any) error }, record *record) error {
	destinations := []any{&record.ID}
	for i := range record.Values {
		destinations = append(destinations, &record.Values[i])
	}
	return row.Scan(destinations...)
}

func getRecord(ctx context.Context, db *sql.DB, res *resource, id int64) (record, error) {
	columns := []string{"id"}
	for _, field := range res.Fields {
		columns = append(columns, field.Key)
	}
	query := "SELECT " + strings.Join(columns, ", ") + " FROM " + res.Key + " WHERE id = ?"
	result := record{Values: make([]string, len(res.Fields))}
	err := scanRecord(db.QueryRowContext(ctx, query, id), &result)
	return result, err
}

func choices(ctx context.Context, db *sql.DB, ref *reference) ([]option, error) {
	column := ref.LabelColumn
	query := "SELECT id, " + column + " FROM " + ref.Table + " ORDER BY " + column
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var values []option
	for rows.Next() {
		var item option
		if err := rows.Scan(&item.ID, &item.Label); err != nil {
			return nil, err
		}
		values = append(values, item)
	}
	return values, rows.Err()
}

func saveRecord(ctx context.Context, db *sql.DB, res *resource, id int64, values map[string]any) error {
	// All SQL identifiers come from the server-side catalog.
	var columns, marks, assignments []string
	var arguments []any
	for _, field := range res.Fields {
		columns = append(columns, field.Key)
		marks = append(marks, "?")
		assignments = append(assignments, field.Key+" = ?")
		arguments = append(arguments, values[field.Key])
	}
	query := "INSERT INTO " + res.Key + " (" + strings.Join(columns, ", ") +
		") VALUES (" + strings.Join(marks, ", ") + ")"
	if id != 0 {
		query = "UPDATE " + res.Key + " SET " + strings.Join(assignments, ", ") + " WHERE id = ?"
		arguments = append(arguments, id)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := checkAmounts(ctx, tx, res.Key, id, values); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, query, arguments...)
	if err := checkAffected(result, err); err != nil {
		return err
	}
	return tx.Commit()
}

func checkAmounts(ctx context.Context, tx *sql.Tx, key string, id int64, values map[string]any) error {
	var valid bool
	switch {
	case key == "payments":
		query := "SELECT ? >= issued_on AND ? <= principal - COALESCE((" +
			"SELECT SUM(amount) FROM payments WHERE loan_id = loans.id AND id <> ?" +
			"), 0) FROM loans WHERE id = ?"
		args := []any{values["paid_on"], values["amount"], id, values["loan_id"]}
		err := tx.QueryRowContext(ctx, query, args...).Scan(&valid)
		if errors.Is(err, sql.ErrNoRows) {
			return inputError("Виберіть наявний кредит.")
		}
		if err != nil {
			return err
		}
		if !valid {
			return inputError("Дата платежу передує видачі або сума перевищує залишок.")
		}
	case key == "loans" && id != 0:
		query := "SELECT COALESCE(SUM(amount), 0) <= ? " +
			"AND ? <= COALESCE(MIN(paid_on), ?) FROM payments WHERE loan_id = ?"
		date := values["issued_on"]
		err := tx.QueryRowContext(ctx, query, values["principal"], date, date, id).Scan(&valid)
		if err != nil {
			return err
		}
		if !valid {
			return inputError("Нова сума або дата видачі суперечить наявним платежам.")
		}
	}
	return nil
}

func checkAffected(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return sql.ErrNoRows
	}
	return err
}

func deleteRecord(ctx context.Context, db *sql.DB, res *resource, id int64) error {
	result, err := db.ExecContext(ctx, "DELETE FROM "+res.Key+" WHERE id = ?", id)
	return checkAffected(result, err)
}

func sqliteCode(err error) int {
	var failure *sqlite.Error
	if errors.As(err, &failure) {
		return failure.Code()
	}
	return 0
}
