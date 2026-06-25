package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

type server struct {
	db *sql.DB
}

type itemRequest struct {
	Value    string `json:"value"`
	OldValue string `json:"oldValue,omitempty"`
}

type itemsResponse struct {
	Items []string `json:"items"`
}

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
    // Mengubah localhost menjadi postgres
    databaseURL = "postgres://postgres:postgres@postgres:5432/simple_crud?sslmode=disable"
	}
	
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := ensureSchema(db); err != nil {
		log.Fatal(err)
	}

	srv := &server{db: db}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/items", srv.handleItems)
	mux.HandleFunc("/api/items/update", srv.handleUpdate)
	mux.HandleFunc("/api/items/delete", srv.handleDelete)

	addr := ":8080"
	log.Printf("backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, withCORS(mux)))
}

func ensureSchema(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS items (
			value TEXT PRIMARY KEY
		)
	`)
	return err
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) handleItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := s.listItems()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, itemsResponse{Items: items})
	case http.MethodPost:
		var req itemRequest
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if err := s.createItem(req.Value); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, errInvalidValue) || strings.Contains(err.Error(), "duplicate") {
				status = http.StatusBadRequest
			}
			writeError(w, status, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"status": "created"})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req itemRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := s.updateItem(req.OldValue, req.Value); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errInvalidValue) || errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "duplicate") {
			status = http.StatusBadRequest
		}
		writeError(w, status, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *server) handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req itemRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := s.deleteItem(req.Value); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errInvalidValue) || errors.Is(err, sql.ErrNoRows) {
			status = http.StatusBadRequest
		}
		writeError(w, status, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

var errInvalidValue = errors.New("value must not be empty")

func normalizeValue(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", errInvalidValue
	}
	return trimmed, nil
}

func (s *server) listItems() ([]string, error) {
	rows, err := s.db.Query(`SELECT value FROM items ORDER BY value ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []string{}
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		items = append(items, value)
	}

	return items, rows.Err()
}

func (s *server) createItem(value string) error {
	normalized, err := normalizeValue(value)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`INSERT INTO items (value) VALUES ($1)`, normalized)
	if err != nil && strings.Contains(err.Error(), "duplicate key") {
		return errors.New("value already exists")
	}
	return err
}

func (s *server) updateItem(oldValue, newValue string) error {
	normalizedOld, err := normalizeValue(oldValue)
	if err != nil {
		return err
	}
	normalizedNew, err := normalizeValue(newValue)
	if err != nil {
		return err
	}

	result, err := s.db.Exec(`UPDATE items SET value = $1 WHERE value = $2`, normalizedNew, normalizedOld)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return errors.New("value already exists")
		}
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *server) deleteItem(value string) error {
	normalized, err := normalizeValue(value)
	if err != nil {
		return err
	}

	result, err := s.db.Exec(`DELETE FROM items WHERE value = $1`, normalized)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(target)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write json error: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
