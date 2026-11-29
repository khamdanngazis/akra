package exam

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"akra/internal/testutil"
)

// Kartu hilang/tertinggal (T173): kartu pengganti mengganti kode satu
// siswa saja; kartu lama siswa itu ditolak, kartu siswa lain tetap
// berlaku, dan audit tercatat.
func TestReplaceCard(t *testing.T) {
	e := newProctorEnv(t)
	ctx := context.Background()
	if len(e.cards) < 2 {
		t.Fatal("fixture needs two cards")
	}
	lost, other := e.cards[0], e.cards[1]
	var pid string
	if err := e.tx.QueryRow(ctx, `SELECT p.id FROM exam_session_participants p JOIN students s ON s.id = p.student_id
		WHERE p.session_id = $1 AND s.nis = $2`, e.sess.ID, lost.Identifier).Scan(&pid); err != nil {
		t.Fatal(err)
	}

	card, err := ReplaceCard(ctx, e.tx, NewIssuer(), e.owner, e.sess.ID, pid, "https://akra.test", e.real)
	if err != nil {
		t.Fatal(err)
	}
	if card.Code == "" || card.Code == lost.Code || card.Replaced == "" || card.Identifier != lost.Identifier ||
		!strings.Contains(card.LoginURL, "nis="+lost.Identifier) {
		t.Fatalf("card = %+v", card)
	}
	login := func(ident, code, dev string) error {
		_, err := Login(ctx, e.tx, LoginRequest{SchoolID: e.a.ID, Identifier: ident, Code: code, DeviceID: dev, Now: e.real})
		return err
	}
	if login(lost.Identifier, lost.Code, devProctor3) == nil {
		t.Error("old card still accepted")
	}
	if err := login(lost.Identifier, card.Code, devProctor3); err != nil {
		t.Errorf("replacement card rejected: %v", err)
	}
	if err := login(other.Identifier, other.Code, "dddddddd-dddd-4ddd-8ddd-dddddddddddd"); err != nil {
		t.Errorf("other student's card changed: %v", err)
	}
	var n int
	e.tx.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE school_id = $1 AND entity_id = $2
		AND action IN ('exam.participant_reset_login', 'exam.card_reprint_single')`, e.a.ID, pid).Scan(&n)
	if n != 2 {
		t.Errorf("audit rows = %d, want 2", n)
	}

	// Peserta sekolah lain atau sesi lain: tidak ditemukan.
	if _, err := ReplaceCard(ctx, e.tx, NewIssuer(), e.owner, e.b.ExamSessionID, pid, "", e.real); err != ErrNotFound {
		t.Errorf("wrong session = %v", err)
	}
}

func TestReplaceCardHandlers(t *testing.T) {
	e := newProctorEnv(t)
	ctx := context.Background()
	page := "/ujian/sesi/" + e.sess.ID + "/awasi"
	proctor := testutil.User{ID: e.a.Teacher.ID, Role: "guru"}
	var pid string
	if err := e.tx.QueryRow(ctx, `SELECT id FROM exam_session_participants WHERE session_id = $1 ORDER BY participant_no LIMIT 1`, e.sess.ID).Scan(&pid); err != nil {
		t.Fatal(err)
	}

	// Layar pengawas (T175): tombol Cetak kartu di setiap baris, juga di
	// data pembaruan; panel kiri berisi cari, jumlah, dan aksi sesi.
	rowForm := `action="` + page + `/peserta/` + pid + `"`
	body := e.staffDo(http.MethodGet, page, proctor, nil).Body.String()
	if !strings.Contains(body, rowForm) || !strings.Contains(body, "Cetak kartu</span>") || strings.Contains(body, "Kartu hilang?") ||
		!strings.Contains(body, "proctor-side-actions") || !strings.Contains(body, "data-counts") {
		t.Error("proctor page has no per-row Cetak kartu or side panel")
	}
	if data := e.staffDo(http.MethodGet, page+"/data", proctor, nil).Body.String(); !strings.Contains(data, rowForm) || !strings.Contains(data, "data-counts-src") {
		t.Error("live data has no per-row Cetak kartu or counts")
	}
	// Kepala sekolah hanya melihat: tanpa tombol, aksi ditolak.
	if body := e.staffDo(http.MethodGet, page, e.a.Principal, nil).Body.String(); strings.Contains(body, "Cetak kartu</span>") {
		t.Error("read-only viewer sees Cetak kartu")
	}
	pdf := func(rec interface {
		Result() *http.Response
	}) bool {
		res := rec.Result()
		return res.StatusCode == http.StatusOK && res.Header.Get("Content-Type") == "application/pdf"
	}
	if rec := e.staffDo(http.MethodPost, page+"/peserta/"+pid, proctor, url.Values{"aksi": {"kartu"}}); !pdf(rec) {
		t.Errorf("row replacement card = %d", rec.Code)
	}
	if rec := e.staffDo(http.MethodPost, page+"/peserta/"+pid, e.a.Principal, url.Values{"aksi": {"kartu"}}); rec.Code != http.StatusForbidden {
		t.Errorf("principal = %d", rec.Code)
	}
	// Peserta sesi sekolah lain: pesan, bukan PDF.
	if rec := e.staffDo(http.MethodPost, page+"/peserta/"+e.b.ExamSessionID, proctor, url.Values{"aksi": {"kartu"}}); rec.Code != http.StatusSeeOther {
		t.Errorf("foreign participant = %d", rec.Code)
	}

	// Tab Dokumen ujian: kartu pengganti per siswa, terpisah dari cetak ulang semua.
	examPage := examPath(e.sess.ExamID) + "?tab=dokumen"
	body = e.staffDo(http.MethodGet, examPage, e.a.Admin, nil).Body.String()
	if !strings.Contains(body, "Kartu pengganti satu siswa") || !strings.Contains(body, "Cetak ulang semua kartu") {
		t.Error("docs tab has no per-student replacement")
	}
	if rec := e.staffDo(http.MethodPost, "/ujian/paket/"+e.sess.ExamID+"/kartu/peserta", e.a.Admin,
		url.Values{"session_id": {e.sess.ID}, "peserta": {pid}}); !pdf(rec) {
		t.Errorf("docs replacement card = %d", rec.Code)
	}
	if rec := e.staffDo(http.MethodPost, "/ujian/paket/"+e.sess.ExamID+"/kartu/peserta", e.a.Admin,
		url.Values{"session_id": {e.b.ExamSessionID}, "peserta": {pid}}); rec.Code != http.StatusSeeOther {
		t.Errorf("docs foreign session = %d", rec.Code)
	}
}

// Agenda PTS/PAS: kartu pengganti dari tab Dokumen agenda dicari dengan NIS.
func TestReplaceCardEvent(t *testing.T) {
	e := newControlEnv(t)
	path := "/ujian/agenda/" + e.a.ExamEventID + "/kartu/peserta"
	lost := e.cards[0]
	rec := e.staffDo(http.MethodPost, path, e.a.Admin, url.Values{"nis": {lost.Identifier}})
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("event replacement card = %d", rec.Code)
	}
	if _, err := Login(context.Background(), e.tx, LoginRequest{SchoolID: e.a.ID, Identifier: lost.Identifier, Code: lost.Code,
		DeviceID: devProctor3, Now: e.real}); err == nil {
		t.Error("old card still accepted")
	}
	if rec := e.staffDo(http.MethodPost, path, e.a.Admin, url.Values{"nis": {"tidak-ada"}}); rec.Code != http.StatusSeeOther {
		t.Errorf("unknown nis = %d", rec.Code)
	}
	if rec := e.staffDo(http.MethodPost, path, e.a.Principal, url.Values{"nis": {lost.Identifier}}); rec.Code != http.StatusForbidden {
		t.Errorf("principal = %d", rec.Code)
	}
}
