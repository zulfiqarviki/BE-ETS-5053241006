# PROSES

## 1. Persona dan masalahnya
Mahasiswa yang meminjam alat kampus. Persona akan membatasi jumlah atau kuota serta watu peminjaman alat dari kampus oleh mahasiswa serta melihat sisa kuota tiap setelah terjadi peminjaman.

## 2. Rancangan struktur data
Semua data disimpan di satu struct `Store` yang dibuat baru tiap kali `NewHandler()` dipanggil.

## 3. Satu keputusan desain
Saya memakai satu `sync.Mutex` untuk seluruh `Store`, bukan satu mutex per sumber daya.

Alasan memilih satu mutex:
1. Kuota persona B dihitung per orang per hari, lintas sumber daya. Orang yang sama bisa meminjam proyektor lalu kabel HDMI. Mutex per sumber daya tidak melindungi pemeriksaan kuota ini, sehingga dua request bersamaan dari orang yang sama bisa lolos dan melewati kuota 2.
2. Kontrak mewajibkan pemeriksaan (bentrok/kuota) dan penyimpanan terjadi dalam satu kunci. Satu mutex membuat aturan itu paling sederhana dan paling sulit salah.
3. Skala datanya kecil dan semuanya di memori, jadi kehilangan paralelisme tidak terasa. `RWMutex` saya anggap belum perlu karena menambah kerumitan tanpa manfaat nyata di skala ini.

## 4. Bug atau kendala (minimal dua)
### Bug 1
- Gejala:
- Cara menemukan:
- Penyebab dan solusi:

### Bug 2
- Gejala:
- Cara menemukan:
- Penyebab dan solusi:

## 5. Change request
(Apa yang diminta, bagian kode mana yang kamu ubah, dan satu keputusan desain yang kamu ambil.)
