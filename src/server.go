package main

import "net/http"

// App membungkus Store supaya handler memakai penyimpanan milik instance-nya
type App struct {
	store *Store
}

func NewHandler() http.Handler {
	app := &App{store: NewStore()}
	mux := http.NewServeMux()

	// Pola "METODE /path" dan {id} tersedia sejak Go 1.22.
	mux.HandleFunc("POST /sumber-daya", app.createSumberDaya)
	mux.HandleFunc("GET /sumber-daya", app.listSumberDaya)
	mux.HandleFunc("GET /sumber-daya/{id}", app.getSumberDaya)

	return mux
}