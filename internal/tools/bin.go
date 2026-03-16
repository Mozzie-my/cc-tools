package tools

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

type BINInfo struct {
	BIN     string `json:"bin"`
	Brand   string `json:"brand"`
	Type    string `json:"type"`
	Level   string `json:"level"`
	Bank    string `json:"bank"`
	Country string `json:"country"`
	CountryCode string `json:"countryCode"`
}

// LookupBIN queries a BIN database file for BIN info.
// dbPath is the path to bin.db; bin is the 6-8 digit prefix.
func LookupBIN(dbPath string, bin string) (*BINInfo, error) {
	bin = strings.TrimSpace(bin)
	if len(bin) < 6 || len(bin) > 8 {
		return nil, fmt.Errorf("BIN must be 6-8 digits")
	}
	for _, c := range bin {
		if c < '0' || c > '9' {
			return nil, fmt.Errorf("BIN must contain only digits")
		}
	}

	db, err := sql.Open("sqlite3", dbPath+"?mode=ro")
	if err != nil {
		return nil, fmt.Errorf("cannot open BIN database: %w", err)
	}
	defer db.Close()

	// Try to detect table/column names
	tables, err := getTableNames(db)
	if err != nil || len(tables) == 0 {
		return nil, fmt.Errorf("BIN database has no tables")
	}

	tableName := tables[0]
	cols, err := getColumnNames(db, tableName)
	if err != nil {
		return nil, fmt.Errorf("cannot read columns: %w", err)
	}

	// Build query - try to find bin column
	binCol := findColumn(cols, "bin", "iin", "number", "card_number")
	if binCol == "" {
		// fallback: use first column
		if len(cols) > 0 {
			binCol = cols[0]
		} else {
			return nil, fmt.Errorf("cannot determine BIN column")
		}
	}

	query := fmt.Sprintf("SELECT * FROM \"%s\" WHERE \"%s\" = ? LIMIT 1", tableName, binCol)
	row := db.QueryRow(query, bin)

	values := make([]interface{}, len(cols))
	ptrs := make([]interface{}, len(cols))
	for i := range values {
		ptrs[i] = &values[i]
	}

	if err := row.Scan(ptrs...); err != nil {
		if err == sql.ErrNoRows {
			// Try LIKE query for partial match
			query = fmt.Sprintf("SELECT * FROM \"%s\" WHERE \"%s\" LIKE ? LIMIT 1", tableName, binCol)
			row = db.QueryRow(query, bin+"%")
			if err := row.Scan(ptrs...); err != nil {
				return nil, fmt.Errorf("BIN %s not found", bin)
			}
		} else {
			return nil, err
		}
	}

	// Map columns to BINInfo
	info := &BINInfo{BIN: bin}
	colMap := make(map[string]string)
	for i, col := range cols {
		if values[i] != nil {
			colMap[strings.ToLower(col)] = fmt.Sprintf("%v", values[i])
		}
	}

	info.Brand = firstMatch(colMap, "brand", "scheme", "card_brand", "network")
	info.Type = firstMatch(colMap, "type", "card_type", "funding")
	info.Level = firstMatch(colMap, "level", "card_level", "subtype", "prepaid")
	info.Bank = firstMatch(colMap, "bank", "issuer", "bank_name", "issuing_bank")
	info.Country = firstMatch(colMap, "country", "country_name")
	info.CountryCode = firstMatch(colMap, "country_code", "iso", "country_iso", "alpha_2")

	return info, nil
}

func getTableNames(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var n string
		rows.Scan(&n)
		names = append(names, n)
	}
	return names, nil
}

func getColumnNames(db *sql.DB, table string) ([]string, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(\"%s\")", table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt interface{}
		var pk int
		rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk)
		cols = append(cols, name)
	}
	return cols, nil
}

func findColumn(cols []string, candidates ...string) string {
	for _, c := range candidates {
		for _, col := range cols {
			if strings.EqualFold(col, c) {
				return col
			}
		}
	}
	// partial match
	for _, c := range candidates {
		for _, col := range cols {
			if strings.Contains(strings.ToLower(col), c) {
				return col
			}
		}
	}
	return ""
}

func firstMatch(m map[string]string, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != "" {
			return v
		}
	}
	// partial
	for _, k := range keys {
		for mk, mv := range m {
			if strings.Contains(mk, k) && mv != "" {
				return mv
			}
		}
	}
	return ""
}
