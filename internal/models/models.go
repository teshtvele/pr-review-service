package models

import "time"

// User представляет участника команды
type User struct {
	UserID   string `json:"user_id" db:"user_id"`
	Username string `json:"username" db:"username"`
	TeamName string `json:"team_name" db:"team_name"`
	IsActive bool   `json:"is_active" db:"is_active"`
}

// Team представляет группу пользователей
type Team struct {
	TeamName string     `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

// TeamMember представляет пользователя в контексте команды
type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

// PullRequest представляет PR с ревьюерами
type PullRequest struct {
	PullRequestID     string     `json:"pull_request_id" db:"pull_request_id"`
	PullRequestName   string     `json:"pull_request_name" db:"pull_request_name"`
	AuthorID          string     `json:"author_id" db:"author_id"`
	Status            string     `json:"status" db:"status"`
	AssignedReviewers []string   `json:"assigned_reviewers" db:"assigned_reviewers"`
	CreatedAt         *time.Time `json:"createdAt,omitempty" db:"created_at"`
	MergedAt          *time.Time `json:"mergedAt,omitempty" db:"merged_at"`
}

// PullRequestShort представляет упрощенное представление PR
type PullRequestShort struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
	Status          string `json:"status"`
}

// ErrorResponse представляет ответ API с ошибкой
type ErrorResponse struct {
	Error ErrorDetails `json:"error"`
}

// ErrorDetails содержит код ошибки и сообщение
type ErrorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Константы статуса
const (
	StatusOpen   = "OPEN"
	StatusMerged = "MERGED"
)

// Коды ошибок
const (
	ErrorTeamExists  = "TEAM_EXISTS"
	ErrorPRExists    = "PR_EXISTS"
	ErrorPRMerged    = "PR_MERGED"
	ErrorNotAssigned = "NOT_ASSIGNED"
	ErrorNoCandidate = "NO_CANDIDATE"
	ErrorNotFound    = "NOT_FOUND"
)
