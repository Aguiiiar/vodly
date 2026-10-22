package database

import (
	"database/sql"
	"fmt"
	"github.com/Aguiiiar/vodly/internal/domain"
	"github.com/Aguiiiar/vodly/migrations"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
)

type Store struct{ *sql.DB }

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "vodly.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, q := range []string{"PRAGMA journal_mode=WAL", "PRAGMA busy_timeout=5000", migrations.Initial} {
		if _, err = db.Exec(q); err != nil {
			db.Close()
			return nil, err
		}
	}
	var version int
	if err = db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		db.Close()
		return nil, err
	}
	if version < 2 {
		tx, e := db.Begin()
		if e != nil {
			db.Close()
			return nil, e
		}
		if _, e = tx.Exec(migrations.JobProgress); e == nil {
			_, e = tx.Exec("PRAGMA user_version=2")
		}
		if e == nil {
			e = tx.Commit()
		} else {
			tx.Rollback()
		}
		if e != nil {
			db.Close()
			return nil, e
		}
	}
	return &Store{db}, nil
}
func (s *Store) Recover() error {
	_, err := s.Exec("UPDATE jobs SET status='failed',error='Processamento interrompido. Tente novamente para reiniciar.',updated=CURRENT_TIMESTAMP WHERE status='running'")
	return err
}
func (s *Store) Videos(query, source string) ([]domain.Video, error) {
	rows, err := s.Query("SELECT id,title,source,path,duration,created FROM videos WHERE title LIKE ? AND (?='' OR source=?) ORDER BY created DESC,id DESC", "%"+query+"%", source, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Video{}
	for rows.Next() {
		var v domain.Video
		if err = rows.Scan(&v.ID, &v.Title, &v.Source, &v.Path, &v.Duration, &v.Created); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) Video(id string) (domain.Video, error) {
	var v domain.Video
	err := s.QueryRow("SELECT id,title,source,path,duration,created FROM videos WHERE id=?", id).Scan(&v.ID, &v.Title, &v.Source, &v.Path, &v.Duration, &v.Created)
	return v, err
}
func (s *Store) AddVideo(v domain.Video) error {
	_, err := s.Exec("INSERT INTO videos(id,title,source,path,duration) VALUES(?,?,?,?,?)", v.ID, v.Title, v.Source, v.Path, v.Duration)
	return err
}

const jobColumns = "id,video_id,kind,title,status,error,url,format,start,end,progress,created,stage,progress_known,downloaded_bytes,total_bytes,total_estimated,speed,eta_seconds,fragment,fragments,started,updated,prepare_mode"

func scanJob(row interface{ Scan(...any) error }) (domain.Job, error) {
	var j domain.Job
	err := row.Scan(&j.ID, &j.VideoID, &j.Kind, &j.Title, &j.Status, &j.Error, &j.URL, &j.Format, &j.Start, &j.End, &j.Progress, &j.Created, &j.Stage, &j.ProgressKnown, &j.Downloaded, &j.Total, &j.TotalEstimated, &j.Speed, &j.ETA, &j.Fragment, &j.Fragments, &j.Started, &j.Updated, &j.PrepareMode)
	return j, err
}
func (s *Store) Jobs() (out []domain.Job, err error) {
	rows, err := s.Query("SELECT " + jobColumns + " FROM jobs ORDER BY created DESC,id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		j, e := scanJob(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, j)
	}
	return out, rows.Err()
}
func (s *Store) Job(id string) (domain.Job, error) {
	return scanJob(s.QueryRow("SELECT "+jobColumns+" FROM jobs WHERE id=?", id))
}
func (s *Store) AddJob(j domain.Job) error {
	r, err := s.Exec("INSERT INTO jobs(id,video_id,kind,title,url,format,start,end) SELECT ?,?,?,?,?,?,?,? WHERE (SELECT COUNT(*) FROM jobs WHERE status IN ('queued','running'))<32", j.ID, j.VideoID, j.Kind, j.Title, j.URL, j.Format, j.Start, j.End)
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("A fila está cheia. Aguarde um processamento terminar.")
	}
	return nil
}
func (s *Store) Claim() (domain.Job, error) {
	return scanJob(s.QueryRow("UPDATE jobs SET status='running',error='',stage=CASE WHEN kind='export' THEN 'exporting' WHEN url='' THEN 'verifying' ELSE 'consulting' END,started=CURRENT_TIMESTAMP,updated=CURRENT_TIMESTAMP,progress=0,progress_known=0,downloaded_bytes=0,total_bytes=0,speed=0,eta_seconds=-1 WHERE id=(SELECT id FROM jobs WHERE status='queued' ORDER BY created,id LIMIT 1) AND status='queued' RETURNING " + jobColumns))
}

// State transitions use compare-and-swap so a cancelled job cannot become completed.
func (s *Store) Transition(id, from, to, msg string) error {
	allowed := map[string]map[string]bool{
		"queued":    {"cancelled": true},
		"running":   {"cancelled": true, "failed": true},
		"failed":    {"queued": true},
		"cancelled": {"queued": true},
	}
	if !allowed[from][to] {
		return fmt.Errorf("Transição de processamento inválida.")
	}
	r, err := s.Exec("UPDATE jobs SET status=?,error=?,progress=CASE WHEN ?='queued' THEN 0 ELSE progress END,updated=CURRENT_TIMESTAMP WHERE id=? AND status=?", to, msg, to, id, from)
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("O estado deste processamento já mudou.")
	}
	return nil
}

// Complete atomically persists the imported video and the job's success.
func (s *Store) Complete(id string, v *domain.Video) error {
	tx, err := s.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	r, err := tx.Exec("UPDATE jobs SET status='completed',stage='completed',progress=100,progress_known=1,error='',updated=CURRENT_TIMESTAMP WHERE id=? AND status='running'", id)
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("O processamento foi cancelado ou já terminou.")
	}
	if v != nil {
		if _, err = tx.Exec("INSERT INTO videos(id,title,source,path,duration) VALUES(?,?,?,?,?)", v.ID, v.Title, v.Source, v.Path, v.Duration); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) Report(id string, p domain.JobProgress) error {
	_, err := s.Exec(`UPDATE jobs SET stage=?,progress=?,progress_known=?,
 title=CASE WHEN ?='' THEN title ELSE ? END,
 downloaded_bytes=CASE WHEN ?='downloading' THEN ? ELSE downloaded_bytes END,
 total_bytes=CASE WHEN ?='downloading' THEN ? ELSE total_bytes END,
 total_estimated=CASE WHEN ?='downloading' THEN ? ELSE total_estimated END,
 speed=?,eta_seconds=?,fragment=CASE WHEN ?='downloading' THEN ? ELSE fragment END,
 fragments=CASE WHEN ?='downloading' THEN ? ELSE fragments END,
 prepare_mode=CASE WHEN ?='' THEN prepare_mode ELSE ? END,
 updated=CURRENT_TIMESTAMP WHERE id=? AND status='running'`,
		p.Stage, max(0, min(100, p.Progress)), p.ProgressKnown, p.Title, p.Title,
		p.Stage, p.Downloaded, p.Stage, p.Total, p.Stage, p.TotalEstimated, p.Speed, p.ETA,
		p.Stage, p.Fragment, p.Stage, p.Fragments, p.PrepareMode, p.PrepareMode, id)
	return err
}
