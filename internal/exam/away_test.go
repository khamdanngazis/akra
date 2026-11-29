package exam

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"akra/internal/testutil"
)

// Siswa keluar halaman langsung terlihat pengawas (T174): perangkat
// melaporkan awal keluar saat itu juga; simpan berikutnya di halaman
// mengosongkannya; layar pengawas dan pusat kendali menampilkannya.
func TestAwayShownToProctor(t *testing.T) {
	e := newProctorEnv(t)
	ctx := context.Background()
	students := e.students(t)
	proctor := testutil.User{ID: e.a.Teacher.ID, Role: "guru"}
	a0 := e.start(t, students[0], dev1)
	e.start(t, students[1], dev2)
	awaySince := func() *time.Time {
		t.Helper()
		var at *time.Time
		if err := e.tx.QueryRow(ctx, `SELECT away_since FROM exam_attempts WHERE id = $1`, a0.ID).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	save := func(away int64, at time.Time) {
		t.Helper()
		if _, err := SaveAnswers(ctx, e.tx, e.a.ID, a0.ID, dev1, SaveRequest{Pos: -1, Away: away}, at); err != nil {
			t.Fatal(err)
		}
	}

	// Mulai keluar halaman (5 detik setelah mulai): tersimpan tanpa menunggu
	// siswa kembali. Waktu sebelum attempt mulai dibatasi ke waktu mulai.
	left := e.real.Add(5 * time.Second)
	save(left.UnixMilli(), e.real.Add(6*time.Second))
	if at := awaySince(); at == nil || at.UnixMilli() != left.UnixMilli() {
		t.Fatalf("away_since = %v, want %v", at, left)
	}
	// Klien lama (tanpa field away): status tidak berubah.
	save(-1, e.real.Add(7*time.Second))
	if awaySince() == nil {
		t.Error("old client cleared away_since")
	}

	m, err := LoadMonitor(ctx, e.tx, e.a.ID, e.sess.ID, e.real)
	if err != nil {
		t.Fatal(err)
	}
	first := m.Rows[0]
	if first.AttemptID != a0.ID || first.AwaySince == nil || len(first.Attention) == 0 || first.Attention[0] != "Sedang keluar halaman" ||
		m.Counts["perhatian"] != 1 {
		t.Errorf("monitor first row = %+v, counts %v", first, m.Counts)
	}
	// Potongan data layar pengawas: penanda dan waktu mulai keluar.
	page := "/ujian/sesi/" + e.sess.ID + "/awasi"
	body := e.staffDo(http.MethodGet, page+"/data", proctor, nil).Body.String()
	if !strings.Contains(body, "Sedang keluar halaman") || !strings.Contains(body, `data-away-since="`+itoa64(left.UnixMilli())+`"`) {
		t.Errorf("proctor data lacks the away state")
	}
	// Pusat kendali: dihitung sebagai keluar halaman dan perlu perhatian.
	if _, err := e.tx.Exec(ctx, `UPDATE exam_sessions SET event_id = $2 WHERE id = $1`, e.sess.ID, e.a.ExamEventID); err != nil {
		t.Fatal(err)
	}
	ss, err := LoadControlSessions(ctx, e.tx, e.a.ID, e.a.ExamEventID, e.real.Add(-24*time.Hour), e.real.Add(24*time.Hour), e.real)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range ss {
		if s.ID == e.sess.ID {
			found = true
			if s.Away != 1 || s.Attention < 1 {
				t.Errorf("control session away %d attention %d", s.Away, s.Attention)
			}
		}
	}
	if !found {
		t.Error("session not on the control center")
	}

	// Kembali ke halaman: simpan berikutnya mengosongkan status keluar.
	save(0, e.real.Add(8*time.Second))
	if at := awaySince(); at != nil {
		t.Errorf("away_since after return = %v", at)
	}
	if m, _ := LoadMonitor(ctx, e.tx, e.a.ID, e.sess.ID, e.real); m.Counts["perhatian"] != 0 {
		t.Errorf("attention after return = %v", m.Counts)
	}
	// Sudah dikumpulkan: tidak lagi tampil keluar halaman.
	save(e.real.Add(9*time.Second).UnixMilli(), e.real.Add(9*time.Second))
	if _, err := e.tx.Exec(ctx, `UPDATE exam_attempts SET status = 'dikumpulkan', submitted_at = $2, submit_reason = 'peserta' WHERE id = $1`, a0.ID, e.real); err != nil {
		t.Fatal(err)
	}
	if m, _ := LoadMonitor(ctx, e.tx, e.a.ID, e.sess.ID, e.real); m.Counts["perhatian"] != 0 {
		t.Errorf("submitted attempt still away: %v", m.Counts)
	}
}

// Field away permintaan simpan: kosong (klien lama) tidak mengubah status.
func TestSaveRequestAway(t *testing.T) {
	for _, c := range []struct {
		body string
		want int64
	}{{`{"changes":[]}`, -1}, {`{"away":0}`, 0}, {`{"away":1764400000000}`, 1764400000000}, {`{"away":-5}`, -1}} {
		var r saveRequest
		if err := json.Unmarshal([]byte(c.body), &r); err != nil {
			t.Fatal(err)
		}
		if got := awayOf(r.Away); got != c.want {
			t.Errorf("%s: away = %d, want %d", c.body, got, c.want)
		}
	}
}

func itoa64(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
