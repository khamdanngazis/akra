-- Siswa sedang keluar halaman ujian (T174): diisi perangkat saat mulai
-- keluar (permintaan keepalive), dikosongkan saat kembali, sehingga
-- pengawas melihatnya tanpa menunggu siswa kembali.
ALTER TABLE exam_attempts ADD COLUMN away_since timestamptz;
