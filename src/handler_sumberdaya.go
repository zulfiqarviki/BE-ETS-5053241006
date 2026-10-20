package main

import (
	"net/http"
	"strconv"
)

func parseID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return 0, newError(http.StatusBadRequest, "id harus berupa angka")
	}
	return id, nil
}

func (a *App) createSumberDaya(w http.ResponseWriter, r *http.Request) {
	var in sumberDayaInput
	if err := decodeBody(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	sd, err := validasiSumberDaya(in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a.store.AddSumberDaya(sd))
}

func (a *App) listSumberDaya(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.store.ListSumberDaya())
}

func (a *App) getSumberDaya(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	sd, ok := a.store.GetSumberDaya(id)
	if !ok {
		writeError(w, http.StatusNotFound, "sumber daya tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, sd)
}