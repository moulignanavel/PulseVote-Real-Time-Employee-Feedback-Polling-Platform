package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"pulsevote/backend/middleware"
	"pulsevote/backend/models"
	"pulsevote/backend/repository"
	"pulsevote/backend/services"
	"pulsevote/backend/utils"
)

// PollHandler exposes authenticated poll management endpoints and public sharing lookup.
type PollHandler struct {
	polls *services.PollService
	votes *services.VoteService
}

// NewPollHandler constructs a PollHandler.
func NewPollHandler(polls *services.PollService, votes *services.VoteService) *PollHandler {
	return &PollHandler{polls: polls, votes: votes}
}

// Create handles POST /api/v1/polls.
func (h *PollHandler) Create(c *gin.Context) {
	userID := c.GetString(middleware.ContextUserIDKey)
	var req models.CreatePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "Invalid poll payload or date format (use ISO-8601 UTC)", "bad_request")
		return
	}

	poll, err := h.polls.CreatePoll(c.Request.Context(), userID, req)
	if err != nil {
		h.handlePollError(c, err)
		return
	}

	msg := "Poll saved as draft"
	if poll.Status == models.PollStatusActive {
		msg = "Poll created and published"
	}

	utils.RespondSuccess(c, http.StatusCreated, msg, gin.H{
		"poll": poll.ToResponse(time.Now().UTC()),
	})
}

// List handles GET /api/v1/polls.
func (h *PollHandler) List(c *gin.Context) {
	userID := c.GetString(middleware.ContextUserIDKey)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := strings.ToLower(strings.TrimSpace(c.DefaultQuery("status", "all")))
	sortOrder := strings.ToLower(strings.TrimSpace(c.DefaultQuery("sort", "newest")))
	search := c.Query("q")

	switch status {
	case "", "all", models.PollStatusDraft, models.PollStatusActive, models.PollStatusClosed:
	default:
		utils.RespondError(c, http.StatusBadRequest, "Invalid status filter", "validation_error")
		return
	}
	switch sortOrder {
	case "", "newest", "oldest":
	default:
		utils.RespondError(c, http.StatusBadRequest, "Invalid sort order (use newest or oldest)", "validation_error")
		return
	}

	result, err := h.polls.ListUserPolls(c.Request.Context(), userID, repository.PollFilter{
		Status: status,
		Search: search,
		Sort:   sortOrder,
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		h.handlePollError(c, err)
		return
	}

	utils.RespondSuccess(c, http.StatusOK, "Polls loaded", result)
}

// Stats handles GET /api/v1/polls/stats, returning aggregated metrics and recent voting activity.
func (h *PollHandler) Stats(c *gin.Context) {
	userID := c.GetString(middleware.ContextUserIDKey)
	stats, err := h.polls.GetUserWorkspaceStats(c.Request.Context(), userID)
	if err != nil {
		h.handlePollError(c, err)
		return
	}

	utils.RespondSuccess(c, http.StatusOK, "Workspace stats loaded", gin.H{
		"stats": stats,
	})
}

// GetByID handles GET /api/v1/polls/:id.
func (h *PollHandler) GetByID(c *gin.Context) {
	userID := c.GetString(middleware.ContextUserIDKey)
	poll, err := h.polls.GetUserPoll(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		h.handlePollError(c, err)
		return
	}

	utils.RespondSuccess(c, http.StatusOK, "Poll details loaded", gin.H{
		"poll": poll.ToResponse(time.Now().UTC()),
	})
}

// Update handles PUT /api/v1/polls/:id.
func (h *PollHandler) Update(c *gin.Context) {
	userID := c.GetString(middleware.ContextUserIDKey)
	var req models.UpdatePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "Invalid poll payload or date format", "bad_request")
		return
	}

	poll, err := h.polls.UpdatePoll(c.Request.Context(), userID, c.Param("id"), req)
	if err != nil {
		h.handlePollError(c, err)
		return
	}

	if h.votes != nil && poll.Status == models.PollStatusActive {
		if snap, snapErr := h.votes.GetLiveResults(c.Request.Context(), poll); snapErr == nil {
			h.votes.PublishSnapshot(c.Request.Context(), *snap)
		}
	}

	utils.RespondSuccess(c, http.StatusOK, "Poll updated successfully", gin.H{
		"poll": poll.ToResponse(time.Now().UTC()),
	})
}

