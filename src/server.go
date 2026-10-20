package main

import "net/http"


type App struct {
	store *Store
}

func NewHandler() http.Handler {
	app := &App{store: NewStore()}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /sumber-daya", app.createSumberDaya)
	mux.HandleFunc("GET /sumber-daya", app.listSumberDaya)
	mux.HandleFunc("GET /sumber-daya/{id}", app.getSumberDaya)

	mux.HandleFunc("POST /peminjaman", app.createPeminjaman)
	mux.HandleFunc("GET /peminjaman", app.listPeminjaman)
	mux.HandleFunc("GET /peminjaman/{id}", app.getPeminjaman)

	return mux
}