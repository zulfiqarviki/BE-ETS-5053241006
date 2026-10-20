package main

import (
	"net/http"
	"strings"
	"time"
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

func validasiPeminjaman(in peminjamanInput) (Peminjaman, error) {
	if in.SumberDayaID == nil {
		return Peminjaman{}, newError(http.StatusBadRequest, "sumber_daya_id wajib diisi")
	}
	peminjam, err := validasiTeks("peminjam", in.Peminjam)
	if err != nil {
		return Peminjaman{}, err
	}
	if in.Tanggal == nil {
		return Peminjaman{}, newError(http.StatusBadRequest, "tanggal wajib diisi")
	}
	tanggal := strings.TrimSpace(*in.Tanggal)
	// time.Parse menolak tanggal yang tidak ada (30 Februari) dan menerima 29 Feb 2028.
	if _, err := time.Parse("2006-01-02", tanggal); err != nil {
		return Peminjaman{}, newError(http.StatusBadRequest, "tanggal harus berformat YYYY-MM-DD dan merupakan tanggal yang valid")
	}
	if in.SlotMulai == nil || in.SlotSelesai == nil {
		return Peminjaman{}, newError(http.StatusBadRequest, "slot_mulai dan slot_selesai wajib diisi")
	}
	if *in.SlotMulai < 1 || *in.SlotMulai > 8 || *in.SlotSelesai < 1 || *in.SlotSelesai > 8 {
		return Peminjaman{}, newError(http.StatusBadRequest, "slot harus antara 1 sampai 8")
	}
	if *in.SlotMulai > *in.SlotSelesai {
		return Peminjaman{}, newError(http.StatusBadRequest, "slot_mulai tidak boleh lebih besar dari slot_selesai")
	}
	if in.Jumlah == nil {
		return Peminjaman{}, newError(http.StatusBadRequest, "jumlah wajib diisi")
	}
	if *in.Jumlah < 1 {
		return Peminjaman{}, newError(http.StatusBadRequest, "jumlah minimal 1")
	}
	return Peminjaman{
		SumberDayaID: *in.SumberDayaID,
		Peminjam:     peminjam,
		Tanggal:      tanggal,
		SlotMulai:    *in.SlotMulai,
		SlotSelesai:  *in.SlotSelesai,
		Jumlah:       *in.Jumlah,
		Status:       "aktif",
	}, nil
}