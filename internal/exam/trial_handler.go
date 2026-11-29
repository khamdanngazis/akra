package exam

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"akra/internal/auth"
	"akra/internal/platform/page"
)

// Coba sebagai siswa (T170): pengelola ujian mengerjakan ujiannya sendiri
// di halaman ujian siswa (template exam/take) dalam mode coba. Jawaban
// hanya di memori browser; saat dikumpulkan, jawaban dinilai lalu
// ditampilkan tanpa disimpan (tidak ada attempt, jawaban, kejadian, atau
// nilai).

// trialAttemptID adalah ID semu attempt mode coba (nama penyimpanan lokal
// di browser; tidak pernah dipakai server).
func trialAttemptID(examID string) string { return "coba-" + examID }

// maxTrialBody membatasi isi kumpul mode coba.
const maxTrialBody = 1 << 20

// trialVariant memilih paket (?paket=A, bawaan paket pertama).
func trialVariant(vs []Variant, label string) Variant {
	for _, v := range vs {
		if v.Label == label {
			return v
		}
	}
	return vs[0]
}

// trialPage membuka halaman ujian siswa untuk ujian e dalam mode coba.
func (h *Handler) trialPage(w http.ResponseWriter, r *http.Request) {
	id, sa := h.staff(r)
	e, ok := h.loadExam(w, r, sa, Write)
	if !ok {
		return
	}
	ctx := r.Context()
	vs, err := ListVariants(ctx, h.db, sa.SchoolID, e.ID)
	if err != nil {
		h.fail(w, r, "trial variants", err)
		return
	}
	var paper []PaperItem
	var v Variant
	if len(vs) > 0 {
		v = trialVariant(vs, r.URL.Query().Get("paket"))
		if paper, err = LoadPaper(ctx, h.db, e, v.ID); err != nil {
			h.fail(w, r, "trial paper", err)
			return
		}
	}
	if len(paper) == 0 {
		// Ujiannya ada, hanya belum berisi soal: pesan biasa, bukan 404
		// (404 berarti ujian tidak ada atau bukan milik sekolah ini).
		h.render.Render(w, r, http.StatusOK, "error", page.ErrorView{User: id, Title: "Belum ada soal",
			Message: "Tambahkan soal ke ujian ini dulu, lalu coba sebagai siswa."})
		return
	}
	a := Attempt{ID: trialAttemptID(e.ID), ExamID: e.ID, VariantID: v.ID}
	for _, it := range paper {
		a.QuestionOrder = append(a.QuestionOrder, it.Question.ID)
	}
	d, err := LoadDelivery(ctx, h.db, e, a, staffAssetURL)
	if err != nil {
		h.fail(w, r, "trial delivery", err)
		return
	}
	now := time.Now()
	view := takeView{
		Participant: auth.Participant{Name: id.FullName},
		Info:        SessionInfo{ExamID: e.ID, ExamName: e.Name, Purpose: e.Purpose, Subject: e.SubjectName, Duration: e.DurationMinutes, Questions: len(paper)},
		Attempt:     a,
		Delivery:    d,
		State: takeState{IDs: a.QuestionOrder, Answers: map[string]AnswerState{}, Deadline: now.Add(time.Duration(e.DurationMinutes) * time.Minute).UnixMilli(),
			Now: now.UnixMilli(), Back: e.AllowBack, Key: "akra-ujian-coba-" + id.UserID, LockAfter: e.IntegrityLimit, LockLeft: e.IntegrityLimit},
		Trial:        e.ID,
		TrialVariant: v.Label,
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if fr, ok := h.render.(fragmentRenderer); ok {
		fr.RenderFragment(w, r, http.StatusOK, "exam/take", "take", view)
		return
	}
	h.render.Render(w, r, http.StatusOK, "exam/take", view)
}

// trialRow adalah hasil satu soal di halaman hasil mode coba.
type trialRow struct {
	Number   int
	Kind     Kind
	Excerpt  string
	Points   int
	Earned   string // poin yang didapat, mis. "1,50"; kosong untuk esai
	Answered bool
	Essay    bool // esai: dinilai guru
	Full     bool // poin penuh
	Key      []string
}

type trialResultView struct {
	User     auth.Identity
	Exam     Exam
	Variant  string
	Score    string
	Answered int
	Total    int
	Essays   int
	Rows     []trialRow
}

// trialSubmit menilai jawaban mode coba tanpa menyimpan apa pun.
func (h *Handler) trialSubmit(w http.ResponseWriter, r *http.Request) {
	id, sa := h.staff(r)
	e, ok := h.loadExam(w, r, sa, Write)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxTrialBody)
	if err := r.ParseForm(); err != nil {
		page.BadRequest(h.render, w, r, id, "Jawaban tidak terbaca", "Jawaban mode coba tidak bisa dibaca. Coba lagi dari halaman ujian.")
		return
	}
	var sent map[string]struct {
		V json.RawMessage `json:"v"`
	}
	if raw := r.PostForm.Get("jawaban"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &sent); err != nil {
			page.BadRequest(h.render, w, r, id, "Jawaban tidak terbaca", "Jawaban mode coba tidak bisa dibaca. Coba lagi dari halaman ujian.")
			return
		}
	}
	ctx := r.Context()
	vs, err := ListVariants(ctx, h.db, sa.SchoolID, e.ID)
	if err != nil || len(vs) == 0 {
		h.fail(w, r, "trial variants", errors.Join(err, ErrNotFound))
		return
	}
	v := trialVariant(vs, r.PostForm.Get("paket"))
	items, err := LoadGradeItems(ctx, h.db, e, v.ID)
	if err != nil {
		h.fail(w, r, "trial grade items", err)
		return
	}
	answers := map[string]json.RawMessage{}
	for qid, a := range sent {
		if len(a.V) > 0 && string(a.V) != "null" {
			answers[qid] = a.V
		}
	}
	g := GradeAnswers(items, answers, nil)
	byQ := map[string]*int{}
	for _, a := range g.Answers {
		byQ[a.QuestionID] = a.Points
	}
	view := trialResultView{User: id, Exam: e, Variant: v.Label, Score: ScoreLabel(g.ScoreX100), Total: len(items)}
	for i, it := range items {
		row := trialRow{Number: i + 1, Kind: it.Question.Kind, Excerpt: it.Question.Excerpt(), Points: it.Points, Key: keyLines(it.Question)}
		_, row.Answered = answers[it.Question.ID]
		if row.Answered {
			view.Answered++
		}
		if pts, ok := byQ[it.Question.ID]; ok {
			if pts == nil {
				row.Essay = true
				view.Essays++
			} else {
				row.Earned = ScoreLabel(*pts / 100)
				row.Full = *pts >= it.Points*PointsUnit
			}
		} else if it.Question.Kind == KindEssay {
			row.Essay = true
		} else {
			row.Earned = "0,00"
		}
		view.Rows = append(view.Rows, row)
	}
	w.Header().Set("Cache-Control", "private, no-store")
	h.render.Render(w, r, http.StatusOK, "exam/trial_result", view)
}
