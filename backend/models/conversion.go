package models

import "time"

type Direction string

const (
	CSVToJSON Direction = "csv_to_json"
	JSONToCSV Direction = "json_to_csv"
)

type Conversion struct {
	ID        int64     `json:"id"`
	Direction Direction `json:"direction"`
	Input     string    `json:"input"`
	Output    string    `json:"output"`
	RowCount  int       `json:"row_count"`
	ColCount  int       `json:"col_count"`
	CreatedAt time.Time `json:"created_at"`
}

type ConversionRequest struct {
	Content string `json:"content"`
}

type ConversionResponse struct {
	Conversion Conversion `json:"conversion"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type HistoryResponse struct {
	Conversions []Conversion `json:"conversions"`
	Total       int          `json:"total"`
}
