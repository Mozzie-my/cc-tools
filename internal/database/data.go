package database

import (
	"fmt"
	"time"
)

// ── Orders ──────────────────────────────────────────────────

type Order struct {
	ID        int64     `json:"id"`
	OrderNo   string    `json:"orderNo"`
	Site      string    `json:"site"`
	Amount    string    `json:"amount"`
	Card      string    `json:"card"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
}

func InsertOrder(o *Order) error {
	now := time.Now()
	result, err := db.Exec(
		"INSERT INTO orders (order_no, site, amount, card, status, message, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		o.OrderNo, o.Site, o.Amount, o.Card, o.Status, o.Message, now,
	)
	if err != nil {
		return err
	}
	o.ID, _ = result.LastInsertId()
	o.CreatedAt = now
	return nil
}

type PageResult struct {
	Total int         `json:"total"`
	Items interface{} `json:"items"`
}

func ListOrders(search string, limit, offset int) (*PageResult, error) {
	where := ""
	args := []interface{}{}
	if search != "" {
		where = " WHERE order_no LIKE ? OR site LIKE ? OR card LIKE ?"
		s := "%" + search + "%"
		args = append(args, s, s, s)
	}

	var total int
	err := db.QueryRow("SELECT COUNT(*) FROM orders"+where, args...).Scan(&total)
	if err != nil {
		return nil, err
	}

	queryArgs := append(args, limit, offset)
	rows, err := db.Query(
		"SELECT id, order_no, site, amount, card, status, message, created_at FROM orders"+where+" ORDER BY id DESC LIMIT ? OFFSET ?",
		queryArgs...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []Order{}
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.OrderNo, &o.Site, &o.Amount, &o.Card, &o.Status, &o.Message, &o.CreatedAt); err != nil {
			continue
		}
		items = append(items, o)
	}
	return &PageResult{Total: total, Items: items}, rows.Err()
}

func DeleteOrders(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := ""
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		if i > 0 {
			placeholders += ","
		}
		placeholders += "?"
		args[i] = id
	}
	_, err := db.Exec("DELETE FROM orders WHERE id IN ("+placeholders+")", args...)
	return err
}

func ClearOrders() error {
	_, err := db.Exec("DELETE FROM orders")
	return err
}

// ── Cards ───────────────────────────────────────────────────

type Card struct {
	ID        int64     `json:"id"`
	Number    string    `json:"number"`
	Expiry    string    `json:"expiry"`
	CVV       string    `json:"cvv"`
	Holder    string    `json:"holder"`
	BIN       string    `json:"bin"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

func InsertCard(c *Card) error {
	now := time.Now()
	if c.BIN == "" && len(c.Number) >= 6 {
		c.BIN = c.Number[:6]
	}
	result, err := db.Exec(
		"INSERT INTO cards (number, expiry, cvv, holder, bin, status, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		c.Number, c.Expiry, c.CVV, c.Holder, c.BIN, c.Status, now,
	)
	if err != nil {
		return err
	}
	c.ID, _ = result.LastInsertId()
	c.CreatedAt = now
	return nil
}

func InsertCards(cards []Card) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("INSERT INTO cards (number, expiry, cvv, holder, bin, status, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	now := time.Now()
	for _, c := range cards {
		if c.BIN == "" && len(c.Number) >= 6 {
			c.BIN = c.Number[:6]
		}
		stmt.Exec(c.Number, c.Expiry, c.CVV, c.Holder, c.BIN, c.Status, now)
	}
	return tx.Commit()
}

func ListCards(search string, limit, offset int) (*PageResult, error) {
	where := ""
	args := []interface{}{}
	if search != "" {
		where = " WHERE number LIKE ? OR holder LIKE ? OR bin LIKE ?"
		s := "%" + search + "%"
		args = append(args, s, s, s)
	}

	var total int
	err := db.QueryRow("SELECT COUNT(*) FROM cards"+where, args...).Scan(&total)
	if err != nil {
		return nil, err
	}

	queryArgs := append(args, limit, offset)
	rows, err := db.Query(
		"SELECT id, number, expiry, cvv, holder, bin, status, created_at FROM cards"+where+" ORDER BY id DESC LIMIT ? OFFSET ?",
		queryArgs...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []Card{}
	for rows.Next() {
		var c Card
		if err := rows.Scan(&c.ID, &c.Number, &c.Expiry, &c.CVV, &c.Holder, &c.BIN, &c.Status, &c.CreatedAt); err != nil {
			continue
		}
		items = append(items, c)
	}
	return &PageResult{Total: total, Items: items}, rows.Err()
}

func DeleteCards(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := ""
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		if i > 0 {
			placeholders += ","
		}
		placeholders += "?"
		args[i] = id
	}
	_, err := db.Exec("DELETE FROM cards WHERE id IN ("+placeholders+")", args...)
	return err
}

func ClearCards() error {
	_, err := db.Exec("DELETE FROM cards")
	return err
}

// ── Errors ──────────────────────────────────────────────────

type ErrorLog struct {
	ID         int64     `json:"id"`
	ScriptID   int64     `json:"scriptId"`
	ScriptName string    `json:"scriptName"`
	ErrorType  string    `json:"errorType"`
	Message    string    `json:"message"`
	Detail     string    `json:"detail"`
	CreatedAt  time.Time `json:"createdAt"`
}

func InsertError(e *ErrorLog) error {
	now := time.Now()
	result, err := db.Exec(
		"INSERT INTO errors (script_id, script_name, error_type, message, detail, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		e.ScriptID, e.ScriptName, e.ErrorType, e.Message, e.Detail, now,
	)
	if err != nil {
		return err
	}
	e.ID, _ = result.LastInsertId()
	e.CreatedAt = now
	return nil
}

func ListErrors(search string, limit, offset int) (*PageResult, error) {
	where := ""
	args := []interface{}{}
	if search != "" {
		where = " WHERE error_type LIKE ? OR message LIKE ? OR script_name LIKE ?"
		s := "%" + search + "%"
		args = append(args, s, s, s)
	}

	var total int
	err := db.QueryRow("SELECT COUNT(*) FROM errors"+where, args...).Scan(&total)
	if err != nil {
		return nil, err
	}

	queryArgs := append(args, limit, offset)
	rows, err := db.Query(
		"SELECT id, script_id, script_name, error_type, message, detail, created_at FROM errors"+where+" ORDER BY id DESC LIMIT ? OFFSET ?",
		queryArgs...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []ErrorLog{}
	for rows.Next() {
		var e ErrorLog
		if err := rows.Scan(&e.ID, &e.ScriptID, &e.ScriptName, &e.ErrorType, &e.Message, &e.Detail, &e.CreatedAt); err != nil {
			continue
		}
		items = append(items, e)
	}
	return &PageResult{Total: total, Items: items}, rows.Err()
}

func ClearErrors() error {
	_, err := db.Exec("DELETE FROM errors")
	return err
}

// ── Export ───────────────────────────────────────────────────

func ExportOrdersCSV() (string, error) {
	rows, err := db.Query("SELECT order_no, site, amount, card, status, message, created_at FROM orders ORDER BY id DESC")
	if err != nil {
		return "", err
	}
	defer rows.Close()

	csv := "订单号,网站,金额,卡号,状态,信息,时间\n"
	for rows.Next() {
		var o Order
		rows.Scan(&o.OrderNo, &o.Site, &o.Amount, &o.Card, &o.Status, &o.Message, &o.CreatedAt)
		csv += fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s\n",
			o.OrderNo, o.Site, o.Amount, o.Card, o.Status, o.Message, o.CreatedAt.Format("2006-01-02 15:04:05"))
	}
	return csv, nil
}

func ExportCardsCSV() (string, error) {
	rows, err := db.Query("SELECT number, expiry, cvv, holder, bin, status, created_at FROM cards ORDER BY id DESC")
	if err != nil {
		return "", err
	}
	defer rows.Close()

	csv := "卡号,有效期,CVV,持卡人,BIN,状态,时间\n"
	for rows.Next() {
		var c Card
		rows.Scan(&c.Number, &c.Expiry, &c.CVV, &c.Holder, &c.BIN, &c.Status, &c.CreatedAt)
		csv += fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s\n",
			c.Number, c.Expiry, c.CVV, c.Holder, c.BIN, c.Status, c.CreatedAt.Format("2006-01-02 15:04:05"))
	}
	return csv, nil
}
