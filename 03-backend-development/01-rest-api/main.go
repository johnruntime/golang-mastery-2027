package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
)

type Book struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

func routes() http.Handler {
	books := []Book{{1, "Go"}, {2, "SQL"}} // read-only, so no lock is needed
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/books", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, books)
	})
	mux.HandleFunc("GET /v1/books/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 || id > len(books) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "book not found"})
			return
		}
		writeJSON(w, http.StatusOK, books[id-1])
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // the client may be gone; nothing left to send
}

func main() {
	h := routes()
	for _, req := range []string{"GET /v1/books", "GET /v1/books/2", "GET /v1/books/9", "DELETE /v1/books"} {
		method, path, _ := strings.Cut(req, " ")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		fmt.Println(req, "->", rec.Code, strings.TrimSpace(rec.Body.String()))
	}
}
