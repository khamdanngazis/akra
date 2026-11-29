# T173 — Kartu hilang atau tertinggal: mudah ditemukan dan bisa dicetak satu siswa

**Fase:** 23 Perbaikan
**Prioritas:** P1
**Dependensi:** T171, T172
**Estimasi:** 1 hari

## Latar belakang
**Sumber:** pemilik produk saat mencoba sekolah demo staging (2026-11-29).

Kartu hilang atau tertinggal akan sering terjadi. Saat ini:
- **Caranya tersembunyi.** Satu-satunya cara aman adalah layar pengawas → klik nama siswa → **Reset login (kode baru)**. Pengawas yang baru pertama kali tidak tahu jalan ini.
- **Tombol yang mudah ditemukan justru berbahaya.** Tab **Dokumen → Cetak ulang kartu** mengganti kode **semua** peserta sesi dan membatalkan kartu yang sudah dibagikan.
- **Kode baru harus didiktekan.** Tidak ada cara mencetak kartu satu siswa (dengan kode baru dan QR), dan kodenya hanya tampil sekali di layar.

Kode memang tidak bisa dicetak ulang dengan nilai yang sama, karena disimpan sebagai hash. Jadi solusinya adalah alur kode baru per siswa yang mudah ditemukan, bukan menyimpan kode lama.

## Keputusan
1. **Tombol "Kartu hilang / ketinggalan"** di bilah atas layar pengawas (T171), di samping kotak cari:
   1. pilih siswa (memakai pencarian T172);
   2. konfirmasi singkat ("Kode lama siswa ini tidak berlaku lagi. Siswa lain tidak terpengaruh.");
   3. tampil kode baru besar beserta pilihan **Cetak kartu siswa ini** (PDF satu kartu A6/A4 dengan kode, QR, dan petunjuk masuk) atau **Salin kode**.
2. **Lembar aksi per siswa:** "Reset login" diganti nama menjadi **"Kartu hilang / kode baru"**, dengan tombol cetak kartu yang sama.
3. **Tab Dokumen:**
   - setiap sesi punya **daftar peserta dengan tombol "Kode baru + cetak" per siswa**;
   - "Cetak ulang semua kartu" dipisah dan diberi peringatan jelas ("Semua kartu yang sudah dibagikan tidak berlaku lagi. Untuk satu siswa, pakai Kode baru per siswa.");
   - di tab ini aksi per siswa bisa dipakai sebelum jendela pengawas (sejak H-3), bukan hanya 30 menit sebelum sesi.
4. **Kartu satu siswa** memakai format dan nomor yang sama dengan kartu biasa, dengan tanda kecil "Kartu pengganti · {waktu}".
5. **Audit** tetap `exam.participant_reset_login`, ditambah `exam.card_reprint_single` saat PDF satu kartu dicetak.
6. **Bantuan** (`/ujian/bantuan`) dan panduan pengawas: langkah "kartu hilang" ditulis paling atas.

## Langkah
1. `ResetLogin` dipakai juga dari tab Dokumen (hak pengelola ujian) dengan aturan waktu H-3 seperti cetak kartu.
2. Endpoint `POST /ujian/sesi/{sid}/awasi/peserta/{pid}/kartu` → PDF satu kartu (memakai penulis PDF kartu yang ada), kode dari reset login di request yang sama.
3. Layar pengawas: tombol "Kartu hilang / ketinggalan" (dialog pilih siswa → konfirmasi → kode dan cetak).
4. Tab Dokumen: daftar peserta per sesi dengan aksi per siswa; peringatan cetak ulang semua.
5. Panduan pengawas, halaman Bantuan, dan `doc/panduan-ujian/pengawas.md`.
6. Uji:
   - kode siswa lain tidak berubah;
   - kartu lama siswa itu ditolak dan kartu baru diterima;
   - PDF satu kartu berisi kode yang valid;
   - hak akses dan audit.

