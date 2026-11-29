# T175 — Layar pengawas dua kolom dan tombol Cetak kartu per baris

**Fase:** 23 Perbaikan
**Prioritas:** P1
**Dependensi:** T171, T172, T173
**Estimasi:** 0,5 hari

## Latar belakang
**Sumber:** pemilik produk saat meninjau T173 (2026-11-29).

- Di tablet dan laptop, aksi sesi masih tersembunyi di menu bilah atas, dan daftar siswa memakai lebar layar yang sempit.
- Kartu hilang/tertinggal harus lewat tombol "Kartu hilang?" lalu memilih siswa dari daftar. Lebih cepat bila tombolnya langsung ada di baris siswa.

Usulan tata letak (HP, tablet, laptop) disetujui di kanvas desain sebelum dikerjakan.

## Keputusan
1. **Tablet dan laptop (≥ 768 px):** dua kolom.
   - **Panel kiri** (16rem, 20rem mulai 1280 px) tetap di tempat saat daftar digulir. Isinya Cari peserta, jumlah per status (ketuk untuk menyaring), dan Aksi sesi.
   - **Kanan:** daftar siswa berkelompok. Di layar sangat lebar (≥ 1536 px), kelompok selain Perlu perhatian dibuat dua kolom.
   - Menu Aksi sesi di bilah atas disembunyikan di ukuran ini.
2. **HP:** satu kolom seperti sebelumnya; Aksi sesi tetap di menu bilah atas.
3. **Tombol "Cetak kartu" di setiap baris siswa** (bagi yang boleh beraksi, selama sesi belum selesai): konfirmasi, lalu PDF kartu pengganti satu siswa (T173). Di HP tombolnya ikon dengan label dua baris.
4. Aksi lain (izinkan pindah perangkat, buka kunci, kode baru diktekan, tambah waktu, jeda, kumpulkan paksa, catat) tetap di modal saat nama diketuk.
5. Tombol "Kartu hilang?" di samping kotak cari dan route `POST /ujian/sesi/{sid}/awasi/kartu` dihapus; pilihan "Kartu hilang: cetak kartu pengganti" di modal juga dihapus (sudah ada di baris).

## Catatan implementasi
- **Aksi sesi** jadi template `proctor_session_actions` (awalan id per tempat), dipakai di menu bilah atas dan panel kiri.
- **Jumlah per status** pindah dari bagian yang diperbarui ke panel kiri (template `proctor_counts`). Data pembaruan membawa `<template data-counts-src>`; JS menyalin angkanya setelah setiap pembaruan, dan saringan dipasang di seluruh layar, bukan hanya di bagian yang diperbarui.
- **Tur:** langkah Aksi sesi ada di menu bilah atas (HP) dan panel kiri (tablet/laptop); tur hanya memakai yang terlihat.
- **Panduan** pengawas (md dan PDF) dan halaman Bantuan diperbarui.
- **Uji:** `TestReplaceCardHandlers` memeriksa tombol per baris di halaman dan data pembaruan, panel kiri, kepala sekolah tanpa tombol dan ditolak, serta PDF dari baris.
- **Harness visual:** `ujian-pengawas-50` dicek di HP 360 px, tablet 834 px, dan laptop 1440 px tanpa gulir horizontal.

## Kriteria selesai
- [x] Tablet dan laptop: aksi di kiri, daftar siswa di kanan
- [x] Setiap baris punya tombol Cetak kartu; aksi lain tetap di modal
- [x] HP tetap satu kolom tanpa gulir horizontal
