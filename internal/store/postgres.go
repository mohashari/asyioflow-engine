package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"time"

	"github.com/mohashari/asyioflow-engine/internal/domain"
	"github.com/jmoiron/sqlx"
)

type PostgresStore struct {
	db *sqlx.DB
}

func NewPostgresStore(db *sqlx.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

type jobRow struct {
	ID         string         `db:"id"`
	Type       string         `db:"type"`
	Payload    []byte         `db:"payload"`
	Status     string         `db:"status"`
	Priority   int            `db:"priority"`
	MaxRetries int            `db:"max_retries"`
	Attempts   int            `db:"attempts"`
	Error      sql.NullString `db:"error"`
	RunAt      *time.Time     `db:"run_at"`
	CreatedAt  time.Time      `db:"created_at"`
	UpdatedAt  time.Time      `db:"updated_at"`
}

func (r *jobRow) toDomain() *domain.Job {
	var payload map[string]any
	if len(r.Payload) > 0 {
		json.Unmarshal(r.Payload, &payload)
	}
	return &domain.Job{
		ID:         r.ID,
		Type:       r.Type,
		Payload:    payload,
		Status:     domain.JobStatus(r.Status),
		Priority:   domain.Priority(r.Priority),
		MaxRetries: r.MaxRetries,
		Attempts:   r.Attempts,
		Error:      r.Error.String,
		RunAt:      r.RunAt,
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
	}
}

func (s *PostgresStore) SaveJob(ctx context.Context, job *domain.Job) error {
	payload, _ := json.Marshal(job.Payload)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO jobs (id, type, payload, status, priority, max_retries, attempts, error, run_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		job.ID, job.Type, payload, string(job.Status), int(job.Priority),
		job.MaxRetries, job.Attempts, job.Error, job.RunAt, job.CreatedAt, job.UpdatedAt,
	)
	return err
}

func (s *PostgresStore) GetJob(ctx context.Context, id string) (*domain.Job, error) {
	var row jobRow
	err := s.db.GetContext(ctx, &row, `SELECT * FROM jobs WHERE id=$1`, id)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return row.toDomain(), nil
}

func (s *PostgresStore) UpdateJob(ctx context.Context, job *domain.Job) error {
	job.UpdatedAt = time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `
		UPDATE jobs SET status=$1, attempts=$2, error=$3, updated_at=$4 WHERE id=$5`,
		string(job.Status), job.Attempts, job.Error, job.UpdatedAt, job.ID,
	)
	return err
}

func (s *PostgresStore) ListJobs(ctx context.Context, f ListJobsFilter) ([]*domain.Job, error) {
	query := `SELECT * FROM jobs WHERE 1=1`
	args := []any{}
	i := 1
	if f.Status != "" {
		query += ` AND status=$` + strconv.Itoa(i)
		args = append(args, string(f.Status))
		i++
	}
	if f.JobType != "" {
		query += ` AND type=$` + strconv.Itoa(i)
		args = append(args, f.JobType)
		i++
	}
	query += ` ORDER BY created_at DESC`
	if f.Limit > 0 {
		query += ` LIMIT $` + strconv.Itoa(i)
		args = append(args, f.Limit)
	}

	var rows []jobRow
	if err := s.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	jobs := make([]*domain.Job, 0, len(rows))
	for _, r := range rows {
		jobs = append(jobs, r.toDomain())
	}
	return jobs, nil
}
