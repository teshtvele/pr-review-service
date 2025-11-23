package repository

import (
	"database/sql"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"pr-review-service/internal/database"
	"pr-review-service/internal/models"

	_ "github.com/lib/pq"
)

// Repository обрабатывает операции с базой данных
type Repository struct {
	db *database.DB
}

// NewRepository создает новый экземпляр репозитория
func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

// CreateTeam создает новую команду с участниками
func (r *Repository) CreateTeam(team *models.Team) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Проверяем, существует ли команда уже
	var exists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", team.TeamName).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("team already exists")
	}

	// Создаем команду
	_, err = tx.Exec("INSERT INTO teams (team_name) VALUES ($1)", team.TeamName)
	if err != nil {
		return err
	}

	// Создаем/обновляем пользователей
	for _, member := range team.Members {
		_, err = tx.Exec(`
			INSERT INTO users (user_id, username, team_name, is_active) 
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id) DO UPDATE SET
				username = EXCLUDED.username,
				team_name = EXCLUDED.team_name,
				is_active = EXCLUDED.is_active,
				updated_at = CURRENT_TIMESTAMP`,
			member.UserID, member.Username, team.TeamName, member.IsActive)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetTeam получает команду с ее участниками
func (r *Repository) GetTeam(teamName string) (*models.Team, error) {
	rows, err := r.db.Query(`
		SELECT u.user_id, u.username, u.is_active 
		FROM users u 
		WHERE u.team_name = $1`, teamName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.TeamMember
	for rows.Next() {
		var member models.TeamMember
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	if len(members) == 0 {
		return nil, fmt.Errorf("team not found")
	}

	return &models.Team{
		TeamName: teamName,
		Members:  members,
	}, nil
}

// SetUserActive обновляет статус активности пользователя
func (r *Repository) SetUserActive(userID string, isActive bool) (*models.User, error) {
	var user models.User
	err := r.db.QueryRow(`
		UPDATE users SET is_active = $1, updated_at = CURRENT_TIMESTAMP 
		WHERE user_id = $2 
		RETURNING user_id, username, team_name, is_active`,
		isActive, userID).Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// CreatePullRequest создает новый PR и назначает ревьюеров
func (r *Repository) CreatePullRequest(prID, prName, authorID string) (*models.PullRequest, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Проверяем, существует ли PR уже
	var exists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pull_requests WHERE pull_request_id = $1)", prID).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("PR already exists")
	}

	// Получаем команду автора
	var authorTeam string
	err = tx.QueryRow("SELECT team_name FROM users WHERE user_id = $1", authorID).Scan(&authorTeam)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("author not found")
	}
	if err != nil {
		return nil, err
	}

	// Создаем PR
	var createdAt time.Time
	err = tx.QueryRow(`
		INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status, created_at) 
		VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP)
		RETURNING created_at`,
		prID, prName, authorID, models.StatusOpen).Scan(&createdAt)
	if err != nil {
		return nil, err
	}

	// Получаем активных участников команды (исключая автора)
	rows, err := tx.Query(`
		SELECT user_id FROM users 
		WHERE team_name = $1 AND is_active = true AND user_id != $2`,
		authorTeam, authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []string
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		candidates = append(candidates, userID)
	}

	// Случайно выбираем до 2 ревьюеров
	reviewers := selectRandomReviewers(candidates, 2)

	// Назначаем ревьюеров
	for _, reviewerID := range reviewers {
		_, err = tx.Exec(`
			INSERT INTO pr_reviewers (pull_request_id, user_id) 
			VALUES ($1, $2)`, prID, reviewerID)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &models.PullRequest{
		PullRequestID:     prID,
		PullRequestName:   prName,
		AuthorID:          authorID,
		Status:            models.StatusOpen,
		AssignedReviewers: reviewers,
		CreatedAt:         &createdAt,
	}, nil
}

// MergePullRequest помечает PR как слитый (идемпотентно)
func (r *Repository) MergePullRequest(prID string) (*models.PullRequest, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Получаем детали PR
	var pr models.PullRequest
	var mergedAt sql.NullTime
	err = tx.QueryRow(`
		SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
		FROM pull_requests WHERE pull_request_id = $1`, prID).Scan(
		&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &pr.CreatedAt, &mergedAt)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("PR not found")
	}
	if err != nil {
		return nil, err
	}

	// Если уже слит, возвращаем текущее состояние (идемпотентно)
	if pr.Status == models.StatusMerged {
		if mergedAt.Valid {
			pr.MergedAt = &mergedAt.Time
		}
	} else {
		// Обновляем на статус "слит"
		var newMergedAt time.Time
		err = tx.QueryRow(`
			UPDATE pull_requests 
			SET status = $1, merged_at = CURRENT_TIMESTAMP 
			WHERE pull_request_id = $2 
			RETURNING merged_at`,
			models.StatusMerged, prID).Scan(&newMergedAt)
		if err != nil {
			return nil, err
		}
		pr.Status = models.StatusMerged
		pr.MergedAt = &newMergedAt
	}

	// Получаем назначенных ревьюеров
	rows, err := tx.Query("SELECT user_id FROM pr_reviewers WHERE pull_request_id = $1", prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var reviewerID string
		if err := rows.Scan(&reviewerID); err != nil {
			return nil, err
		}
		reviewers = append(reviewers, reviewerID)
	}
	pr.AssignedReviewers = reviewers

	return &pr, tx.Commit()
}

// ReassignReviewer заменяет одного ревьювера другим из той же команды
func (r *Repository) ReassignReviewer(prID, oldUserID string) (*models.PullRequest, string, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback()

	// Проверяем, существует ли PR и не слит ли он
	var status string
	err = tx.QueryRow("SELECT status FROM pull_requests WHERE pull_request_id = $1", prID).Scan(&status)
	if err == sql.ErrNoRows {
		return nil, "", fmt.Errorf("PR not found")
	}
	if err != nil {
		return nil, "", err
	}

	if status == models.StatusMerged {
		return nil, "", fmt.Errorf("cannot reassign on merged PR")
	}

	// Проверяем, назначен ли пользователь как ревьювер
	var isAssigned bool
	err = tx.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM pr_reviewers WHERE pull_request_id = $1 AND user_id = $2)`,
		prID, oldUserID).Scan(&isAssigned)
	if err != nil {
		return nil, "", err
	}
	if !isAssigned {
		return nil, "", fmt.Errorf("reviewer is not assigned to this PR")
	}

	// Получаем команду старого ревьювера
	var oldReviewerTeam string
	err = tx.QueryRow("SELECT team_name FROM users WHERE user_id = $1", oldUserID).Scan(&oldReviewerTeam)
	if err != nil {
		return nil, "", err
	}

	// Получаем ID автора для исключения из кандидатов
	var authorID string
	err = tx.QueryRow("SELECT author_id FROM pull_requests WHERE pull_request_id = $1", prID).Scan(&authorID)
	if err != nil {
		return nil, "", err
	}

	// Получаем текущих ревьюеров для исключения из кандидатов
	rows, err := tx.Query("SELECT user_id FROM pr_reviewers WHERE pull_request_id = $1", prID)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var currentReviewers []string
	for rows.Next() {
		var reviewerID string
		if err := rows.Scan(&reviewerID); err != nil {
			return nil, "", err
		}
		currentReviewers = append(currentReviewers, reviewerID)
	}

	// Получаем кандидатов из той же команды (исключаем автора и текущих ревьюеров)
	excludeList := append(currentReviewers, authorID)
	placeholders := make([]string, len(excludeList))
	args := make([]interface{}, len(excludeList)+1)
	args[0] = oldReviewerTeam
	for i, id := range excludeList {
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args[i+1] = id
	}

	candidateRows, err := tx.Query(fmt.Sprintf(`
		SELECT user_id FROM users 
		WHERE team_name = $1 AND is_active = true AND user_id NOT IN (%s)`,
		strings.Join(placeholders, ",")), args...)
	if err != nil {
		return nil, "", err
	}
	defer candidateRows.Close()

	var candidates []string
	for candidateRows.Next() {
		var candidateID string
		if err := candidateRows.Scan(&candidateID); err != nil {
			return nil, "", err
		}
		candidates = append(candidates, candidateID)
	}

	if len(candidates) == 0 {
		return nil, "", fmt.Errorf("no active replacement candidate in team")
	}

	// Выбираем случайную замену
	newReviewerID := candidates[rand.Intn(len(candidates))]

	// Заменяем ревьювера
	_, err = tx.Exec(`
		UPDATE pr_reviewers SET user_id = $1 
		WHERE pull_request_id = $2 AND user_id = $3`,
		newReviewerID, prID, oldUserID)
	if err != nil {
		return nil, "", err
	}

	// Получаем обновленный PR
	pr, err := r.getPullRequestInTx(tx, prID)
	if err != nil {
		return nil, "", err
	}

	if err := tx.Commit(); err != nil {
		return nil, "", err
	}

	return pr, newReviewerID, nil
}

// GetUserReviews возвращает PR'ы, где пользователь назначен ревьювером
func (r *Repository) GetUserReviews(userID string) ([]models.PullRequestShort, error) {
	rows, err := r.db.Query(`
		SELECT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status
		FROM pull_requests pr
		JOIN pr_reviewers prr ON pr.pull_request_id = prr.pull_request_id
		WHERE prr.user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []models.PullRequestShort
	for rows.Next() {
		var pr models.PullRequestShort
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status); err != nil {
			return nil, err
		}
		prs = append(prs, pr)
	}

	return prs, nil
}

