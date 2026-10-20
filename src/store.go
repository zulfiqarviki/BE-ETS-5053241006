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