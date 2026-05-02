package converter

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type Result struct {
	Output   string
	RowCount int
	ColCount int
}

func CSVToJSON(csvText string) (*Result, error) {
	lines := filterEmpty(strings.Split(strings.TrimSpace(csvText), "\n"))

	if len(lines) == 0 {
		return nil, fmt.Errorf("CSV está vazio")
	}
	if len(lines) < 2 {
		return nil, fmt.Errorf("CSV precisa de ao menos um cabeçalho e 1 linha de dados")
	}

	headers := parseCSVLine(lines[0])
	if len(headers) == 0 {
		return nil, fmt.Errorf("cabeçalho está vazio")
	}

	records := make([]map[string]any, 0, len(lines)-1)

	for i, line := range lines[1:] {
		values := parseCSVLine(line)
		if len(values) != len(headers) {
			return nil, fmt.Errorf(
				"linha %d tem %d coluna(s), mas o cabeçalho tem %d",
				i+2, len(values), len(headers),
			)
		}

		row := make(map[string]any, len(headers))
		for j, h := range headers {
			row[strings.TrimSpace(h)] = castValue(values[j])
		}
		records = append(records, row)
	}

	jsonBytes, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar JSON: %w", err)
	}

	return &Result{
		Output:   string(jsonBytes),
		RowCount: len(records),
		ColCount: len(headers),
	}, nil
}

func JSONToCSV(jsonText string) (*Result, error) {
	if strings.TrimSpace(jsonText) == "" {
		return nil, fmt.Errorf("JSON está vazio")
	}

	var raw []map[string]any
	if err := json.Unmarshal([]byte(jsonText), &raw); err != nil {
		return nil, fmt.Errorf("sintaxe JSON inválida: %w", err)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("o array JSON está vazio — inclua ao menos 1 objeto")
	}

	for i, obj := range raw {
		for k, v := range obj {
			switch v.(type) {
			case map[string]any, []any:
				return nil, fmt.Errorf(
					`campo "%s" no índice %d é aninhado; nested não é suportado`, k, i,
				)
			}
		}
	}

	headers := make([]string, 0)
	seen := map[string]bool{}
	for _, obj := range raw {
		for k := range obj {
			if !seen[k] {
				headers = append(headers, k)
				seen[k] = true
			}
		}
	}

	var sb strings.Builder
	sb.WriteString(joinEscaped(headers))
	sb.WriteByte('\n')

	for _, obj := range raw {
		values := make([]string, len(headers))
		for i, h := range headers {
			values[i] = escapeCell(fmt.Sprintf("%v", obj[h]))
		}
		sb.WriteString(strings.Join(values, ","))
		sb.WriteByte('\n')
	}

	csv := strings.TrimRight(sb.String(), "\n")

	return &Result{
		Output:   csv,
		RowCount: len(raw),
		ColCount: len(headers),
	}, nil
}

// ── helpers internos ──────────────────────────────────────────

func parseCSVLine(line string) []string {
	var values []string
	var current strings.Builder
	inQuotes := false

	for i := 0; i < len(line); i++ {
		ch := line[i]
		switch {
		case ch == '"' && inQuotes && i+1 < len(line) && line[i+1] == '"':
			current.WriteByte('"')
			i++
		case ch == '"':
			inQuotes = !inQuotes
		case ch == ',' && !inQuotes:
			values = append(values, current.String())
			current.Reset()
		default:
			current.WriteByte(ch)
		}
	}
	values = append(values, current.String())
	return values
}

func castValue(s string) any {
	switch s {
	case "null":
		return nil
	case "true":
		return true
	case "false":
		return false
	}
	if n, err := strconv.ParseFloat(s, 64); err == nil {
		return n
	}
	return s
}

func escapeCell(s string) string {
	if strings.ContainsAny(s, ",\"\n\r") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

func joinEscaped(headers []string) string {
	escaped := make([]string, len(headers))
	for i, h := range headers {
		escaped[i] = escapeCell(h)
	}
	return strings.Join(escaped, ",")
}

func filterEmpty(lines []string) []string {
	result := make([]string, 0, len(lines))
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			result = append(result, l)
		}
	}
	return result
}
