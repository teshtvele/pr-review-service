package handlers

import (
	"net/http"
	"pr-review-service/internal/models"
	"pr-review-service/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler обрабатывает HTTP запросы
type Handler struct {
	service *service.Service
	logger  *zap.Logger
}

// NewHandler создает новый экземпляр обработчика
func NewHandler(service *service.Service, logger *zap.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

// CreateTeam обрабатывает POST /team/add
func (h *Handler) CreateTeam(c *gin.Context) {
	var team models.Team
	if err := c.ShouldBindJSON(&team); err != nil {
		h.logger.Error("Failed to bind team data", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INVALID_REQUEST", Message: err.Error()},
		})
		return
	}

	result, err := h.service.CreateTeam(&team)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			status := http.StatusBadRequest
			if serviceErr.Code == models.ErrorTeamExists {
				status = http.StatusBadRequest
			}
			c.JSON(status, models.ErrorResponse{
				Error: models.ErrorDetails{Code: serviceErr.Code, Message: serviceErr.Message},
			})
			return
		}
		h.logger.Error("Failed to create team", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INTERNAL_ERROR", Message: "Internal server error"},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"team": result})
}

// GetTeam обрабатывает GET /team/get
func (h *Handler) GetTeam(c *gin.Context) {
	teamName := c.Query("team_name")
	if teamName == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INVALID_REQUEST", Message: "team_name parameter is required"},
		})
		return
	}

	team, err := h.service.GetTeam(teamName)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			status := http.StatusNotFound
			c.JSON(status, models.ErrorResponse{
				Error: models.ErrorDetails{Code: serviceErr.Code, Message: serviceErr.Message},
			})
			return
		}
		h.logger.Error("Failed to get team", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INTERNAL_ERROR", Message: "Internal server error"},
		})
		return
	}

	c.JSON(http.StatusOK, team)
}

// SetUserActive обрабатывает POST /users/setIsActive
func (h *Handler) SetUserActive(c *gin.Context) {
	var req struct {
		UserID   string `json:"user_id" binding:"required"`
		IsActive bool   `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind user active data", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INVALID_REQUEST", Message: err.Error()},
		})
		return
	}

	user, err := h.service.SetUserActive(req.UserID, req.IsActive)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			status := http.StatusNotFound
			c.JSON(status, models.ErrorResponse{
				Error: models.ErrorDetails{Code: serviceErr.Code, Message: serviceErr.Message},
			})
			return
		}
		h.logger.Error("Failed to set user active", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INTERNAL_ERROR", Message: "Internal server error"},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// CreatePullRequest обрабатывает POST /pullRequest/create
func (h *Handler) CreatePullRequest(c *gin.Context) {
	var req struct {
		PullRequestID   string `json:"pull_request_id" binding:"required"`
		PullRequestName string `json:"pull_request_name" binding:"required"`
		AuthorID        string `json:"author_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind PR data", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INVALID_REQUEST", Message: err.Error()},
		})
		return
	}

	pr, err := h.service.CreatePullRequest(req.PullRequestID, req.PullRequestName, req.AuthorID)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			status := http.StatusNotFound
			if serviceErr.Code == models.ErrorPRExists {
				status = http.StatusConflict
			}
			c.JSON(status, models.ErrorResponse{
				Error: models.ErrorDetails{Code: serviceErr.Code, Message: serviceErr.Message},
			})
			return
		}
		h.logger.Error("Failed to create PR", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INTERNAL_ERROR", Message: "Internal server error"},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"pr": pr})
}

// MergePullRequest обрабатывает POST /pullRequest/merge
func (h *Handler) MergePullRequest(c *gin.Context) {
	var req struct {
		PullRequestID string `json:"pull_request_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind merge PR data", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INVALID_REQUEST", Message: err.Error()},
		})
		return
	}

	pr, err := h.service.MergePullRequest(req.PullRequestID)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			status := http.StatusNotFound
			c.JSON(status, models.ErrorResponse{
				Error: models.ErrorDetails{Code: serviceErr.Code, Message: serviceErr.Message},
			})
			return
		}
		h.logger.Error("Failed to merge PR", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INTERNAL_ERROR", Message: "Internal server error"},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"pr": pr})
}

// ReassignReviewer обрабатывает POST /pullRequest/reassign
func (h *Handler) ReassignReviewer(c *gin.Context) {
	var req struct {
		PullRequestID string `json:"pull_request_id" binding:"required"`
		OldUserID     string `json:"old_user_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind reassign data", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INVALID_REQUEST", Message: err.Error()},
		})
		return
	}

	pr, newReviewerID, err := h.service.ReassignReviewer(req.PullRequestID, req.OldUserID)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			status := http.StatusNotFound
			if serviceErr.Code == models.ErrorPRMerged || serviceErr.Code == models.ErrorNotAssigned || serviceErr.Code == models.ErrorNoCandidate {
				status = http.StatusConflict
			}
			c.JSON(status, models.ErrorResponse{
				Error: models.ErrorDetails{Code: serviceErr.Code, Message: serviceErr.Message},
			})
			return
		}
		h.logger.Error("Failed to reassign reviewer", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INTERNAL_ERROR", Message: "Internal server error"},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pr":          pr,
		"replaced_by": newReviewerID,
	})
}

// GetUserReviews обрабатывает GET /users/getReview
func (h *Handler) GetUserReviews(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INVALID_REQUEST", Message: "user_id parameter is required"},
		})
		return
	}

	prs, err := h.service.GetUserReviews(userID)
	if err != nil {
		h.logger.Error("Failed to get user reviews", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INTERNAL_ERROR", Message: "Internal server error"},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":       userID,
		"pull_requests": prs,
	})
}

// HealthCheck обрабатывает GET /health
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"service": "pr-review-service",
	})
}

// GetStatistics обрабатывает GET /statistics
func (h *Handler) GetStatistics(c *gin.Context) {
	stats, err := h.service.GetStatistics()
	if err != nil {
		h.logger.Error("Failed to get statistics", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetails{Code: "INTERNAL_ERROR", Message: "Internal server error"},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"statistics": stats,
	})
}