// Вспомогательная функция для получения деталей PR в рамках транзакции
func (r *Repository) getPullRequestInTx(tx *sql.Tx, prID string) (*models.PullRequest, error) {
	var pr models.PullRequest
	var mergedAt sql.NullTime
	err := tx.QueryRow(`
		SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
		FROM pull_requests WHERE pull_request_id = $1`, prID).Scan(
		&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &pr.CreatedAt, &mergedAt)
	if err != nil {
		return nil, err
	}

	if mergedAt.Valid {
		pr.MergedAt = &mergedAt.Time
	}

	// Получаем ревьюеров
	rows, err := tx.Query("SELECT user_id FROM pr_reviewers WHERE pull_request_id = $1", prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var reviewerID string
		if err := rows.Scan(&reviewerID); err != nil {
			return nil, err
		}
		reviewers = append(reviewers, reviewerID)
	}
	pr.AssignedReviewers = reviewers

	return &pr, nil
}

// Вспомогательная функция для случайного выбора ревьюеров
func selectRandomReviewers(candidates []string, maxCount int) []string {
	if len(candidates) == 0 {
		return []string{}
	}

	count := maxCount
	if len(candidates) < count {
		count = len(candidates)
	}

	// Перемешиваем кандидатов
	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	return candidates[:count]
}

