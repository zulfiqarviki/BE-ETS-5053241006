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

// Peminjaman = satu sumber daya, satu tanggal, rentang slot, dan jumlah unit.
type Peminjaman struct {
	ID           int    `json:"id"`
	SumberDayaID int    `json:"sumber_daya_id"`
	Peminjam     string `json:"peminjam"`
	Tanggal      string `json:"tanggal"` // format YYYY-MM-DD
	SlotMulai    int    `json:"slot_mulai"`
	SlotSelesai  int    `json:"slot_selesai"`
	Jumlah       int    `json:"jumlah"`
	Status       string `json:"status"` // persona B: selalu "aktif"
}

// Pointer lagi: semua enam field wajib ada, jadi "hilang" harus bisa dideteksi.
type peminjamanInput struct {
	SumberDayaID *int    `json:"sumber_daya_id"`
	Peminjam     *string `json:"peminjam"`
	Tanggal      *string `json:"tanggal"`
	SlotMulai    *int    `json:"slot_mulai"`
	SlotSelesai  *int    `json:"slot_selesai"`
	Jumlah       *int    `json:"jumlah"`
}

type filterPeminjaman struct {
	SumberDayaID *int
	Tanggal      *string
	Status       *string
}