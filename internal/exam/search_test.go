package exam

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"akra/internal/testutil"
)

// Cari peserta (T172): layar pengawas punya kotak cari di luar bagian
// yang diperbarui dan setiap baris membawa teks cari; pusat kendali
// menampilkan daftar peserta hari ini yang menaut ke layar pengawas.
func TestParticipantSearch(t *testing.T) {
	e := newProctorEnv(t)
	page := "/ujian/sesi/" + e.sess.ID + "/awasi"
	rec := e.staffDo(http.MethodGet, page, testutil.User{ID: e.a.Teacher.ID, Role: "guru"}, nil)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "data-search-input") {
		t.Fatalf("proctor page = %d, search box missing", rec.Code)
	}
	if strings.Index(body, "data-search-input") > strings.Index(body, "data-live") {
		t.Error("search box must sit outside the live region so polling keeps it")
	}
	if !strings.Contains(body, `data-row data-search="`) {
		t.Error("rows carry no search text")
	}
	// Bagian yang diperbarui juga membawa teks cari.
	if rec := e.staffDo(http.MethodGet, page+"/data", testutil.User{ID: e.a.Teacher.ID, Role: "guru"}, nil); !strings.Contains(rec.Body.String(), `data-search="`) {
		t.Errorf("live data = %d without search text", rec.Code)
	}
}

func TestControlSearch(t *testing.T) {
	e := newControlEnv(t)
	var name string
	if err := e.tx.QueryRow(context.Background(), `SELECT s.full_name FROM exam_session_participants p JOIN students s ON s.id = p.student_id
		WHERE p.session_id = $1 LIMIT 1`, e.sess.ID).Scan(&name); err != nil {
		t.Fatal(err)
	}
	for _, who := range []testutil.User{e.a.Admin, e.a.Principal} {
		rec := e.staffDo(http.MethodGet, e.page, who, nil)
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, "data-find-input") || !strings.Contains(body, name) ||
			!strings.Contains(body, "/ujian/sesi/"+e.sess.ID+"/awasi?cari=") {
			t.Errorf("%s control search = %d", who.Role, rec.Code)
		}
	}
}
