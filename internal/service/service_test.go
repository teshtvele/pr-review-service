package service

import (
	"fmt"
	"testing"
	"pr-review-service/internal/models"
)

// RepositoryInterface определяет, что сервис ожидает от репозитория
type RepositoryInterface interface {
	CreateTeam(team *models.Team) error
	GetTeam(teamName string) (*models.Team, error)
	SetUserActive(userID string, isActive bool) (*models.User, error)
	CreatePullRequest(prID, prName, authorID string) (*models.PullRequest, error)
	MergePullRequest(prID string) (*models.PullRequest, error)
	ReassignReviewer(prID, oldUserID string) (*models.PullRequest, string, error)
	GetUserReviews(userID string) ([]models.PullRequestShort, error)
	GetStatistics() (map[string]interface{}, error)
}

// Обновление структуры Service для использования интерфейса
type TestService struct {
	repo RepositoryInterface
}

func NewTestService(repo RepositoryInterface) *TestService {
	return &TestService{repo: repo}
}

// Копирование методов сервиса для тестирования
func (s *TestService) CreateTeam(team *models.Team) (*models.Team, error) {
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

func (s *TestService) CreatePullRequest(prID, prName, authorID string) (*models.PullRequest, error) {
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

func (s *TestService) ReassignReviewer(prID, oldUserID string) (*models.PullRequest, string, error) {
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

// MockRepository реализует RepositoryInterface для тестирования
type MockRepository struct {
	teams map[string]*models.Team
	users map[string]*models.User
	prs   map[string]*models.PullRequest
}

func NewMockRepository() *MockRepository {
	return &MockRepository{
		teams: make(map[string]*models.Team),
		users: make(map[string]*models.User),
		prs:   make(map[string]*models.PullRequest),
	}
}

func (m *MockRepository) CreateTeam(team *models.Team) error {
	if _, exists := m.teams[team.TeamName]; exists {
		return fmt.Errorf("team already exists")
	}
	
	m.teams[team.TeamName] = team
	
	// Создание пользователей
	for _, member := range team.Members {
		m.users[member.UserID] = &models.User{
			UserID:   member.UserID,
			Username: member.Username,
			TeamName: team.TeamName,
			IsActive: member.IsActive,
		}
	}
	
	return nil
}

func (m *MockRepository) GetTeam(teamName string) (*models.Team, error) {
	team, exists := m.teams[teamName]
	if !exists {
		return nil, fmt.Errorf("team not found")
	}
	return team, nil
}

func (m *MockRepository) SetUserActive(userID string, isActive bool) (*models.User, error) {
	user, exists := m.users[userID]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}
	
	user.IsActive = isActive
	return user, nil
}

func (m *MockRepository) CreatePullRequest(prID, prName, authorID string) (*models.PullRequest, error) {
	if _, exists := m.prs[prID]; exists {
		return nil, fmt.Errorf("PR already exists")
	}
	
	author, exists := m.users[authorID]
	if !exists {
		return nil, fmt.Errorf("author not found")
	}
	
	// Поиск активных участников команды (исключая автора)
	var reviewers []string
	for _, user := range m.users {
		if user.TeamName == author.TeamName && user.IsActive && user.UserID != authorID {
			reviewers = append(reviewers, user.UserID)
			if len(reviewers) >= 2 {
				break
			}
		}
	}
	
	pr := &models.PullRequest{
		PullRequestID:     prID,
		PullRequestName:   prName,
		AuthorID:          authorID,
		Status:            models.StatusOpen,
		AssignedReviewers: reviewers,
	}
	
	m.prs[prID] = pr
	return pr, nil
}

func (m *MockRepository) MergePullRequest(prID string) (*models.PullRequest, error) {
	pr, exists := m.prs[prID]
	if !exists {
		return nil, fmt.Errorf("PR not found")
	}
	
	pr.Status = models.StatusMerged
	return pr, nil
}

func (m *MockRepository) ReassignReviewer(prID, oldUserID string) (*models.PullRequest, string, error) {
	pr, exists := m.prs[prID]
	if !exists {
		return nil, "", fmt.Errorf("PR not found")
	}
	
	if pr.Status == models.StatusMerged {
		return nil, "", fmt.Errorf("cannot reassign on merged PR")
	}
	
	// Проверка, назначен ли пользователь
	assigned := false
	for _, reviewerID := range pr.AssignedReviewers {
		if reviewerID == oldUserID {
			assigned = true
			break
		}
	}
	
	if !assigned {
		return nil, "", fmt.Errorf("reviewer is not assigned to this PR")
	}
	
	// Замена на первого доступного пользователя из той же команды
	oldUser := m.users[oldUserID]
	for userID, user := range m.users {
		if user.TeamName == oldUser.TeamName && user.IsActive && userID != oldUserID {
			// Замена ревьюера
			for i, reviewerID := range pr.AssignedReviewers {
				if reviewerID == oldUserID {
					pr.AssignedReviewers[i] = userID
					break
				}
			}
			return pr, userID, nil
		}
	}
	
	return nil, "", fmt.Errorf("no active replacement candidate in team")
}

func (m *MockRepository) GetUserReviews(userID string) ([]models.PullRequestShort, error) {
	var reviews []models.PullRequestShort
	
	for _, pr := range m.prs {
		for _, reviewerID := range pr.AssignedReviewers {
			if reviewerID == userID {
				reviews = append(reviews, models.PullRequestShort{
					PullRequestID:   pr.PullRequestID,
					PullRequestName: pr.PullRequestName,
					AuthorID:        pr.AuthorID,
					Status:          pr.Status,
				})
				break
			}
		}
	}
	
	return reviews, nil
}

func (m *MockRepository) GetStatistics() (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	stats["total_users"] = len(m.users)
	stats["total_teams"] = len(m.teams)
	stats["total_prs"] = len(m.prs)
	return stats, nil
}

func TestCreateTeam(t *testing.T) {
	repo := NewMockRepository()
	service := NewTestService(repo)
	
	team := &models.Team{
		TeamName: "backend",
		Members: []models.TeamMember{
			{UserID: "u1", Username: "Alice", IsActive: true},
			{UserID: "u2", Username: "Bob", IsActive: true},
		},
	}
	
	result, err := service.CreateTeam(team)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if result.TeamName != "backend" {
		t.Errorf("Expected team name 'backend', got %s", result.TeamName)
	}
	
	// Тест дубликата команды
	_, err = service.CreateTeam(team)
	if err == nil {
		t.Fatal("Expected error for duplicate team")
	}
}

func TestCreatePullRequest(t *testing.T) {
	repo := NewMockRepository()
	service := NewTestService(repo)
	
	// Setup team
	team := &models.Team{
		TeamName: "backend",
		Members: []models.TeamMember{
			{UserID: "u1", Username: "Alice", IsActive: true},
			{UserID: "u2", Username: "Bob", IsActive: true},
			{UserID: "u3", Username: "Charlie", IsActive: true},
		},
	}
	service.CreateTeam(team)
	
	// Create PR
	pr, err := service.CreatePullRequest("pr-1", "Test PR", "u1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if pr.Status != models.StatusOpen {
		t.Errorf("Expected status OPEN, got %s", pr.Status)
	}
	
	if len(pr.AssignedReviewers) == 0 {
		t.Error("Expected at least one reviewer to be assigned")
	}
	
	// Проверка, что автор не назначен ревьюером
	for _, reviewerID := range pr.AssignedReviewers {
		if reviewerID == "u1" {
			t.Error("Author should not be assigned as reviewer")
		}
	}
}

func TestReassignReviewer(t *testing.T) {
	repo := NewMockRepository()
	service := NewTestService(repo)
	
	// Setup team
	team := &models.Team{
		TeamName: "backend",
		Members: []models.TeamMember{
			{UserID: "u1", Username: "Alice", IsActive: true},
			{UserID: "u2", Username: "Bob", IsActive: true},
			{UserID: "u3", Username: "Charlie", IsActive: true},
		},
	}
	service.CreateTeam(team)
	
	// Create PR
	pr, _ := service.CreatePullRequest("pr-1", "Test PR", "u1")
	
	if len(pr.AssignedReviewers) == 0 {
		t.Fatal("Need at least one reviewer for reassignment test")
	}
	
	oldReviewer := pr.AssignedReviewers[0]
	
	// Переназначение ревьюера
	updatedPR, newReviewer, err := service.ReassignReviewer("pr-1", oldReviewer)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if newReviewer == oldReviewer {
		t.Error("New reviewer should be different from old reviewer")
	}
	
	// Проверка, что старый ревьюер больше не назначен
	for _, reviewerID := range updatedPR.AssignedReviewers {
		if reviewerID == oldReviewer {
			t.Error("Old reviewer should no longer be assigned")
		}
	}
}
