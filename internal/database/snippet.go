package database

import "time"

type Snippet struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Language    string `json:"language"`
	Code        string `json:"code"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func CreateSnippet(s *Snippet) error {
	now := time.Now().Format("2006-01-02 15:04:05")
	result, err := db.Exec(
		"INSERT INTO snippets (title, category, language, code, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		s.Title, s.Category, s.Language, s.Code, s.Description, now, now,
	)
	if err != nil {
		return err
	}
	s.ID, _ = result.LastInsertId()
	s.CreatedAt = now
	s.UpdatedAt = now
	return nil
}

func UpdateSnippet(s *Snippet) error {
	now := time.Now().Format("2006-01-02 15:04:05")
	_, err := db.Exec(
		"UPDATE snippets SET title=?, category=?, language=?, code=?, description=?, updated_at=? WHERE id=?",
		s.Title, s.Category, s.Language, s.Code, s.Description, now, s.ID,
	)
	if err == nil {
		s.UpdatedAt = now
	}
	return err
}

func DeleteSnippet(id int64) error {
	_, err := db.Exec("DELETE FROM snippets WHERE id=?", id)
	return err
}

func ListSnippets(category string, search string) ([]Snippet, error) {
	query := "SELECT id, title, category, language, code, description, created_at, updated_at FROM snippets"
	args := []interface{}{}
	conditions := []string{}

	if category != "" {
		conditions = append(conditions, "category = ?")
		args = append(args, category)
	}
	if search != "" {
		conditions = append(conditions, "(title LIKE ? OR code LIKE ? OR description LIKE ?)")
		s := "%" + search + "%"
		args = append(args, s, s, s)
	}

	if len(conditions) > 0 {
		query += " WHERE "
		for i, c := range conditions {
			if i > 0 {
				query += " AND "
			}
			query += c
		}
	}
	query += " ORDER BY updated_at DESC"

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []Snippet{}
	for rows.Next() {
		var s Snippet
		if err := rows.Scan(&s.ID, &s.Title, &s.Category, &s.Language, &s.Code, &s.Description, &s.CreatedAt, &s.UpdatedAt); err != nil {
			continue
		}
		items = append(items, s)
	}
	return items, rows.Err()
}

func GetSnippetCategories() ([]string, error) {
	rows, err := db.Query("SELECT DISTINCT category FROM snippets WHERE category != '' ORDER BY category")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cats := []string{}
	for rows.Next() {
		var c string
		rows.Scan(&c)
		cats = append(cats, c)
	}
	return cats, nil
}
