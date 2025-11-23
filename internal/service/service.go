package service

import (
	"fmt"
	"pr-review-service/internal/models"
	"pr-review-service/internal/repository"
)

// Service обрабатывает бизнес-логику
type Service struct {
	repo *repository.Repository
}

// NewService создает новый экземпляр сервиса
func NewService(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

// CreateTeam создает новую команду с валидацией
func (s *Service) CreateTeam(team *models.Team) (*models.Team, error) {
	if team.TeamName == "" {
		return nil, fmt.Errorf("team name is required")
	}

	err := s.repo.CreateTeam(team)
	if err != nil {
		if err.Error() == "team already exists" {
			return nil, &ServiceError{Code: models.ErrorTeamExists, Message: "team_name already exists"}
		}
		return nil, err
	}

	return team, nil
}

// GetTeam получает команду по имени
func (s *Service) GetTeam(teamName string) (*models.Team, error) {
	team, err := s.repo.GetTeam(teamName)
	if err != nil {
		if err.Error() == "team not found" {
			return nil, &ServiceError{Code: models.ErrorNotFound, Message: "team not found"}
		}
		return nil, err
	}
	return team, nil
}

// SetUserActive обновляет статус активности пользователя
func (s *Service) SetUserActive(userID string, isActive bool) (*models.User, error) {
	user, err := s.repo.SetUserActive(userID, isActive)
	if err != nil {
		if err.Error() == "user not found" {
			return nil, &ServiceError{Code: models.ErrorNotFound, Message: "user not found"}
		}
		return nil, err
	}
	return user, nil
}

// CreatePullRequest создает новый PR и назначает ревьюеров
func (s *Service) CreatePullRequest(prID, prName, authorID string) (*models.PullRequest, error) {
	if prID == "" || prName == "" || authorID == "" {
		return nil, fmt.Errorf("pull request ID, name, and author ID are required")
	}

	pr, err := s.repo.CreatePullRequest(prID, prName, authorID)
	if err != nil {
		if err.Error() == "PR already exists" {
			return nil, &ServiceError{Code: models.ErrorPRExists, Message: "PR id already exists"}
		}
		if err.Error() == "author not found" {
			return nil, &ServiceError{Code: models.ErrorNotFound, Message: "author not found"}
		}
		return nil, err
	}

	return pr, nil
}

// MergePullRequest помечает PR как слитый
func (s *Service) MergePullRequest(prID string) (*models.PullRequest, error) {
	pr, err := s.repo.MergePullRequest(prID)
	if err != nil {
		if err.Error() == "PR not found" {
			return nil, &ServiceError{Code: models.ErrorNotFound, Message: "PR not found"}
		}
		return nil, err
	}
	return pr, nil
}

// ReassignReviewer заменяет одного ревьюера другим
func (s *Service) ReassignReviewer(prID, oldUserID string) (*models.PullRequest, string, error) {
	pr, newReviewerID, err := s.repo.ReassignReviewer(prID, oldUserID)
	if err != nil {
		if err.Error() == "PR not found" {
			return nil, "", &ServiceError{Code: models.ErrorNotFound, Message: "PR not found"}
		}
		if err.Error() == "cannot reassign on merged PR" {
			return nil, "", &ServiceError{Code: models.ErrorPRMerged, Message: "cannot reassign on merged PR"}
		}
		if err.Error() == "reviewer is not assigned to this PR" {
			return nil, "", &ServiceError{Code: models.ErrorNotAssigned, Message: "reviewer is not assigned to this PR"}
		}
		if err.Error() == "no active replacement candidate in team" {
			return nil, "", &ServiceError{Code: models.ErrorNoCandidate, Message: "no active replacement candidate in team"}
		}
		return nil, "", err
	}
	return pr, newReviewerID, nil
}

// GetUserReviews возвращает PR, где пользователь назначен ревьюером
func (s *Service) GetUserReviews(userID string) ([]models.PullRequestShort, error) {
	prs, err := s.repo.GetUserReviews(userID)
	if err != nil {
		return nil, err
	}
	return prs, nil
}

// GetStatistics возвращает статистику назначений и использования
func (s *Service) GetStatistics() (map[string]interface{}, error) {
	return s.repo.GetStatistics()
}

// ServiceError представляет ошибку уровня сервиса с конкретным кодом
type ServiceError struct {
	Code    string
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}
