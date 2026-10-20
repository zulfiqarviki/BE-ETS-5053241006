package main

import (
	"net/http"
	"strings"
	"unicode/utf8"
)

const maxPanjangTeks = 50

// validasiTeks dipakai untuk nama sumber daya (dan nanti nama peminjam).
// Urutan: trim dulu, baru cek kosong dan panjang (dihitung per karakter/rune, bukan byte).
func validasiTeks(label string, v *string) (string, error) {
	if v == nil {
		return "", newError(http.StatusBadRequest, label+" wajib diisi")
	}
	s := strings.TrimSpace(*v)
	if s == "" {
		return "", newError(http.StatusBadRequest, label+" tidak boleh kosong")
	}
	if utf8.RuneCountInString(s) > maxPanjangTeks {
		return "", newError(http.StatusBadRequest, label+" maksimal 50 karakter")
	}
	return s, nil
}

func validasiSumberDaya(in sumberDayaInput) (SumberDaya, error) {
	nama, err := validasiTeks("nama", in.Nama)
	if err != nil {
		return SumberDaya{}, err
	}
	if in.Jenis == nil {
		return SumberDaya{}, newError(http.StatusBadRequest, "jenis wajib diisi")
	}
	jenis := strings.TrimSpace(*in.Jenis)
	if jenis != "ruang" && jenis != "alat" {
		return SumberDaya{}, newError(http.StatusBadRequest, `jenis harus "ruang" atau "alat"`)
	}
	if in.Stok == nil {
		return SumberDaya{}, newError(http.StatusBadRequest, "stok wajib diisi")
	}
	if *in.Stok < 1 {
		return SumberDaya{}, newError(http.StatusBadRequest, "stok minimal 1")
	}
	return SumberDaya{Nama: nama, Jenis: jenis, Stok: *in.Stok}, nil
}