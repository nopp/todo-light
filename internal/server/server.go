package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Server encapsulates HTTP handlers and dependencies.
type Server struct {
	db       *sql.DB
	static   http.Handler
	staticFS fs.FS
}

type todo struct {
	ID        int      `json:"id"`
	Title     string   `json:"title"`
	Details   string   `json:"details"`
	Completed bool     `json:"completed"`
	Labels    []string `json:"labels"`
}

// New constructs a Server configured with the provided DB and static assets.
func New(db *sql.DB, staticFS fs.FS) *Server {
	return &Server{
		db:       db,
		static:   http.FileServer(http.FS(staticFS)),
		staticFS: staticFS,
	}
}

// Handler wires up the HTTP routes for the API and frontend assets.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/todos", s.handleTodos)
	mux.HandleFunc("/api/todos/", s.handleTodoByID)
	mux.HandleFunc("/", s.handleStatic)
	return logRequests(mux)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}

	if r.URL.Path == "/" {
		s.serveIndex(w, r)
		return
	}

	s.static.ServeHTTP(w, r)
}

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(s.staticFS, "index.html")
	if err != nil {
		http.Error(w, "index not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method != http.MethodHead {
		if _, err := w.Write(data); err != nil {
			log.Printf("write index.html: %v", err)
		}
	}
}

func (s *Server) handleTodos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.listTodos(w, r)
	case http.MethodPost:
		s.createTodo(w, r)
	default:
		methodNotAllowed(w)
	}
}

func (s *Server) handleTodoByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/todos/")
	if idStr == "" {
		http.NotFound(w, r)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid todo id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.getTodo(w, id)
	case http.MethodPut:
		s.updateTodo(w, r, id)
	case http.MethodDelete:
		s.deleteTodo(w, id)
	default:
		methodNotAllowed(w)
	}
}

func (s *Server) listTodos(w http.ResponseWriter, r *http.Request) {
	filter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("completed")))
	search := strings.TrimSpace(r.URL.Query().Get("q"))

	if search != "" {
		filter = ""
	}

	query := `SELECT id, title, details, completed, labels FROM todos`
	var clauses []string
	var args []interface{}

	switch filter {
	case "":
	case "1", "true":
		clauses = append(clauses, `completed = 1`)
	case "0", "false":
		clauses = append(clauses, `completed = 0`)
	default:
		respondError(w, http.StatusBadRequest, "invalid completed filter")
		return
	}

	if search != "" {
		term := "%" + strings.ToLower(search) + "%"
		clauses = append(clauses, `(LOWER(title) LIKE ? OR LOWER(details) LIKE ? OR LOWER(labels) LIKE ?)`)
		args = append(args, term, term, term)
	}

	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}

	query += ` ORDER BY id DESC`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		respondServerError(w, err)
		return
	}
	defer rows.Close()

	var todos []todo
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			respondServerError(w, err)
			return
		}
		todos = append(todos, t)
	}

	respondJSON(w, http.StatusOK, todos)
}

func (s *Server) createTodo(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title   string   `json:"title"`
		Details string   `json:"details"`
		Labels  []string `json:"labels"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		respondError(w, http.StatusBadRequest, "title is required")
		return
	}

	labels := normalizeLabels(input.Labels)

	res, err := s.db.Exec(`INSERT INTO todos (title, details, completed, labels) VALUES (?, ?, 0, ?)`,
		input.Title,
		input.Details,
		serializeLabels(labels),
	)
	if err != nil {
		respondServerError(w, err)
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		respondServerError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, todo{
		ID:        int(id),
		Title:     input.Title,
		Details:   input.Details,
		Completed: false,
		Labels:    labels,
	})
}

func (s *Server) getTodo(w http.ResponseWriter, id int) {
	row := s.db.QueryRow(`SELECT id, title, details, completed, labels FROM todos WHERE id = ?`, id)
	t, err := scanTodo(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondError(w, http.StatusNotFound, "todo not found")
			return
		}
		respondServerError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, t)
}

func (s *Server) updateTodo(w http.ResponseWriter, r *http.Request, id int) {
	var input struct {
		Title     string   `json:"title"`
		Details   string   `json:"details"`
		Completed bool     `json:"completed"`
		Labels    []string `json:"labels"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		respondError(w, http.StatusBadRequest, "title is required")
		return
	}

	labels := normalizeLabels(input.Labels)

	res, err := s.db.Exec(
		`UPDATE todos SET title = ?, details = ?, completed = ?, labels = ? WHERE id = ?`,
		input.Title,
		input.Details,
		boolToInt(input.Completed),
		serializeLabels(labels),
		id,
	)
	if err != nil {
		respondServerError(w, err)
		return
	}

	if err := checkRowsAffected(w, res); err != nil {
		return
	}

	respondJSON(w, http.StatusOK, todo{
		ID:        id,
		Title:     input.Title,
		Details:   input.Details,
		Completed: input.Completed,
		Labels:    labels,
	})
}

func (s *Server) deleteTodo(w http.ResponseWriter, id int) {
	res, err := s.db.Exec(`DELETE FROM todos WHERE id = ?`, id)
	if err != nil {
		respondServerError(w, err)
		return
	}

	if err := checkRowsAffected(w, res); err != nil {
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func respondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}

func respondServerError(w http.ResponseWriter, err error) {
	log.Printf("server error: %v", err)
	respondError(w, http.StatusInternalServerError, "internal server error")
}

func methodNotAllowed(w http.ResponseWriter) {
	respondError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// scannable is an interface that represents either *sql.Row or *sql.Rows
type scannable interface {
	Scan(dest ...interface{}) error
}

// scanTodo scans a todo from a database row
func scanTodo(s scannable) (todo, error) {
	var t todo
	var completed int
	var labels string
	err := s.Scan(&t.ID, &t.Title, &t.Details, &completed, &labels)
	if err != nil {
		return todo{}, err
	}
	t.Completed = completed == 1
	t.Labels = parseLabels(labels)
	return t, nil
}

// checkRowsAffected checks if any rows were affected and responds with not found if none were
func checkRowsAffected(w http.ResponseWriter, res sql.Result) error {
	affected, err := res.RowsAffected()
	if err != nil {
		respondServerError(w, err)
		return err
	}

	if affected == 0 {
		respondError(w, http.StatusNotFound, "todo not found")
		return errors.New("no rows affected")
	}
	return nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func normalizeLabels(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	var normalized []string
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, trimmed)
	}
	return normalized
}

func serializeLabels(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return strings.Join(values, ",")
}

func parseLabels(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	var labels []string
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		labels = append(labels, trimmed)
	}
	return labels
}
