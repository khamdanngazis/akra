package exam

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"akra/internal/platform/database"
)

// Kartu pengganti (T173): kartu hilang atau tertinggal diganti untuk satu
// siswa saja. Kode lama tidak bisa dicetak ulang (disimpan sebagai hash),
// jadi siswa itu mendapat kode baru untuk semua sesinya yang belum
// berakhir dalam cakupan kartunya (agenda bila sesinya bagian agenda,
// selain itu ujiannya). Kode siswa lain tidak berubah.

// ReplaceCard membuat kode baru dan kartu pengganti untuk peserta
// participantID (di sesi sessionID bila tidak kosong). Kartu lama siswa
// itu tidak berlaku lagi untuk sesi-sesi tersebut.
func ReplaceCard(ctx context.Context, db database.DB, is *Issuer, sa StaffActor, sessionID, participantID, baseURL string, now time.Time) (Card, error) {
	var c Card
	if !database.IsUUID(participantID) || (sessionID != "" && !database.IsUUID(sessionID)) {
		return c, ErrNotFound
	}
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var o Owner
		var sid, aid, eventID *string
		var examID, title string
		err := tx.QueryRow(ctx, `SELECT p.student_id::text, p.applicant_id::text, x.exam_id::text, x.event_id::text, coalesce(ev.name, e.name)
			FROM exam_session_participants p
			JOIN exam_sessions x ON x.id = p.session_id AND x.cancelled_at IS NULL
			JOIN exams e ON e.id = x.exam_id
			LEFT JOIN exam_events ev ON ev.id = x.event_id
			WHERE p.school_id = $1 AND p.id = $2 AND ($3 = '' OR p.session_id::text = $3)
			FOR UPDATE OF p`, sa.SchoolID, participantID, sessionID).Scan(&sid, &aid, &examID, &eventID, &title)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("exam: replace card participant: %w", err)
		}
		if sid != nil {
			o.StudentID = *sid
		}
		if aid != nil {
			o.ApplicantID = *aid
		}
		sc := CardScope{ExamID: examID, Owner: o}
		if eventID != nil {
			sc = CardScope{EventID: *eventID, Owner: o}
		}
		lh, err := LoadLetterhead(ctx, tx, sa.SchoolID)
		if err != nil {
			return err
		}
		owners, err := loadCardOwners(ctx, tx, sa.SchoolID, sc, lh.Loc)
		if errors.Is(err, ErrNoSessions) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		co := owners[0]
		var ws []CardWindow
		for _, w := range co.windows {
			if w.End.After(now) {
				ws = append(ws, w)
			}
		}
		if len(ws) == 0 {
			return ErrSessionOver
		}
		if first := ws[0].Start; first.Sub(now) > CardLead {
			return &TooEarlyError{Opens: first.Add(-CardLead)}
		}
		c = Card{Title: title, Name: co.name, Identifier: co.id, Number: co.number, ClassName: co.className, Room: co.room, Seat: co.seat,
			Lines: co.lines, LoginURL: ParticipantLoginURL(baseURL, lh.Code, co.id), Replaced: now.In(lh.Loc).Format("02/01 15.04")}
		if c.Code, err = is.IssueCard(ctx, tx, sa.SchoolID, sa.UserID, o, ws); err != nil {
			return err
		}
		detail := map[string]any{"session_id": ws[0].SessionID, "sessions": len(ws), "card": true}
		if err := recordAudit(ctx, tx, sa, "exam.participant_reset_login", "exam_session_participant", participantID, nil, detail); err != nil {
			return err
		}
		return recordAudit(ctx, tx, sa, "exam.card_reprint_single", "exam_session_participant", participantID, nil, detail)
	})
	return c, err
}

// FindEventParticipant mencari peserta agenda eventID dengan NIS, nomor
// pendaftaran, atau nomor peserta q; mengembalikan peserta di sesi
// pertamanya yang belum berakhir (untuk kartu pengganti dari tab Dokumen).
func FindEventParticipant(ctx context.Context, q database.DBTX, schoolID, eventID, ident string, now time.Time) (string, error) {
	var id string
	err := q.QueryRow(ctx, `SELECT p.id FROM exam_session_participants p
		JOIN exam_sessions x ON x.id = p.session_id AND x.cancelled_at IS NULL
		LEFT JOIN students s ON s.id = p.student_id LEFT JOIN applicants a ON a.id = p.applicant_id
		WHERE p.school_id = $1 AND x.event_id = $2 AND $3 <> ''
		  AND (s.nis = $3 OR a.registration_number = $3 OR p.participant_no = $3)
		ORDER BY (x.ends_at <= $4), x.starts_at LIMIT 1`, schoolID, eventID, ident, now).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("exam: find event participant: %w", err)
	}
	return id, nil
}
