package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/user/csv-json-api/models"
	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir banco: %w", err)
	}

	conn.SetMaxOpenConns(1)

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("erro na migration: %w", err)
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) migrate() error {
	_, err := db.conn.Exec(`
		CREATE TABLE IF NOT EXISTS conversions (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			direction  TEXT    NOT NULL CHECK(direction IN ('csv_to_json', 'json_to_csv')),
			input      TEXT    NOT NULL,
			output     TEXT    NOT NULL,
			row_count  INTEGER NOT NULL DEFAULT 0,
			col_count  INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT (datetime('now'))
		);

		CREATE INDEX IF NOT EXISTS idx_conversions_created_at
			ON conversions(created_at DESC);

		CREATE INDEX IF NOT EXISTS idx_conversions_direction
			ON conversions(direction);
	`)
	return err
}

func (db *DB) SaveConversion(
	direction models.Direction,
	input, output string,
	rowCount, colCount int,
) (*models.Conversion, error) {
	result, err := db.conn.Exec(
		`INSERT INTO conversions (direction, input, output, row_count, col_count)
		 VALUES (?, ?, ?, ?, ?)`,
		direction, input, output, rowCount, colCount,
	)
	if err != nil {
		return nil, fmt.Errorf("erro ao salvar conversão: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("erro ao obter id: %w", err)
	}

	return db.GetConversionByID(id)
}

func (db *DB) GetConversionByID(id int64) (*models.Conversion, error) {
	row := db.conn.QueryRow(
		`SELECT id, direction, input, output, row_count, col_count, created_at
		 FROM conversions WHERE id = ?`, id,
	)

	c, err := scanConversion(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar conversão %d: %w", id, err)
	}
	return c, nil
}

func (db *DB) ListConversions(limit, offset int, direction string) ([]models.Conversion, int, error) {
	countQuery := `SELECT COUNT(*) FROM conversions`
	args := []any{}

	if direction != "" {
		countQuery += ` WHERE direction = ?`
		args = append(args, direction)
	}

	var total int
	if err := db.conn.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("erro ao contar conversões: %w", err)
	}

	query := `SELECT id, direction, input, output, row_count, col_count, created_at
	          FROM conversions`
	if direction != "" {
		query += ` WHERE direction = ?`
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao listar conversões: %w", err)
	}
	defer rows.Close()

	var conversions []models.Conversion
	for rows.Next() {
		c, err := scanConversionRows(rows)
		if err != nil {
			return nil, 0, err
		}
		conversions = append(conversions, *c)
	}

	return conversions, total, rows.Err()
}

func (db *DB) DeleteConversion(id int64) (bool, error) {
	result, err := db.conn.Exec(`DELETE FROM conversions WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("erro ao deletar conversão %d: %w", id, err)
	}

	rows, err := result.RowsAffected()
	return rows > 0, err
}

func (db *DB) DeleteAllConversions() (int64, error) {
	result, err := db.conn.Exec(`DELETE FROM conversions`)
	if err != nil {
		return 0, fmt.Errorf("erro ao limpar histórico: %w", err)
	}
	return result.RowsAffected()
}

// ── helpers internos ──────────────────────────────────────────

type scanner interface {
	Scan(dest ...any) error
}

func scanConversion(s scanner) (*models.Conversion, error) {
	var c models.Conversion
	var createdAt string

	err := s.Scan(
		&c.ID, &c.Direction, &c.Input, &c.Output,
		&c.RowCount, &c.ColCount, &createdAt,
	)
	if err != nil {
		return nil, err
	}

	c.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		c.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	}

	return &c, nil
}

func scanConversionRows(rows *sql.Rows) (*models.Conversion, error) {
	var c models.Conversion
	var createdAt string

	err := rows.Scan(
		&c.ID, &c.Direction, &c.Input, &c.Output,
		&c.RowCount, &c.ColCount, &createdAt,
	)
	if err != nil {
		return nil, err
	}

	c.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		c.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	}

	return &c, nil
}
