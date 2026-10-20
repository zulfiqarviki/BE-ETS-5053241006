# PROSES

## 1. Persona dan masalahnya
Mahasiswa yang meminjam alat kampus. Persona akan membatasi jumlah atau kuota serta watu peminjaman alat dari kampus oleh mahasiswa serta melihat sisa kuota tiap setelah terjadi peminjaman.

## 2. Rancangan struktur data
Semua data disimpan di satu struct `Store` yang dibuat baru tiap kali `NewHandler()` dipanggil.

## 3. Satu keputusan desain
Saya memakai satu `sync.Mutex` untuk seluruh `Store`, bukan satu mutex per sumber daya.

Alasan memilih satu mutex:
1. Kuota persona B dihitung per orang per hari, lintas sumber daya. Orang yang sama bisa meminjam proyektor lalu kabel HDMI. Mutex per sumber daya tidak melindungi pemeriksaan kuota ini, sehingga dua request bersamaan dari orang yang sama bisa lolos dan melewati kuota 2.
2. Kontrak mewajibkan pemeriksaan (bentrok/kuota) dan penyimpanan terjsadi dalam satu kunci. Satu mutex membuat aturan itu paling sederhana dan paling sulit salah.

## 4. Bug atau kendala (minimal dua)
### Bug 1
- Gejala: syntax curl tidak bisa dijalankan
- Cara menemukan: bertanya kepada AI
- Penyebab dan solusi: ada char "~" di akhir syntax karena paste sehingga tidak bisa dijalankan, solusinya dihapus

### Bug 2
- Gejala: output `curl -i localhost:8080/peminjaman` tidak sesuai 
- Cara menemukan: saat testing API
- Penyebab dan solusi: masih ada server yang berjalan di background dan saya kill

## 5. Change request
merubah maksud dari endpoint `DELETE /peminjaman/{id}`
