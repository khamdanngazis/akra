# T171 — Tata letak layar pengawas dan pusat kendali

**Fase:** 23 Perbaikan
**Prioritas:** P1
**Dependensi:** T143 (layar pengawas), T144 (pusat kendali)
**Estimasi:** 2 hari

## Latar belakang
**Sumber:** pemilik produk saat mencoba sekolah demo staging sebagai pengawas dan admin ujian (2026-11-29).

1. **Membingungkan bagi pengawas dan admin ujian.** Layar pengawas (`/ujian/sesi/{sid}/awasi`) berisi semuanya dalam satu kolom panjang dengan urutan:
   1. header dan token;
   2. status sesi dan 6 kotak jumlah;
   3. daftar peserta;
   4. **Aksi sesi** (jeda, tambah waktu, token, tutup sesi, catatan) di bawah daftar.

   Pengawas tidak langsung tahu apa yang perlu dilakukan dan di mana tombolnya.
2. **Daftar panjang menyembunyikan aksi.** Satu ruang bisa berisi 50 siswa. Setiap baris tingginya ±3,5rem, jadi daftar ±50 layar HP, dan Aksi sesi baru terlihat setelah menggulir ke bawah daftar.

## Keputusan
1. **Urutan baru, dari yang paling sering dipakai:**
   1. **Bilah atas tetap** (sticky): nama ruang, sisa waktu, status sesi, dan tombol **Aksi sesi** (menu: jeda/lanjut, tambah waktu semua, wajibkan/lepas token, tutup sesi, catat kejadian);
   2. **Perlu perhatian** di paling atas daftar: peserta keluar halaman, terkunci, minta pindah perangkat, atau offline, dengan aksi cepat langsung di barisnya;
   3. **Kotak jumlah** sebagai saringan (sudah ada), ikut tetap di bawah bilah atas;
   4. **Daftar peserta ringkas:** satu baris per siswa (nomor/kursi, nama, titik status, waktu terakhir). Detail dan aksi tetap di lembar per siswa.
2. **Daftar 50 siswa:**
   - urut **perlu perhatian → offline → mengerjakan → belum mulai → selesai**;
   - kelompok "Selesai" dilipat bawaan (bisa dibuka);
   - baris ringkas 2,75rem di HP;
   - tidak ada lagi aksi di bawah daftar.
3. **Layar lebar** (tablet/laptop lab): dua kolom; daftar di kiri, panel kanan berisi Perlu perhatian dan Aksi sesi.
4. **Pusat kendali (admin/koordinator):** pola sama per ruang. Kartu ruang menonjolkan jumlah "perlu perhatian", dan aksi massal ada di bilah atas, tidak di bawah grid ruang.
5. **Uji keterbacaan singkat:** 2 pengawas mencoba skenario "siswa keluar halaman", "kartu hilang", dan "tambah waktu" tanpa penjelasan. Catat waktu sampai aksi yang benar ditemukan (target ≤ 15 detik).

## Langkah
1. `proctor.html`: bilah atas sticky dengan menu Aksi sesi (partial `action_menu`, T162), bagian Perlu perhatian, dan daftar ringkas berkelompok.
2. `exam-proctor.js`: urutan dan lipatan kelompok tetap saat pembaruan 10 detik; saringan status tetap.
3. CSS: baris ringkas, sticky, dua kolom di layar ≥ 1024px.
4. `control.html` (pusat kendali): bilah atas dan penanda perlu perhatian per ruang.
5. Uji tampilan 50 peserta di harness visual (desktop dan HP 360 px) dan uji template (Aksi sesi ada di bilah atas, bukan di bawah daftar).

## Kriteria selesai
- [ ] Aksi sesi bisa dibuka tanpa menggulir, dengan 50 peserta, di HP 360 px dan laptop
- [ ] Peserta yang perlu perhatian selalu di atas daftar
- [ ] Uji keterbacaan: 3 skenario ditemukan ≤ 15 detik oleh 2 pengawas
- [ ] Pusat kendali memakai pola yang sama
