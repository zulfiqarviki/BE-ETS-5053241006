package main

import (
	"net/http"
	"strconv"
)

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

// Semua filter opsional dan bisa digabung. Parameter yang tidak dikirim = tidak difilter.
// Hanya sumber_daya_id yang divalidasi (harus angka); tanggal dan status
// dicocokkan apa adanya, jadi nilai yang tidak cocok cukup menghasilkan [].
func (a *App) listPeminjaman(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var f filterPeminjaman
	if q.Has("sumber_daya_id") {
		id, err := strconv.Atoi(q.Get("sumber_daya_id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "sumber_daya_id harus berupa angka")
			return
		}
		f.SumberDayaID = &id
	}
	if q.Has("tanggal") {
		t := q.Get("tanggal")
		f.Tanggal = &t
	}
	if q.Has("status") {
		st := q.Get("status")
		f.Status = &st
	}
	writeJSON(w, http.StatusOK, a.store.ListPeminjaman(f))
}

// Urutan pemeriksaan sesuai kontrak: id bukan angka (400) -> tidak ditemukan (404).
func (a *App) getPeminjaman(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	p, ok := a.store.GetPeminjaman(id)
	if !ok {
		writeError(w, http.StatusNotFound, "peminjaman tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, p)
}