## Catatan implementasi
- **`ReplaceCard`** (`replace_card.go`): kode baru untuk satu siswa, untuk **semua sesinya yang belum berakhir** dalam cakupan kartunya (agenda bila sesinya bagian agenda, selain itu ujiannya). Alasannya, kartu agenda berlaku untuk semua mapel, jadi kartu pengganti juga harus begitu, dan kartu yang hilang tidak boleh tetap berlaku untuk mapel berikutnya.
  - aturan H-3 dihitung dari sesi pertama yang belum berakhir;
  - audit `exam.participant_reset_login` (dengan `card: true`) dan `exam.card_reprint_single`;
  - `CardScope.Owner` menyaring `loadCardOwners` ke satu siswa/pendaftar.
- **Kartu PDF** memakai penulis kartu yang sama (satu kartu di A4 dengan garis potong); judulnya "KARTU PENGGANTI · tgl jam · nama ujian".
- **Kode hanya dibuat saat mencetak.** Kode tersimpan sebagai hash, jadi kode yang sudah didiktekan tidak bisa dicetak belakangan. Dua pilihan dipisah: **Cetak kartu pengganti** (PDF, semua sesi tersisa) dan **Kode baru saja (diktekan)** (aksi reset lama, hanya sesi ini).
- **Layar pengawas:**
  - tombol **Kartu hilang?** di samping kotak cari (T172) membuka form: pilih siswa, lalu Cetak kartu pengganti atau Kode baru saja, dengan konfirmasi "Kode lama siswa ini tidak berlaku lagi. Siswa lain tidak terpengaruh.";
  - route baru `POST /ujian/sesi/{sid}/awasi/kartu` (peserta dari form), memakai handler aksi peserta yang sama;
  - lembar aksi per siswa: "Reset login (kode baru)" diganti **Kartu hilang: cetak kartu pengganti** dan **Kode baru saja (diktekan)**; catatan berita acara memakai label "Kode baru" / "Kartu pengganti";
  - langkah tur ke-6 menunjuk tombol Kartu hilang.
- **Tab Dokumen ujian:** per sesi (setelah kartu dicetak, sesi belum berakhir) ada **Kartu pengganti satu siswa** (pilih siswa → Kode baru + cetak). "Cetak ulang semua kartu" dipindah ke menu tersendiri dengan peringatan dan konfirmasi; centang "Cetak ulang" lama diganti menu itu.
- **Tab Dokumen agenda:** form **Kartu pengganti satu siswa** dengan NIS/nomor pendaftaran/nomor peserta (`FindEventParticipant`), karena daftar siswa satu agenda bisa ratusan.
- **Hak:** layar pengawas memakai jendela pengawas (30 menit sebelum sesi); tab Dokumen memakai hak pengelola ujian/admin dengan aturan H-3 seperti cetak kartu.
- **Bantuan** `/ujian/bantuan`: bagian "Kartu peserta hilang atau tertinggal" paling atas. Panduan pengawas (md dan PDF) dan uji keterbacaan diperbarui.
- **Uji:** `TestReplaceCard` (kartu lama siswa ditolak, kartu baru diterima, kartu siswa lain tetap, 2 baris audit, sesi lain 404), `TestReplaceCardHandlers` (bilah, lembar aksi, kode diktekan, kepala sekolah 403, peserta asing, tab Dokumen), dan `TestReplaceCardEvent`. Registry route ditambah 3 route.
- **Harness visual:** halaman `ujian-dokumen` ditambahkan; layar pengawas 50 peserta dicek di HP 360 px.

## Kriteria selesai
- [x] Dari layar pengawas, kartu pengganti satu siswa bisa dicetak dalam ≤ 3 klik setelah siswa ditemukan (Kartu hilang? → pilih siswa → Cetak kartu pengganti → konfirmasi)
- [x] Siswa lain tidak terpengaruh (diuji)
- [x] "Cetak ulang semua" tidak lagi menjadi tombol pertama yang ditemukan untuk kasus satu siswa
- [x] Bantuan dan panduan pengawas memuat langkah kartu hilang
