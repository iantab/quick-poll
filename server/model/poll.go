package model

import "time"

type Poll struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Question  string    `json:"question"`
	CreatedAt time.Time `json:"created_at"`
}

type Option struct {
	ID        int64  `json:"id"`
	PollID    int64  `json:"poll_id"`
	Text      string `json:"text"`
	VoteCount int64  `json:"vote_count"`
	Position  int16  `json:"position"`
}

// Request types

type CreatePollRequest struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

type CastVoteRequest struct {
	OptionID int64 `json:"option_id"`
}

// Response types

type PollResponse struct {
	Slug      string           `json:"slug"`
	Question  string           `json:"question"`
	Options   []OptionResponse `json:"options"`
	CreatedAt time.Time        `json:"created_at"`
}

type OptionResponse struct {
	ID       int64  `json:"id"`
	Text     string `json:"text"`
	Position int16  `json:"position"`
}

type ResultsResponse struct {
	Slug       string                 `json:"slug"`
	Question   string                 `json:"question"`
	Options    []OptionResultResponse `json:"options"`
	TotalVotes int64                  `json:"total_votes"`
}

type OptionResultResponse struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	VoteCount int64  `json:"vote_count"`
	Position  int16  `json:"position"`
}
