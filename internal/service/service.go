package service

import (
	"avito-task/internal/models"
	"avito-task/internal/repository"
	"errors"
	"fmt"
	"math/rand"
)

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

// Операции с командами
func (s *Service) CreateTeam(req *models.CreateTeamRequest) (*models.TeamResponse, error) {
	if req.TeamName == "" {
		return nil, errors.New("team name is required")
	}

	// Проверка существования команды
	exists, err := s.repo.TeamExists(req.TeamName)
	if err != nil {
		return nil, fmt.Errorf("failed to check team existence: %w", err)
	}
	if exists {
		return nil, &ServiceError{Code: "TEAM_EXISTS", Message: "team_name already exists"}
	}

	// Генерация ID команды (используем имя команды как ID для простоты)
	teamID := req.TeamName

	// Создание команды
	if err := s.repo.CreateTeam(teamID, req.TeamName); err != nil {
		return nil, fmt.Errorf("failed to create team: %w", err)
	}

	// Создание/обновление пользователей и добавление их в команду
	for _, member := range req.Members {
		if err := s.repo.CreateOrUpdateUser(member.UserID, member.Username, member.IsActive); err != nil {
			return nil, fmt.Errorf("failed to create/update user %s: %w", member.UserID, err)
		}
		if err := s.repo.AddUserToTeam(teamID, member.UserID); err != nil {
			return nil, fmt.Errorf("failed to add user to team: %w", err)
		}
	}

	// Получение команды с участниками
	team, err := s.repo.GetTeamByName(req.TeamName)
	if err != nil {
		return nil, err
	}

	members, err := s.repo.GetTeamMembers(team.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get team members: %w", err)
	}

	return &models.TeamResponse{
		Team: models.Team{
			TeamName: req.TeamName,
			Members:  members,
		},
	}, nil
}

func (s *Service) GetTeam(teamName string) (*models.Team, error) {
	team, err := s.repo.GetTeamByName(teamName)
	if err != nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "team not found"}
	}

	members, err := s.repo.GetTeamMembers(team.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get team members: %w", err)
	}

	return &models.Team{
		TeamName: team.Name,
		Members:  members,
	}, nil
}

// Операции с пользователями
func (s *Service) SetUserActive(req *models.SetUserActiveRequest) error {
	err := s.repo.UpdateUserActive(req.UserID, req.IsActive)
	if err != nil {
		if err.Error() == "user not found" {
			return &ServiceError{Code: "NOT_FOUND", Message: "user not found"}
		}
		return err
	}
	return nil
}

// Операции с Pull Request'ами
func (s *Service) CreatePR(req *models.CreatePRRequest) (*models.PRResponse, error) {
	if req.PullRequestID == "" {
		return nil, errors.New("pull_request_id is required")
	}
	if req.PullRequestName == "" {
		return nil, errors.New("pull_request_name is required")
	}
	if req.AuthorID == "" {
		return nil, errors.New("author_id is required")
	}

	// Проверка существования PR
	exists, err := s.repo.PRExists(req.PullRequestID)
	if err != nil {
		return nil, fmt.Errorf("failed to check PR existence: %w", err)
	}
	if exists {
		return nil, &ServiceError{Code: "PR_EXISTS", Message: "PR id already exists"}
	}

	// Проверка существования автора и его активности
	author, err := s.repo.GetUser(req.AuthorID)
	if err != nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "author not found"}
	}

	if !author.IsActive {
		return nil, errors.New("author must be active")
	}

	// Создание PR
	_, err = s.repo.CreatePR(req.PullRequestID, req.PullRequestName, req.AuthorID)
	if err != nil {
		return nil, fmt.Errorf("failed to create PR: %w", err)
	}

	// Получение команд автора
	teams, err := s.repo.GetUserTeams(req.AuthorID)
	if err != nil {
		return nil, fmt.Errorf("failed to get author teams: %w", err)
	}

	// Назначение ревьюеров из команд автора
	var allCandidates []models.TeamMember
	for _, team := range teams {
		members, err := s.repo.GetActiveTeamMembers(team.ID, req.AuthorID)
		if err != nil {
			return nil, fmt.Errorf("failed to get team members: %w", err)
		}
		allCandidates = append(allCandidates, members...)
	}

	// Удаление дубликатов
	candidateMap := make(map[string]models.TeamMember)
	for _, candidate := range allCandidates {
		candidateMap[candidate.UserID] = candidate
	}

	var uniqueCandidates []models.TeamMember
	for _, candidate := range candidateMap {
		uniqueCandidates = append(uniqueCandidates, candidate)
	}

	// Назначение до 2 ревьюеров
	maxReviewers := 2
	if len(uniqueCandidates) < maxReviewers {
		maxReviewers = len(uniqueCandidates)
	}

	// Перемешивание и выбор
	rand.Shuffle(len(uniqueCandidates), func(i, j int) {
		uniqueCandidates[i], uniqueCandidates[j] = uniqueCandidates[j], uniqueCandidates[i]
	})

	var assignedReviewers []string
	for i := 0; i < maxReviewers; i++ {
		if err := s.repo.AddPRReviewer(req.PullRequestID, uniqueCandidates[i].UserID); err != nil {
			return nil, fmt.Errorf("failed to assign reviewer: %w", err)
		}
		assignedReviewers = append(assignedReviewers, uniqueCandidates[i].UserID)
	}

	// Получение созданного PR с ревьюерами
	return s.getPRResponse(req.PullRequestID)
}