// Delete handles DELETE /api/v1/polls/:id.
func (h *PollHandler) Delete(c *gin.Context) {
	userID := c.GetString(middleware.ContextUserIDKey)
	pollID := c.Param("id")
	if err := h.polls.DeletePoll(c.Request.Context(), userID, pollID); err != nil {
		h.handlePollError(c, err)
		return
	}
	if h.votes != nil {
		h.votes.DropPollSyncLock(pollID)
	}

	utils.RespondSuccess(c, http.StatusOK, "Poll deleted successfully", nil)
}

// Close handles POST /api/v1/polls/:id/close.
func (h *PollHandler) Close(c *gin.Context) {
	userID := c.GetString(middleware.ContextUserIDKey)
	poll, err := h.polls.ClosePoll(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		h.handlePollError(c, err)
		return
	}

	if h.votes != nil {
		if snap, snapErr := h.votes.GetLiveResults(c.Request.Context(), poll); snapErr == nil {
			publicSnap := h.votes.RedactSnapshotForPublic(poll, snap)
			h.votes.PublishSnapshot(c.Request.Context(), *publicSnap)
		}
	}

	utils.RespondSuccess(c, http.StatusOK, "Poll closed successfully", gin.H{
		"poll": poll.ToResponse(time.Now().UTC()),
	})
}

// Activate handles POST /api/v1/polls/:id/activate.
func (h *PollHandler) Activate(c *gin.Context) {
	userID := c.GetString(middleware.ContextUserIDKey)
	poll, err := h.polls.ActivatePoll(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		h.handlePollError(c, err)
		return
	}

	if h.votes != nil {
		if snap, snapErr := h.votes.GetLiveResults(c.Request.Context(), poll); snapErr == nil {
			publicSnap := h.votes.RedactSnapshotForPublic(poll, snap)
			h.votes.PublishSnapshot(c.Request.Context(), *publicSnap)
		}
	}

	utils.RespondSuccess(c, http.StatusOK, "Poll activated and ready to share", gin.H{
		"poll": poll.ToResponse(time.Now().UTC()),
	})
}

// GetPublicByShareID handles GET /api/v1/public/polls/:shareId without authentication.
func (h *PollHandler) GetPublicByShareID(c *gin.Context) {
	publicPoll, err := h.polls.GetPublicPoll(c.Request.Context(), c.Param("shareId"))
	if err != nil {
		h.handlePollError(c, err)
		return
	}

	utils.RespondSuccess(c, http.StatusOK, "Public poll loaded", gin.H{
		"poll": publicPoll,
	})
}

func (h *PollHandler) handlePollError(c *gin.Context, err error) {
	var valErr *utils.ValidationError
	switch {
	case errors.Is(err, services.ErrInvalidPollTransition):
		msg := "Invalid poll state transition"
		if errors.As(err, &valErr) {
			msg = valErr.Message
		}
		utils.RespondError(c, http.StatusConflict, msg, "invalid_state_transition")
	case errors.Is(err, services.ErrPollClosedEdit):
		utils.RespondError(c, http.StatusConflict, "Closed polls cannot be edited", "poll_closed")
	case errors.As(err, &valErr):
		utils.RespondError(c, http.StatusBadRequest, valErr.Message, "validation_error")
	case errors.Is(err, services.ErrInvalidShareIdentifier):
		utils.RespondError(c, http.StatusBadRequest, "Invalid public poll link", "invalid_share_id")
	case errors.Is(err, services.ErrPollForbidden):
		utils.RespondError(c, http.StatusForbidden, "You do not have permission to manage this poll", "forbidden")
	case errors.Is(err, repository.ErrPollNotFound):
		utils.RespondError(c, http.StatusNotFound, "Poll not found", "not_found")
	case repository.IsDatabaseUnavailableError(err):
		utils.RespondError(c, http.StatusServiceUnavailable, "Database is currently unavailable. Ensure MongoDB is connected.", "database_unavailable")
	default:
		utils.RespondError(c, http.StatusInternalServerError, "Unable to process poll request", "internal_error")
	}
}