// GetStatistics возвращает статистику назначений
func (r *Repository) GetStatistics() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Получаем общие счетчики
	var totalUsers, totalTeams, totalPRs int
	err := r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow("SELECT COUNT(*) FROM teams").Scan(&totalTeams)
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow("SELECT COUNT(*) FROM pull_requests").Scan(&totalPRs)
	if err != nil {
		return nil, err
	}

	stats["total_users"] = totalUsers
	stats["total_teams"] = totalTeams
	stats["total_prs"] = totalPRs

	// Получаем распределение PR по статусам
	statusRows, err := r.db.Query("SELECT status, COUNT(*) FROM pull_requests GROUP BY status")
	if err != nil {
		return nil, err
	}
	defer statusRows.Close()

	prByStatus := make(map[string]int)
	for statusRows.Next() {
		var status string
		var count int
		if err := statusRows.Scan(&status, &count); err != nil {
			return nil, err
		}
		prByStatus[status] = count
	}
	stats["prs_by_status"] = prByStatus

	// Получаем назначения по пользователям
	assignmentRows, err := r.db.Query(`
		SELECT u.username, COUNT(pr.user_id) as assignment_count
		FROM users u
		LEFT JOIN pr_reviewers pr ON u.user_id = pr.user_id
		GROUP BY u.user_id, u.username
		ORDER BY assignment_count DESC`)
	if err != nil {
		return nil, err
	}
	defer assignmentRows.Close()

	assignmentsByUser := make(map[string]int)
	for assignmentRows.Next() {
		var username string
		var count int
		if err := assignmentRows.Scan(&username, &count); err != nil {
			return nil, err
		}
		assignmentsByUser[username] = count
	}
	stats["assignments_by_user"] = assignmentsByUser

	// Получаем активных против неактивных пользователей
	var activeUsers, inactiveUsers int
	err = r.db.QueryRow("SELECT COUNT(*) FROM users WHERE is_active = true").Scan(&activeUsers)
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow("SELECT COUNT(*) FROM users WHERE is_active = false").Scan(&inactiveUsers)
	if err != nil {
		return nil, err
	}

	stats["active_users"] = activeUsers
	stats["inactive_users"] = inactiveUsers

	return stats, nil
}
