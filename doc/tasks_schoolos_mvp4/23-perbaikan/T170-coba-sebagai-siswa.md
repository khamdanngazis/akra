# T170 — Coba sebagai siswa

**Fase:** 23 Perbaikan
**Prioritas:** P2
**Dependensi:** T133 (wizard ujian), T138 (halaman mengerjakan ujian)
**Estimasi:** 1 hari

## Latar belakang
**Sumber:** pemilik produk saat mencoba sekolah demo staging (2026-11-29).

Pratinjau yang sudah ada:
- per soal ("Pratinjau sebagai peserta" di form soal dan halaman soal);
- per ujian berupa daftar cuplikan soal (tab Soal) dan naskah cetak.

Belum ada cara mengerjakan ujian sendiri dari awal sampai akhir seperti siswa, termasuk timer, grid nomor, ragu-ragu, kumpul, dan nilai otomatis. Satu-satunya cara adalah menjadwalkan sesi, mencetak kartu, lalu login sebagai siswa. Akibatnya attempt tercatat sungguhan di hasil dan analisis.

## Keputusan
1. **Tombol "Coba sebagai siswa"** untuk pengelola ujian (yang boleh membuka naskah dan kunci), bisa dipakai sejak ujian masih draf asal sudah berisi soal:
   - di menu "Lainnya" halaman ujian;
   - di tab Soal;
   - di langkah "Cek & jadwalkan".
2. **Halaman yang dibuka adalah halaman mengerjakan ujian yang sama** dengan siswa (paket pilihan, bawaan paket A), dalam **mode coba**:
   - jawaban hanya di memori browser; tidak ada simpan ke server, antrean IndexedDB, atau service worker;
   - timer memakai durasi ujian;
   - pita "Mode coba" dengan tautan kembali ke ujian.
3. **"Kumpulkan"** mengirim jawaban ke server **hanya untuk dinilai**. Hasilnya tampil langsung (nilai, poin per soal, kunci) dan **tidak disimpan**: tidak ada attempt, nilai, maupun kejadian.

## Langkah
1. `GET /ujian/paket/{id}/coba[?paket=A]`: muat paket, susun `Delivery` dengan URL gambar staf, render template `exam/take` dengan `Trial`.
2. `POST /ujian/paket/{id}/coba`: baca jawaban (JSON), nilai dengan `LoadGradeItems` + `GradeAnswers`, render `exam/trial_result`.
3. `take.html` dan `exam-take.js`: penanda `data-trial` mematikan simpan ke server, IndexedDB, dan service worker; form kumpul mengirim jawaban.
4. Tombol di menu Lainnya, tab Soal, dan langkah Cek; registry route; uji.

## Catatan implementasi
- **Route:** `GET/POST /ujian/paket/{id}/coba`, untuk pengelola ujian (hak `Write`, sama dengan naskah dan kunci). Halaman memakai template `exam/take` yang sama dengan siswa, dengan `Trial` di view.
- **Isi halaman mode coba:**
  - soal sesuai urutan paket, tanpa pengacakan per peserta;
  - gambar lewat URL staf;
  - timer sesuai durasi ujian;
  - pita "Mode coba sebagai siswa" dengan tautan kembali ke ujian.
- **`exam-take.js` dengan `data-trial`:**
  - IndexedDB tidak dibuka;
  - simpan otomatis langsung dianggap berhasil (status "Mode coba");
  - service worker tidak didaftarkan;
  - kumpul mengirim `jawaban` (JSON) ke `POST /coba`.
- **Halaman hasil** menampilkan nilai (sementara bila ada esai), soal dijawab, poin per soal, dan kunci, dinilai dengan `LoadGradeItems` + `GradeAnswers` yang sama dengan penilaian sungguhan (termasuk kunci yang dibetulkan dan soal yang dibatalkan). Tidak ada yang ditulis ke database, termasuk audit.
- **Tombol "Coba sebagai siswa"** (tab baru): menu "Lainnya", tab Soal (paket yang sedang dilihat), dan langkah "Cek & jadwalkan".
- **Perbaikan ikutan:** bilah bawah halaman ujian (Sebelumnya, Ragu-ragu, Berikutnya) melebar 7 px di HP 360 px. Masalah ini juga berlaku untuk siswa sungguhan; kini tombolnya boleh menyusut.
- **Uji `TestTrialAsStudent`:** halaman mode coba, nilai satu pilihan ganda benar, jumlah baris attempt/jawaban/kejadian/audit tidak berubah, kepala sekolah dan guru lain ditolak, dan ujian tanpa soal menampilkan pesan "Belum ada soal" (200, bukan 404: ujiannya ada). Halaman masuk harness visual (`ujian-coba`).
- **Belum diuji otomatis:** klik "Kumpulkan" sampai halaman hasil di browser sungguhan; dicek manual di staging.

## Kriteria selesai
- [x] Pengelola ujian bisa mengerjakan ujian draf maupun terjadwal sebagai siswa dan melihat nilainya
- [x] Tidak ada baris baru di attempt, jawaban, kejadian, atau nilai setelah mencoba (diuji)
- [x] Pengguna tanpa hak naskah (mis. kepala sekolah, guru lain) ditolak
- [x] Ujian tanpa soal menampilkan pesan, bukan error
