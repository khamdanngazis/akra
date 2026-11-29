# T172 — Cari peserta di layar pengawas dan pusat kendali

**Fase:** 23 Perbaikan
**Prioritas:** P1
**Dependensi:** T171
**Estimasi:** 0,5 hari

## Latar belakang
**Sumber:** pemilik produk saat mencoba sekolah demo staging (2026-11-29).

Layar pengawas hanya punya saringan per status. Untuk menemukan satu siswa, misalnya yang kartunya hilang atau yang melapor tidak bisa masuk, pengawas harus menggulir daftar sampai 50 nama.

## Keputusan
1. **Kotak cari** di bilah atas layar pengawas: nama, NIS/nomor pendaftaran, atau nomor peserta/kursi.
   - Hasil tersaring saat mengetik, di browser (data sudah ada di halaman), tanpa memedulikan huruf besar/kecil dan tanda baca.
   - Bisa digabung dengan saringan status.
2. **Bila tepat satu siswa cocok,** Enter membuka lembar aksi siswa itu (reset login, tambah waktu, dan seterusnya).
3. **Pencarian tetap** saat daftar diperbarui tiap 10 detik.
4. **Pusat kendali:** kotak cari yang sama untuk mencari siswa di semua ruang hari itu, dengan hasil "Nama · ruang · status" dan tautan ke layar pengawas ruangnya.

## Langkah
1. `proctor.html`: input cari (`type="search"`, label tersembunyi) di bilah atas.
2. `exam-proctor.js`: saring baris berdasarkan `data-search` (nama + NIS + nomor, dinormalisasi); gabung dengan saringan status; Enter membuka lembar aksi.
3. Pusat kendali: endpoint ringan `GET /ujian/agenda/{id}/kendali/cari?q=` (maks. 20 hasil, sekolah sendiri), atau saringan di halaman bila datanya sudah ada.
4. Uji: pencarian nama sebagian dan NIS, dan pencarian bertahan setelah pembaruan.

## Catatan implementasi
- **Layar pengawas:**
  - kotak **Cari peserta** tepat di bawah bilah atas, di luar bagian yang diperbarui, jadi isinya tidak hilang saat data diperbarui (bilah atas di HP sudah penuh oleh judul dan dua menu);
  - setiap baris membawa `data-search` (nama, nomor peserta/NIS, "kursi N");
  - saringan di browser: huruf kecil, tanda baca jadi spasi, setiap kata yang diketik harus ada; digabung dengan saringan status;
  - kelompok kosong disembunyikan dan kelompok Selesai yang dilipat terbuka bila berisi hasil;
  - Enter dengan tepat satu hasil membuka lembar aksinya (petunjuk muncul di bawah kotak); Esc mengosongkan;
  - `?cari=` di alamat mengisi kotak cari (dipakai tautan dari pusat kendali).
- **Pusat kendali:**
  - tidak perlu endpoint baru: daftar peserta sesi yang belum selesai hari ini sudah dimuat untuk form pindah (`LoadMoveOptions`), kini dimuat juga untuk yang hanya melihat;
  - hasil "Nama · nomor · ruang" (paling banyak 8, dengan jumlah yang cocok) menaut ke layar pengawas ruangnya dengan `?cari=nomor`;
  - status peserta tidak ditampilkan di hasil; terlihat setelah layar pengawas terbuka.
- **Uji:** `TestParticipantSearch` (kotak cari di luar bagian yang diperbarui, `data-search` di halaman dan data pembaruan) dan `TestControlSearch` (admin dan kepala sekolah melihat daftar dan tautannya).
- **Belum dilakukan:** uji perilaku saringan di browser sungguhan selain pemeriksaan di harness visual.

## Kriteria selesai
- [x] Siswa di ruang 50 peserta ditemukan dengan mengetik 3 huruf nama atau 4 digit NIS
- [x] Enter pada hasil tunggal membuka lembar aksi
- [x] Pencarian tidak hilang saat data diperbarui
