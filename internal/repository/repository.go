package repository

import (
	"avito-task/internal/models"
	"database/sql"
	"fmt"
	"time"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Операции с пользователями
func (r *Repository) CreateOrUpdateUser(userID, username string, isActive bool) error {
	query := `INSERT INTO users (id, username, is_active) VALUES ($1, $2, $3)
			  ON CONFLICT (id) DO UPDATE SET username = EXCLUDED.username, is_active = EXCLUDED.is_active`
	_, err := r.db.Exec(query, userID, username, isActive)
	if err != nil {
		return fmt.Errorf("failed to create/update user: %w", err)
	}
	return nil
}

func (r *Repository) GetUser(userID string) (*models.InternalUser, error) {
	user := &models.InternalUser{}
	query := `SELECT id, username, is_active FROM users WHERE id = $1`
	err := r.db.QueryRow(query, userID).Scan(&user.ID, &user.Username, &user.IsActive)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

func (r *Repository) UpdateUserActive(userID string, isActive bool) error {
	query := `UPDATE users SET is_active = $1 WHERE id = $2`
	result, err := r.db.Exec(query, isActive, userID)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

// Операции с командами
func (r *Repository) CreateTeam(teamID, teamName string) error {
	query := `INSERT INTO teams (id, name) VALUES ($1, $2)`
	_, err := r.db.Exec(query, teamID, teamName)
	if err != nil {
		return fmt.Errorf("failed to create team: %w", err)
	}
	return nil
}

func (r *Repository) GetTeamByName(teamName string) (*models.InternalTeam, error) {
	team := &models.InternalTeam{}
	query := `SELECT id, name FROM teams WHERE name = $1`
	err := r.db.QueryRow(query, teamName).Scan(&team.ID, &team.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("team not found")
		}
		return nil, fmt.Errorf("failed to get team: %w", err)
	}
	return team, nil
}

func (r *Repository) TeamExists(teamName string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM teams WHERE name = $1)`
	err := r.db.QueryRow(query, teamName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check team existence: %w", err)
	}
	return exists, nil
}

func (r *Repository) AddUserToTeam(teamID, userID string) error {
	query := `INSERT INTO team_members (team_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := r.db.Exec(query, teamID, userID)
	if err != nil {
		return fmt.Errorf("failed to add user to team: %w", err)
	}
	return nil
}

func (r *Repository) GetTeamMembers(teamID string) ([]models.TeamMember, error) {
	query := `SELECT u.id, u.username, u.is_active 
			  FROM users u 
			  INNER JOIN team_members tm ON u.id = tm.user_id 
			  WHERE tm.team_id = $1`
	
	rows, err := r.db.Query(query, teamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get team members: %w", err)
	}
	defer rows.Close()

	var members []models.TeamMember
	for rows.Next() {
		var member models.TeamMember
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}
		members = append(members, member)
	}

	return members, nil
}

func (r *Repository) GetActiveTeamMembers(teamID, excludeUserID string) ([]models.TeamMember, error) {
	query := `SELECT u.id, u.username, u.is_active 
			  FROM users u 
			  INNER JOIN team_members tm ON u.id = tm.user_id 
			  WHERE tm.team_id = $1 AND u.is_active = true AND u.id != $2`
	
	rows, err := r.db.Query(query, teamID, excludeUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active team members: %w", err)
	}
	defer rows.Close()

	var members []models.TeamMember
	for rows.Next() {
		var member models.TeamMember
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}
		members = append(members, member)
	}

	return members, nil
}

func (r *Repository) GetUserTeams(userID string) ([]models.InternalTeam, error) {
	query := `SELECT t.id, t.name 
			  FROM teams t 
			  INNER JOIN team_members tm ON t.id = tm.team_id 
			  WHERE tm.user_id = $1`
	
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user teams: %w", err)
	}
	defer rows.Close()

	var teams []models.InternalTeam
	for rows.Next() {
		var team models.InternalTeam
		if err := rows.Scan(&team.ID, &team.Name); err != nil {
			return nil, fmt.Errorf("failed to scan team: %w", err)
		}
		teams = append(teams, team)
	}

	return teams, nil
}

// Операции с Pull Request'ами
func (r *Repository) PRExists(prID string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM pull_requests WHERE id = $1)`
	err := r.db.QueryRow(query, prID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check PR existence: %w", err)
	}
	return exists, nil
}

func (r *Repository) CreatePR(prID, title, authorID string) (*models.InternalPR, error) {
	pr := &models.InternalPR{
		ID:        prID,
		Title:     title,
		AuthorID:  authorID,
		Status:    models.StatusOpen,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	query := `INSERT INTO pull_requests (id, title, author_id, status, created_at, updated_at) 
			  VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(query, pr.ID, pr.Title, pr.AuthorID, pr.Status, pr.CreatedAt, pr.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create PR: %w", err)
	}

	return pr, nil
}

