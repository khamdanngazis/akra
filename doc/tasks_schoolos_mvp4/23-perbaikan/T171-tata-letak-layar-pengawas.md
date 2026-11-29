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

## Catatan implementasi
- **Layar pengawas:**
  - **bilah atas tetap** (sticky di bawah header aplikasi) berisi nama ruang, ujian dan waktu, status ringkas ("Berlangsung · sisa 72:00:00", disalin dari data yang diperbarui tiap 5 detik), menu **Aksi sesi**, dan menu **Bantuan** (Butuh bantuan?, panduan PDF, tur);
  - menu Aksi sesi berisi form yang sama dengan bagian lama di bawah daftar (jeda/lanjut, tambah waktu semua, token, tutup sesi, catat kejadian); bagian lama dihapus;
  - token (bila wajib) tetap kartu tersendiri di bawah bilah.
- **Daftar dikelompokkan** di server (`groupProctorRows`):
  - urutannya Perlu perhatian, Mengerjakan, Belum mulai, Selesai (dilipat);
  - saringan status tetap jalan, dan kelompok yang kosong setelah disaring disembunyikan;
  - "Selesai" terbuka otomatis saat saringan Selesai dipilih, dan lipatan yang dibuka pengawas bertahan saat data diperbarui.
- **Baris ringkas:** tinggi minimal 2,75rem dan meta satu baris (terpotong bila panjang).
- **Pusat kendali:**
  - bilah atas tetap berisi menu **Aksi untuk ruang** (form aksi massal yang sama, dengan jumlah ruang dicentang di tombolnya) dan **Lainnya** (Pindahkan peserta, Ganti pengawas, Rekap hari ini);
  - kartu ruang menampilkan lencana merah "N perlu perhatian · N keluar halaman".
- **Tidak dikerjakan:** dua kolom di layar lebar. Daftar berkelompok dengan bilah atas tetap sudah membuat Aksi sesi dan Perlu perhatian terlihat tanpa menggulir, dan dua kolom akan menggandakan baris peserta.
- **Panduan** pengawas dan koordinator diperbarui (letak Aksi sesi, Bantuan, kelompok, Aksi untuk ruang).
- **Uji tata letak (T162)** kini menghitung tombol utama yang terlihat: isi panel menu tidak dihitung, tombol pembuka menunya dihitung.
- **Harness visual:** halaman `ujian-pengawas-50` (50 peserta: 1 sedang keluar halaman, 2 mengerjakan, 47 belum mulai) dicek di desktop dan HP 360 px tanpa gulir horizontal.
- **Belum dilakukan:** uji keterbacaan dengan 2 pengawas (kriteria 3) perlu orang sungguhan; dilakukan saat pilot atau di demo staging.

## Kriteria selesai
- [x] Aksi sesi bisa dibuka tanpa menggulir, dengan 50 peserta, di HP 360 px dan laptop
- [x] Peserta yang perlu perhatian selalu di atas daftar
- [ ] Uji keterbacaan: 3 skenario ditemukan ≤ 15 detik oleh 2 pengawas (perlu orang sungguhan)
- [x] Pusat kendali memakai pola yang sama
