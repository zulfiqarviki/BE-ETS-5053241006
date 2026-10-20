package main

// SumberDaya = ruang atau alat yang bisa dipinjam.
type SumberDaya struct {
	ID    int    `json:"id"`
	Nama  string `json:"nama"`
	Jenis string `json:"jenis"` // "ruang" atau "alat"
	Stok  int    `json:"stok"`
}

// Struct input memakai POINTER supaya bisa membedakan
// "field tidak dikirim" (nil) dari "dikirim nol/kosong" (0 atau "").
type sumberDayaInput struct {
	Nama  *string `json:"nama"`
	Jenis *string `json:"jenis"`
	Stok  *int    `json:"stok"`
}