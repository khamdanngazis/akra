# 23 — Perbaikan dari Pilot MVP 4

Folder ini berisi task perbaikan dari pilot modul ujian (T155), mengikuti pola `13-perbaikan/` MVP 3. Belum ada task; folder diisi setelah pilot pertama.

## Cara mencatat

- Satu masalah satu task, bernomor lanjut dari task terakhir di `22-modul-sekolah/` (T170, T171, …), memakai format task biasa: Fase, Dependensi, Estimasi, Latar belakang, Langkah, Kriteria selesai.
- **Latar belakang** menyebut sumbernya: sekolah dan rilis pilot, tiket, berita acara, wawancara, atau hasil `akra-ops pilot`.
- Tambah satu baris di tabel di bawah dan di indeks `00-index-mvp4.md`.

## Prioritas

| Prioritas | Arti | Contoh |
|---|---|---|
| P0 | Menghalangi rollout: jawaban hilang, nilai salah, kebocoran soal/kunci, peserta tidak bisa ujian | Kumpul otomatis gagal saat offline |
| P1 | Membuat attempt butuh bantuan pengawas, atau tiket > 1 per 100 peserta | Pesan login tidak jelas sehingga banyak reset kode |
| P2 | Memperlambat guru/koordinator di atas target bagian 9 | Impor Word lebih dari 5 menit untuk 20 soal |
| P3 | Kenyamanan | Urutan kolom laporan |

P0 dan P1 diselesaikan sebelum gelombang rollout berikutnya.

## Daftar task

| Task | Prioritas | Sumber | Ringkasan | Status |
|---|---|---|---|---|
| [T170](T170-coba-sebagai-siswa.md) | P2 | Pemilik produk, demo staging (2026-11-29) | Coba sebagai siswa: mengerjakan ujian sendiri seperti siswa tanpa tercatat di hasil | selesai |
| [T171](T171-tata-letak-layar-pengawas.md) | P1 | Pemilik produk, demo staging (2026-11-29) | Tata letak layar pengawas dan pusat kendali: aksi sesi di bilah atas, perlu perhatian di atas, daftar 50 siswa ringkas | selesai (uji keterbacaan menyusul) |
| [T172](T172-cari-peserta-pengawas.md) | P1 | Pemilik produk, demo staging (2026-11-29) | Cari peserta (nama, NIS, nomor) di layar pengawas dan pusat kendali | selesai |
| [T173](T173-kartu-hilang.md) | P1 | Pemilik produk, demo staging (2026-11-29) | Kartu hilang/tertinggal: tombol yang mudah ditemukan, kode baru per siswa, cetak kartu satu siswa | selesai |
| [T174](T174-keluar-halaman-langsung-terlihat.md) | P1 | Pemilik produk, demo staging (2026-11-29) | Siswa keluar halaman langsung terlihat pengawas (lapor saat mulai keluar, pembaruan 5 detik) | selesai (uji beban dan cek HP menyusul) |
| [T175](T175-pengawas-dua-kolom.md) | P1 | Pemilik produk, tinjauan T173 (2026-11-29) | Layar pengawas dua kolom (aksi kiri, daftar kanan) di tablet/laptop dan tombol Cetak kartu per baris | selesai |
