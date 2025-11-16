package models

import (
	"time"
)


type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

type Team struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

type User struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}

type PullRequestStatus string

const (
	StatusOpen   PullRequestStatus = "OPEN"
	StatusMerged PullRequestStatus = "MERGED"
)

type PullRequest struct {
	PullRequestID    string    `json:"pull_request_id"`
	PullRequestName  string    `json:"pull_request_name"`
	AuthorID         string    `json:"author_id"`
	Status           PullRequestStatus `json:"status"`
	AssignedReviewers []string `json:"assigned_reviewers"`
	CreatedAt        *time.Time `json:"createdAt,omitempty"`
	MergedAt         *time.Time `json:"mergedAt,omitempty"`
}

type PullRequestShort struct {
	PullRequestID   string    `json:"pull_request_id"`
	PullRequestName  string    `json:"pull_request_name"`
	AuthorID        string    `json:"author_id"`
	Status          PullRequestStatus `json:"status"`
}

// Модели запросов
type CreateTeamRequest struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

type SetUserActiveRequest struct {
	UserID   string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}

type CreatePRRequest struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
}

type MergePRRequest struct {
	PullRequestID string `json:"pull_request_id"`
}

type ReassignReviewerRequest struct {
	PullRequestID string `json:"pull_request_id"`
	OldUserID     string `json:"old_user_id"`
}

// Модели ответов
type TeamResponse struct {
	Team Team `json:"team"`
}

type PRResponse struct {
	PR PullRequest `json:"pr"`
}

type ReassignResponse struct {
	PR         PullRequest `json:"pr"`
	ReplacedBy string      `json:"replaced_by"`
}

type GetReviewResponse struct {
	UserID       string             `json:"user_id"`
	PullRequests []PullRequestShort `json:"pull_requests"`
}

// Ответ с ошибкой
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Внутренние модели (для базы данных)
type InternalUser struct {
	ID       string
	Username string
	IsActive bool
}

type InternalTeam struct {
	ID   string
	Name string
}

type InternalPR struct {
	ID        string
	Title     string
	AuthorID  string
	Status    PullRequestStatus
	CreatedAt time.Time
	UpdatedAt time.Time
	MergedAt  *time.Time
}
