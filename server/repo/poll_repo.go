package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"quick-poll/model"
	"quick-poll/slug"
)

var (
	ErrPollNotFound   = errors.New("poll not found")
	ErrAlreadyVoted   = errors.New("already voted on this poll")
	ErrOptionNotFound = errors.New("option not found for this poll")
)

type PollRepo struct {
	pool *pgxpool.Pool
}

func NewPollRepo(pool *pgxpool.Pool) *PollRepo {
	return &PollRepo{pool: pool}
}

func (r *PollRepo) CreatePoll(ctx context.Context, question string, options []string) (*model.PollResponse, error) {
	s, err := slug.Generate()
	if err != nil {
		return nil, fmt.Errorf("generate slug: %w", err)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var pollID int64
	var createdAt = new(model.Poll).CreatedAt
	err = tx.QueryRow(ctx,
		"INSERT INTO polls (slug, question) VALUES ($1, $2) RETURNING id, created_at",
		s, question,
	).Scan(&pollID, &createdAt)
	if err != nil {
		return nil, fmt.Errorf("insert poll: %w", err)
	}

	resp := &model.PollResponse{
		Slug:      s,
		Question:  question,
		CreatedAt: createdAt,
		Options:   make([]model.OptionResponse, 0, len(options)),
	}

	for i, text := range options {
		var optID int64
		err = tx.QueryRow(ctx,
			"INSERT INTO options (poll_id, text, position) VALUES ($1, $2, $3) RETURNING id",
			pollID, text, i,
		).Scan(&optID)
		if err != nil {
			return nil, fmt.Errorf("insert option: %w", err)
		}
		resp.Options = append(resp.Options, model.OptionResponse{
			ID:       optID,
			Text:     text,
			Position: int16(i),
		})
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return resp, nil
}

func (r *PollRepo) GetBySlug(ctx context.Context, s string) (*model.PollResponse, error) {
	var pollID int64
	resp := &model.PollResponse{Slug: s}

	err := r.pool.QueryRow(ctx,
		"SELECT id, question, created_at FROM polls WHERE slug = $1", s,
	).Scan(&pollID, &resp.Question, &resp.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPollNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query poll: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		"SELECT id, text, position FROM options WHERE poll_id = $1 ORDER BY position", pollID,
	)
	if err != nil {
		return nil, fmt.Errorf("query options: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var o model.OptionResponse
		if err := rows.Scan(&o.ID, &o.Text, &o.Position); err != nil {
			return nil, fmt.Errorf("scan option: %w", err)
		}
		resp.Options = append(resp.Options, o)
	}

	return resp, nil
}

func (r *PollRepo) CastVote(ctx context.Context, s string, optionID int64, voterIP string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var pollID int64
	err = tx.QueryRow(ctx, "SELECT id FROM polls WHERE slug = $1", s).Scan(&pollID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPollNotFound
	}
	if err != nil {
		return fmt.Errorf("query poll: %w", err)
	}

	// Verify option belongs to this poll
	var exists bool
	err = tx.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM options WHERE id = $1 AND poll_id = $2)",
		optionID, pollID,
	).Scan(&exists)
	if err != nil {
		return fmt.Errorf("check option: %w", err)
	}
	if !exists {
		return ErrOptionNotFound
	}

	// Insert vote — UNIQUE(poll_id, voter_ip) prevents duplicates
	_, err = tx.Exec(ctx,
		"INSERT INTO votes (poll_id, option_id, voter_ip) VALUES ($1, $2, $3)",
		pollID, optionID, voterIP,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAlreadyVoted
		}
		return fmt.Errorf("insert vote: %w", err)
	}

	// Atomic increment
	_, err = tx.Exec(ctx,
		"UPDATE options SET vote_count = vote_count + 1 WHERE id = $1",
		optionID,
	)
	if err != nil {
		return fmt.Errorf("update vote count: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

func (r *PollRepo) GetResults(ctx context.Context, s string) (*model.ResultsResponse, error) {
	var pollID int64
	resp := &model.ResultsResponse{Slug: s}

	err := r.pool.QueryRow(ctx,
		"SELECT id, question FROM polls WHERE slug = $1", s,
	).Scan(&pollID, &resp.Question)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPollNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query poll: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		"SELECT id, text, vote_count, position FROM options WHERE poll_id = $1 ORDER BY position",
		pollID,
	)
	if err != nil {
		return nil, fmt.Errorf("query options: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var o model.OptionResultResponse
		if err := rows.Scan(&o.ID, &o.Text, &o.VoteCount, &o.Position); err != nil {
			return nil, fmt.Errorf("scan option: %w", err)
		}
		resp.TotalVotes += o.VoteCount
		resp.Options = append(resp.Options, o)
	}

	return resp, nil
}
