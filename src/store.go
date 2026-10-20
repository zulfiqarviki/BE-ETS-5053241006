package main

import (
	"net/http"
	"sort"
	"sync"
)

// Store menyimpan semua data di memori.
type Store struct {
	mu         sync.Mutex
	sumberDaya map[int]SumberDaya
	peminjaman map[int]Peminjaman
	nextSDID   int
	nextPMID   int
}

// NewStore: tiap pemanggilan menghasilkan store kosong baru
func NewStore() *Store {
	return &Store{
		sumberDaya: make(map[int]SumberDaya),
		peminjaman: make(map[int]Peminjaman),
		nextSDID:   1,
		nextPMID:   1,
	}
}

func sortedKeys[V any](m map[int]V) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

// ---- Sumber daya (B1) ----

func (s *Store) AddSumberDaya(sd SumberDaya) SumberDaya {
	s.mu.Lock()
	defer s.mu.Unlock()
	sd.ID = s.nextSDID
	s.nextSDID++
	s.sumberDaya[sd.ID] = sd
	return sd
}

func (s *Store) ListSumberDaya() []SumberDaya {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]SumberDaya, 0, len(s.sumberDaya)) // make, bukan nil -> JSON "[]"
	for _, id := range sortedKeys(s.sumberDaya) {
		out = append(out, s.sumberDaya[id])
	}
	return out
}

func (s *Store) GetSumberDaya(id int) (SumberDaya, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sd, ok := s.sumberDaya[id]
	return sd, ok
}

// ---- Peminjaman (B2) ----

func (s *Store) AddPeminjaman(p Peminjaman) (Peminjaman, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sd, ok := s.sumberDaya[p.SumberDayaID]
	if !ok {
		return Peminjaman{}, newError(http.StatusBadRequest, "sumber_daya_id tidak ditemukan")
	}
	if p.Jumlah > sd.Stok {
		return Peminjaman{}, newError(http.StatusBadRequest, "jumlah melebihi stok sumber daya")
	}


	p.ID = s.nextPMID
	s.nextPMID++
	s.peminjaman[p.ID] = p
	return p, nil
}

// ---- Peminjaman (B3) ----

func (s *Store) GetPeminjaman(id int) (Peminjaman, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.peminjaman[id]
	return p, ok // struct dikembalikan sebagai salinan, bukan pointer ke data di map
}

// ListPeminjaman: filter yang nil dilewati; filter yang diberikan digabung (AND).
func (s *Store) ListPeminjaman(f filterPeminjaman) []Peminjaman {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Peminjaman, 0) // make, bukan nil -> JSON "[]" saat tidak ada hasil
	for _, id := range sortedKeys(s.peminjaman) {
		p := s.peminjaman[id]
		if f.SumberDayaID != nil && p.SumberDayaID != *f.SumberDayaID {
			continue
		}
		if f.Tanggal != nil && p.Tanggal != *f.Tanggal {
			continue
		}
		if f.Status != nil && p.Status != *f.Status {
			continue
		}
		out = append(out, p)
	}
	return out
}