func (r *Repository) GetPR(prID string) (*models.InternalPR, error) {
	pr := &models.InternalPR{}
	var statusStr string
	var mergedAt sql.NullTime
	query := `SELECT id, title, author_id, status, created_at, updated_at, merged_at 
			  FROM pull_requests WHERE id = $1`
	err := r.db.QueryRow(query, prID).Scan(&pr.ID, &pr.Title, &pr.AuthorID, &statusStr, 
		&pr.CreatedAt, &pr.UpdatedAt, &mergedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("PR not found")
		}
		return nil, fmt.Errorf("failed to get PR: %w", err)
	}

	// Валидация статуса из базы данных
	pr.Status = models.PullRequestStatus(statusStr)
	if pr.Status != models.StatusOpen && pr.Status != models.StatusMerged {
		return nil, fmt.Errorf("invalid PR status in database: %s", statusStr)
	}

	// Установка merged_at, если значение валидно
	if mergedAt.Valid {
		pr.MergedAt = &mergedAt.Time
	}

	return pr, nil
}

func (r *Repository) GetPRReviewers(prID string) ([]string, error) {
	query := `SELECT reviewer_id FROM pr_reviewers WHERE pr_id = $1`
	rows, err := r.db.Query(query, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR reviewers: %w", err)
	}
	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var reviewerID string
		if err := rows.Scan(&reviewerID); err != nil {
			return nil, fmt.Errorf("failed to scan reviewer: %w", err)
		}
		reviewers = append(reviewers, reviewerID)
	}

	return reviewers, nil
}

func (r *Repository) AddPRReviewer(prID, reviewerID string) error {
	query := `INSERT INTO pr_reviewers (pr_id, reviewer_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := r.db.Exec(query, prID, reviewerID)
	if err != nil {
		return fmt.Errorf("failed to add PR reviewer: %w", err)
	}
	return nil
}

func (r *Repository) RemovePRReviewer(prID, reviewerID string) error {
	query := `DELETE FROM pr_reviewers WHERE pr_id = $1 AND reviewer_id = $2`
	_, err := r.db.Exec(query, prID, reviewerID)
	if err != nil {
		return fmt.Errorf("failed to remove PR reviewer: %w", err)
	}
	return nil
}

func (r *Repository) UpdatePRStatus(prID string, status models.PullRequestStatus) error {
	// Валидация статуса перед обновлением
	if status != models.StatusOpen && status != models.StatusMerged {
		return fmt.Errorf("invalid PR status: %s", status)
	}

	var query string
	if status == models.StatusMerged {
		query = `UPDATE pull_requests SET status = $1, updated_at = NOW(), merged_at = NOW() WHERE id = $2`
	} else {
		query = `UPDATE pull_requests SET status = $1, updated_at = NOW() WHERE id = $2`
	}
	
	_, err := r.db.Exec(query, status, prID)
	if err != nil {
		return fmt.Errorf("failed to update PR status: %w", err)
	}
	return nil
}

func (r *Repository) GetPRsByReviewer(reviewerID string) ([]models.InternalPR, error) {
	query := `SELECT pr.id, pr.title, pr.author_id, pr.status, pr.created_at, pr.updated_at, pr.merged_at
			  FROM pull_requests pr 
			  INNER JOIN pr_reviewers prr ON pr.id = prr.pr_id 
			  WHERE prr.reviewer_id = $1 
			  ORDER BY pr.created_at DESC`
	
	rows, err := r.db.Query(query, reviewerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PRs by reviewer: %w", err)
	}
	defer rows.Close()

	var prs []models.InternalPR
	for rows.Next() {
		pr := models.InternalPR{}
		var statusStr string
		var mergedAt sql.NullTime
		if err := rows.Scan(&pr.ID, &pr.Title, &pr.AuthorID, &statusStr, 
			&pr.CreatedAt, &pr.UpdatedAt, &mergedAt); err != nil {
			return nil, fmt.Errorf("failed to scan PR: %w", err)
		}
		// Валидация статуса из базы данных
		pr.Status = models.PullRequestStatus(statusStr)
		if pr.Status != models.StatusOpen && pr.Status != models.StatusMerged {
			return nil, fmt.Errorf("invalid PR status in database: %s", statusStr)
		}
		// Установка merged_at, если значение валидно
		if mergedAt.Valid {
			pr.MergedAt = &mergedAt.Time
		}
		prs = append(prs, pr)
	}

	return prs, nil
}

