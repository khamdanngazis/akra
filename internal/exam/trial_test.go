package exam

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Coba sebagai siswa (T170): pengelola membuka halaman ujian siswa dalam
// mode coba dan mendapat nilai saat mengumpulkan, tanpa ada yang tersimpan.
func TestTrialAsStudent(t *testing.T) {
	e := newSecEnv(t)
	ctx := context.Background()
	var examID string
	if err := e.tx.QueryRow(ctx, `SELECT exam_id::text FROM exam_sessions WHERE id = $1`, e.sess).Scan(&examID); err != nil {
		t.Fatal(err)
	}
	ex, err := GetExam(ctx, e.tx, e.a.ID, examID)
	if err != nil {
		t.Fatal(err)
	}
	path := "/ujian/paket/" + examID + "/coba"

	rec := staffGet(e, path+"?paket=A", e.owner)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "data-trial") || !strings.Contains(body, "Mode coba sebagai siswa") ||
		!strings.Contains(body, `action="`+path+`"`) || strings.Contains(body, "/u/a/") && strings.Contains(body, "/kumpul") {
		t.Fatalf("trial page = %d", rec.Code)
	}
	if !strings.Contains(body, `data-q="`) {
		t.Error("trial page has no questions")
	}

	// Jawab satu pilihan ganda dengan benar.
	vs, _ := ListVariants(ctx, e.tx, e.a.ID, examID)
	items, err := LoadGradeItems(ctx, e.tx, ex, vs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	answers := map[string]map[string]any{}
	for _, it := range items {
		if it.Question.Kind == KindMC && len(it.Key.Correct) > 0 {
			answers[it.Question.ID] = map[string]any{"v": it.Key.Correct[0], "f": false, "s": 1}
			break
		}
	}
	if len(answers) == 0 {
		t.Fatal("fixture exam has no multiple choice question")
	}
	raw, _ := json.Marshal(answers)
	count := func() (n int) {
		t.Helper()
		if err := e.tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM exam_attempts WHERE exam_id = $1)
			+ (SELECT count(*) FROM exam_answers a JOIN exam_attempts t ON t.id = a.attempt_id WHERE t.exam_id = $1)
			+ (SELECT count(*) FROM exam_attempt_events v JOIN exam_attempts t ON t.id = v.attempt_id WHERE t.exam_id = $1)
			+ (SELECT count(*) FROM audit_logs WHERE school_id = $2)`, examID, e.a.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := count()
	rec = e.post(path, e.owner.UserID, "guru", url.Values{"paket": {"A"}, "jawaban": {string(raw)}})
	body = rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "Hasil coba sebagai siswa") || !strings.Contains(body, "1/"+itoa(len(items))) {
		t.Fatalf("trial result = %d\n%s", rec.Code, body)
	}
	if after := count(); after != before {
		t.Errorf("trial stored data: %d rows before, %d after", before, after)
	}
	if rec := e.post(path, e.owner.UserID, "guru", url.Values{"jawaban": {"bukan json"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("bad answers = %d", rec.Code)
	}

	// Hanya pengelola ujian: kepala sekolah dan guru lain ditolak.
	for _, who := range []struct{ id, role string }{{e.a.Principal.ID, "kepala_sekolah"}, {e.teacher2, "guru"}} {
		if rec := e.getAs(path, who.id, who.role); rec.Code != http.StatusForbidden && rec.Code != http.StatusNotFound {
			t.Errorf("%s trial = %d", who.role, rec.Code)
		}
	}

	// Ujian tanpa soal: pesan, bukan error.
	empty, err := CreateExam(ctx, e.tx, e.owner, BasicsForm{Name: "Ulangan Kosong", Purpose: string(PurposeQuiz), SubjectID: e.a.SubjectID,
		GradeLevel: "7", Duration: "30"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if rec := staffGet(e, "/ujian/paket/"+empty.ID+"/coba", e.owner); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Belum ada soal") {
		t.Errorf("empty exam trial = %d", rec.Code)
	}
}
