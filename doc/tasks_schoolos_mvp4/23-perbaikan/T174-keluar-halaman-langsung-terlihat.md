# T174 — Siswa keluar halaman langsung terlihat oleh pengawas

**Fase:** 23 Perbaikan
**Prioritas:** P1
**Dependensi:** T141 (integritas), T143 (layar pengawas)
**Estimasi:** 1,5 hari

## Latar belakang
**Sumber:** pemilik produk saat mencoba sekolah demo staging (2026-11-29): "ketika ada siswa yang keluar dari web, pengawas tidak langsung tahu, harus refresh terlebih dahulu".

Penyebab dari kode:
1. **Kejadian "keluar" baru dikirim saat siswa kembali.** `exam-take.js` mencatat waktu mulai keluar (`goAway`), tetapi kejadian `keluar` (beserta lamanya) baru dibuat di `comeBack`. Selama siswa masih di aplikasi lain, server tidak tahu apa-apa; halaman yang tersembunyi biasanya dibekukan browser HP.
2. **Status offline baru muncul setelah 75 detik** tanpa sinyal (`OfflineAfter`).
3. **Layar pengawas memperbarui tiap 10 detik** dan berhenti saat lembar aksi siswa terbuka, sehingga terasa harus di-refresh.

Akibatnya siswa yang keluar halaman selama 1 menit bisa tidak terlihat sama sekali sampai ia kembali.

## Keputusan
1. **Lapor saat mulai keluar:** pada `visibilitychange` (hidden), `pagehide`, dan `blur`, halaman ujian langsung mengirim `navigator.sendBeacon` ke endpoint simpan dengan kejadian `keluar_mulai`.
   - Tetap ditandatangani token attempt; ukurannya kecil.
   - Saat kembali, kejadian `keluar` (dengan lama) tetap dikirim seperti sekarang dan menutup status keluar.
2. **Server menyimpan `away_since`** pada attempt (kolom baru) dan menghapusnya saat kejadian `keluar` atau simpan berikutnya dari halaman yang terlihat.
3. **Layar pengawas:**
   - siswa dengan `away_since` langsung masuk **Perlu perhatian** dengan teks "Keluar halaman sejak 08.15 (2 menit)", bertambah setiap detik di browser;
   - **pembaruan tiap 5 detik** selama sesi berlangsung (10 detik di luar itu) dan **tetap berjalan saat lembar aksi terbuka** (lembar tidak ditutup; hanya isinya yang diperbarui);
   - penanda "Diperbarui x detik lalu" menjadi merah dan menyarankan muat ulang bila > 30 detik (sudah ada; dicek).
4. **Peringatan:** getar (HP) dan suara singkat opsional saat ada peserta baru di Perlu perhatian; bisa dimatikan pengawas.
5. **Pusat kendali:** jumlah "keluar halaman sekarang" per ruang ikut diperbarui.
6. **Beban server:** 5 detik × ruang aktif. Diukur di uji beban (T146 loadtest), target tetap p95 simpan < 300 ms pada 2.000 peserta. Bila melebihi, layar pengawas memakai `If-None-Match` (ETag isi daftar) agar respons tanpa perubahan kosong.

## Langkah
1. Migrasi: `exam_attempts.away_since timestamptz`.
2. `exam-take.js`: `sendBeacon` saat keluar (dengan fallback `fetch` keepalive), tanpa menggandakan kejadian; uji di Chrome Android dan iOS Safari.
3. Handler simpan: terima `keluar_mulai`, isi atau hapus `away_since`; validasi urutan kejadian.
4. Query layar pengawas: status "keluar halaman" dari `away_since`; Perlu perhatian.
5. `exam-proctor.js`: interval 5 detik saat berlangsung, tetap memperbarui saat lembar terbuka, waktu "sejak" berjalan di browser, getar/suara.
6. Uji:
   - beacon membuat `away_since`, kembali menghapusnya;
   - layar pengawas menampilkan "keluar halaman" tanpa muat ulang (uji data endpoint);
   - kejadian tidak ganda;
   - uji beban singkat.

## Catatan implementasi
- **Bukan kejadian baru, tetapi status:** permintaan simpan mendapat field `away` (`0` = di halaman, > 0 = keluar sejak, ms jam server; kosong = klien lama, tidak mengubah apa pun). Status disimpan di `exam_attempts.away_since` (migrasi 090) lewat UPDATE yang sama di `SaveAnswers`, yang hanya menulis bila statusnya berubah. Kejadian `keluar` beserta lamanya tetap dicatat saat siswa kembali, jadi hitungan dan kunci integritas (T141) tidak berubah.
- **`exam-take.js`:**
  - `goAway` langsung mengirim permintaan kecil `fetch` dengan `keepalive` berisi `away`, sehingga tetap terkirim walau halaman disembunyikan; gagal diabaikan;
  - setiap simpan menyertakan `away`;
  - keluar kurang dari 1 detik yang sempat dilaporkan memaksa satu simpan (`away: 0`) saat kembali;
  - `sendBeacon` tidak dipakai karena tidak bisa mengirim token attempt di header; `fetch` keepalive didukung Chrome Android dan Safari iOS 13+.
- **Waktu keluar dibatasi** ke rentang mulai attempt sampai waktu server, sama seperti kejadian lain.
- **Layar pengawas:**
  - "Sedang keluar halaman" menjadi alasan perhatian kedua (setelah terkunci) dan baris itu naik ke atas;
  - keterangan "sejak N detik/menit lalu" dihitung tiap detik di browser memakai jam server;
  - getar saat ada siswa baru keluar halaman; suara belum dibuat;
  - pembaruan tiap 5 detik saat sesi berlangsung (10 detik selain itu), dan tetap berjalan saat lembar aksi terbuka (status di lembar ikut diperbarui).
- **Pusat kendali:** jumlah "Keluar halaman" per ruang dan total, dan masuk hitungan "Perlu perhatian".
- **Uji:**
  - `TestAwayShownToProctor`: simpan mengisi, menjaga (klien lama), dan mengosongkan `away_since`; layar pengawas dan pusat kendali menampilkannya; attempt yang dikumpulkan tidak lagi tampil keluar;
  - `TestSaveRequestAway`: pembacaan field.
- **Belum diuji:**
  - perilaku `keepalive` di HP Android dan iPhone sungguhan (perlu dicek manual di staging);
  - uji beban dengan pembaruan 5 detik. Perkiraan: 50 ruang aktif = 10 permintaan/detik ke data layar pengawas, satu query per ruang; belum diukur dengan `loadtest`.

## Kriteria selesai
- [x] Siswa yang keluar halaman tampil di layar pengawas ≤ 10 detik tanpa muat ulang (diuji di server; dicek manual di HP Android dan iPhone setelah deploy)
- [x] Siswa yang kembali hilang dari "keluar halaman" ≤ 10 detik
- [x] Pembaruan tetap berjalan saat lembar aksi siswa terbuka
- [ ] Uji beban tetap dalam target (belum diukur, lihat catatan)
