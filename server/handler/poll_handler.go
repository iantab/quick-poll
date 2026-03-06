package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"

	"quick-poll/model"
	"quick-poll/repo"
)

type PollHandler struct {
	repo *repo.PollRepo
}

func NewPollHandler(r *repo.PollRepo) *PollHandler {
	return &PollHandler{repo: r}
}

func (h *PollHandler) CreatePoll(w http.ResponseWriter, r *http.Request) {
	var req model.CreatePollRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	if req.Question == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "question is required"})
		return
	}
	if len(req.Options) < 2 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "at least 2 options required"})
		return
	}
	if len(req.Options) > 20 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "max 20 options allowed"})
		return
	}
	for _, o := range req.Options {
		if o == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "options cannot be empty"})
			return
		}
	}

	poll, err := h.repo.CreatePoll(r.Context(), req.Question, req.Options)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create poll"})
		return
	}

	writeJSON(w, http.StatusCreated, poll)
}

func (h *PollHandler) GetPoll(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	poll, err := h.repo.GetBySlug(r.Context(), slug)
	if errors.Is(err, repo.ErrPollNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "poll not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get poll"})
		return
	}

	writeJSON(w, http.StatusOK, poll)
}

func (h *PollHandler) CastVote(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	var req model.CastVoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if req.OptionID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "option_id is required"})
		return
	}

	voterIP := extractIP(r)

	err := h.repo.CastVote(r.Context(), slug, req.OptionID, voterIP)
	if errors.Is(err, repo.ErrPollNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "poll not found"})
		return
	}
	if errors.Is(err, repo.ErrOptionNotFound) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "option not found for this poll"})
		return
	}
	if errors.Is(err, repo.ErrAlreadyVoted) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "already voted on this poll"})
		return
	}
	if err != nil {
		log.Printf("cast vote error: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to cast vote"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "vote recorded"})
}

func (h *PollHandler) GetResults(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	results, err := h.repo.GetResults(r.Context(), slug)
	if errors.Is(err, repo.ErrPollNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "poll not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get results"})
		return
	}

	writeJSON(w, http.StatusOK, results)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func extractIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		for i, c := range xff {
			if c == ',' {
				return xff[:i]
			}
		}
		return xff
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