func (s *Service) MergePR(req *models.MergePRRequest) (*models.PRResponse, error) {
	pr, err := s.repo.GetPR(req.PullRequestID)
	if err != nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "PR not found"}
	}

	// Идемпотентность: если уже смержен, возвращаем текущее состояние
	if pr.Status == models.StatusMerged {
		return s.getPRResponse(req.PullRequestID)
	}

	// Валидация статуса перед обновлением
	if pr.Status != models.StatusOpen {
		return nil, fmt.Errorf("invalid PR status for merge: %s", pr.Status)
	}

	// Слияние PR
	if err := s.repo.UpdatePRStatus(req.PullRequestID, models.StatusMerged); err != nil {
		return nil, fmt.Errorf("failed to merge PR: %w", err)
	}

	return s.getPRResponse(req.PullRequestID)
}

func (s *Service) ReassignReviewer(req *models.ReassignReviewerRequest) (*models.ReassignResponse, error) {
	// Получение PR
	pr, err := s.repo.GetPR(req.PullRequestID)
	if err != nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "PR not found"}
	}

	// Проверка, смержен ли PR
	if pr.Status == models.StatusMerged {
		return nil, &ServiceError{Code: "PR_MERGED", Message: "cannot reassign on merged PR"}
	}

	// Получение текущих ревьюеров
	reviewers, err := s.repo.GetPRReviewers(req.PullRequestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR reviewers: %w", err)
	}

	// Проверка, что старый ревьюер назначен
	found := false
	for _, reviewerID := range reviewers {
		if reviewerID == req.OldUserID {
			found = true
			break
		}
	}
	if !found {
		return nil, &ServiceError{Code: "NOT_ASSIGNED", Message: "reviewer is not assigned to this PR"}
	}

	// Получение команд старого ревьюера
	teams, err := s.repo.GetUserTeams(req.OldUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviewer teams: %w", err)
	}

	if len(teams) == 0 {
		return nil, &ServiceError{Code: "NO_CANDIDATE", Message: "old reviewer has no teams"}
	}

	// Получение активных участников из первой команды старого ревьюера
	teamID := teams[0].ID
	activeMembers, err := s.repo.GetActiveTeamMembers(teamID, pr.AuthorID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active team members: %w", err)
	}

	// Фильтрация уже назначенных ревьюеров и старого ревьюера
	assignedSet := make(map[string]bool)
	for _, rID := range reviewers {
		assignedSet[rID] = true
	}

	var candidates []models.TeamMember
	for _, member := range activeMembers {
		if !assignedSet[member.UserID] && member.UserID != req.OldUserID {
			candidates = append(candidates, member)
		}
	}

	if len(candidates) == 0 {
		return nil, &ServiceError{Code: "NO_CANDIDATE", Message: "no active replacement candidate in team"}
	}

	// Выбор случайного кандидата
	newReviewer := candidates[rand.Intn(len(candidates))]

	// Удаление старого ревьюера
	if err := s.repo.RemovePRReviewer(req.PullRequestID, req.OldUserID); err != nil {
		return nil, fmt.Errorf("failed to remove old reviewer: %w", err)
	}

	// Добавление нового ревьюера
	if err := s.repo.AddPRReviewer(req.PullRequestID, newReviewer.UserID); err != nil {
		return nil, fmt.Errorf("failed to add new reviewer: %w", err)
	}

	// Получение обновленного PR
	prResponse, err := s.getPRResponse(req.PullRequestID)
	if err != nil {
		return nil, err
	}

	return &models.ReassignResponse{
		PR:         prResponse.PR,
		ReplacedBy: newReviewer.UserID,
	}, nil
}

func (s *Service) GetReview(userID string) (*models.GetReviewResponse, error) {
	// Проверка существования пользователя
	_, err := s.repo.GetUser(userID)
	if err != nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "user not found"}
	}

	// Получение PR, где пользователь является ревьюером
	prs, err := s.repo.GetPRsByReviewer(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PRs by reviewer: %w", err)
	}

	// Преобразование в PullRequestShort
	var prShorts []models.PullRequestShort
	for _, pr := range prs {
		prShorts = append(prShorts, models.PullRequestShort{
			PullRequestID:   pr.ID,
			PullRequestName: pr.Title,
			AuthorID:        pr.AuthorID,
			Status:          pr.Status,
		})
	}

	return &models.GetReviewResponse{
		UserID:       userID,
		PullRequests: prShorts,
	}, nil
}

// Вспомогательные методы
func (s *Service) getPRResponse(prID string) (*models.PRResponse, error) {
	pr, err := s.repo.GetPR(prID)
	if err != nil {
		return nil, err
	}

	reviewers, err := s.repo.GetPRReviewers(prID)
	if err != nil {
		return nil, err
	}

	// Получение merged_at из PR (уже загружено в GetPR)
	mergedAt := pr.MergedAt

	return &models.PRResponse{
		PR: models.PullRequest{
			PullRequestID:     pr.ID,
			PullRequestName:   pr.Title,
			AuthorID:          pr.AuthorID,
			Status:            pr.Status,
			AssignedReviewers: reviewers,
			CreatedAt:         &pr.CreatedAt,
			MergedAt:          mergedAt,
		},
	}, nil
}

// ServiceError для ответов API с ошибками
type ServiceError struct {
	Code    string
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}
