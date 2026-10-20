# AI-LOG

Catat setiap penggunaan AI yang menghasilkan kode. Jika tidak memakai AI sama sekali, tulis satu baris: **tidak memakai AI**.

Log yang jujur tidak mengurangi nilai, sebanyak apa pun AI dipakai. Yang mengurangi nilai adalah log yang tidak sesuai dengan kode, atau isi log yang tidak bisa dijelaskan.

## (menjawab PROSES.md)
- Prompt: jawab dulu pertanyaan nomor 2 dan 3 pada file PROSES.md.
- Dipakai: rangkuman dari jawaban AI
- Diubah: tidak ada perbaikan atau perubahan, saya langsung mengambil potongan jawaban (dirangkum)

## (kelola sumber daya, B1)
- Prompt: bantu saya menyelesaikan mulai dari checkpoint 1 terlebih dahulu tetapi mulai dari B1 terlebih dahulu
- Dipakai: hasil commit "B1 completed" (models.go, response.go, validation.go, dsb.) beserta curl untuk test API
- Diubah: -

## (mengatasi error test curl)
- Prompt: saya tidak bisa menggunakan comman curl ini "(syntax curl)" di zsh
- Dipakai: saran menghapus char "~" di akhir syntax
- Diubah: -

## (buat peminjaman, B2)
- Prompt: B1 sudah selesai dan sukses ditest API nya, sekarang mari lanjut ke B2
- Dipakai: hasil commit "B2 completed" (file baru: handler_peminjaman.go, serta penambahan line di file yang sudah ada sebelumnya) beserta curl test untuk endpoint B2
- Diubah: -

## (lihat peminjaman, B3)
- Prompt: mari lanjut ke B3
- Dipakai: hasil commit "B3 completed" (penambahan line di file yang sudah ada sebelumnya) beserta curl test untuk endpoint B3
- Diubah: -
