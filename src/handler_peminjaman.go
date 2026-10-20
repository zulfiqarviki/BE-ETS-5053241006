package main

import "net/http"


func (a *App) createPeminjaman(w http.ResponseWriter, r *http.Request) {
	var in peminjamanInput
	if err := decodeBody(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	p, err := validasiPeminjaman(in)
	if err != nil {
		writeErr(w, err)
		return
	}
	created, err := a.store.AddPeminjaman(p)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}