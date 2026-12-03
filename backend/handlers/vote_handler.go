package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"pulsevote/backend/config"
	"pulsevote/backend/models"
	"pulsevote/backend/repository"
	"pulsevote/backend/services"
	"pulsevote/backend/utils"
	ws "pulsevote/backend/websocket"
)

const voterCookieName = "pulsevote_voter_id"

// VoteHandler handles public voting submissions, live result queries, and WebSocket subscriptions.
type VoteHandler struct {
	cfg      *config.Config
	polls    *services.PollService
	votes    *services.VoteService
	hub      *ws.Hub
	upgrader websocket.Upgrader
}

// NewVoteHandler constructs a VoteHandler.
func NewVoteHandler(
	cfg *config.Config,
	polls *services.PollService,
	votes *services.VoteService,
	hub *ws.Hub,
) *VoteHandler {
	return &VoteHandler{
		cfg:      cfg,
		polls:    polls,
		votes:    votes,
		hub:      hub,
		upgrader: ws.NewUpgrader(cfg.CORSAllowedOrigins),
	}
}

func (h *VoteHandler) loadPublicPollAndResults(c *gin.Context, shareID string) (*models.PublicPollResponse, *models.Poll, *models.PollResultsSnapshot, bool, error) {
	pollEntity, err := h.polls.GetPublicPollEntity(c.Request.Context(), shareID)
	if err != nil {
		return nil, nil, nil, false, err
	}

	publicPoll := pollEntity.ToPublicResponse(time.Now().UTC())
	results, err := h.votes.GetLiveResults(c.Request.Context(), pollEntity)
	if err != nil {
		return nil, nil, nil, false, err
	}

	publicResults := h.votes.RedactSnapshotForPublic(pollEntity, results)
	resultsHidden := publicResults != nil && publicResults.ResultsHidden
	if resultsHidden {
		publicResults = nil
	}

	return &publicPoll, pollEntity, publicResults, resultsHidden, nil
}

// GetPublicPollWithResults handles GET /api/v1/public/polls/:shareId, returning poll metadata,
// initial live results from Redis/MongoDB, and whether this participant has already voted.
func (h *VoteHandler) GetPublicPollWithResults(c *gin.Context) {
	shareID := c.Param("shareId")
	publicPoll, pollEntity, results, resultsHidden, err := h.loadPublicPollAndResults(c, shareID)
	if err != nil {
		h.handleVoteError(c, err)
		return
	}

	voterToken := h.ensureVoterCookie(c)
	hasVoted := false
	if voterToken != "" {
		if voted, err := h.votes.HasParticipantVoted(c.Request.Context(), pollEntity.ID.Hex(), voterToken); err == nil {
			hasVoted = voted
		}
	}

	utils.RespondSuccess(c, http.StatusOK, "Public poll loaded", gin.H{
		"poll":          publicPoll,
		"results":       results,
		"resultsHidden": resultsHidden,
		"hasVoted":      hasVoted,
	})
}

// GetPublicPollResults handles GET /api/v1/public/polls/:shareId/results for the dedicated Live Results view.
func (h *VoteHandler) GetPublicPollResults(c *gin.Context) {
	shareID := c.Param("shareId")
	publicPoll, _, results, resultsHidden, err := h.loadPublicPollAndResults(c, shareID)
	if err != nil {
		h.handleVoteError(c, err)
		return
	}

	utils.RespondSuccess(c, http.StatusOK, "Public poll results loaded", gin.H{
		"poll":          publicPoll,
		"results":       results,
		"resultsHidden": resultsHidden,
	})
}

// CastVote handles POST /api/v1/public/polls/:shareId/vote without requiring registration.
func (h *VoteHandler) CastVote(c *gin.Context) {
	var req models.CastVoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "Invalid vote payload", "bad_request")
		return
	}

	voterToken := h.ensureVoterCookie(c)
	snapshot, err := h.votes.CastVote(c.Request.Context(), c.Param("shareId"), voterToken, req.OptionIDs)
	if err != nil {
		h.handleVoteError(c, err)
		return
	}

	resultsHidden := snapshot != nil && snapshot.ResultsHidden
	var publicResults *models.PollResultsSnapshot
	if !resultsHidden {
		publicResults = snapshot
	}

	utils.RespondSuccess(c, http.StatusCreated, "Vote recorded successfully", gin.H{
		"results":       publicResults,
		"resultsHidden": resultsHidden,
		"hasVoted":      true,
	})
}

// ServePollWS handles GET /ws/polls/:shareId (and /api/v1/ws/polls/:shareId), validating
// public poll access before upgrading and streaming live Redis Pub/Sub updates.
func (h *VoteHandler) ServePollWS(c *gin.Context) {
	shareID := c.Param("shareId")

	pollEntity, err := h.polls.GetPublicPollEntity(c.Request.Context(), shareID)
	if err != nil {
		h.handleVoteError(c, err)
		return
	}

	rawSnapshot, err := h.votes.GetLiveResults(c.Request.Context(), pollEntity)
	if err != nil {
		h.handleVoteError(c, err)
		return
	}
	initialSnapshot := h.votes.RedactSnapshotForPublic(pollEntity, rawSnapshot)

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	h.hub.ServeClient(conn, shareID, *initialSnapshot)
}

func (h *VoteHandler) ensureVoterCookie(c *gin.Context) string {
	if rawCookie, err := c.Cookie(voterCookieName); err == nil {
		if token, ok := utils.VerifySignedVoterToken(h.cfg.JWTSecret, rawCookie); ok {
			return token
		}
	}

	rawToken, signedCookie, err := utils.CreateSignedVoterToken(h.cfg.JWTSecret)
	if err != nil {
		return ""
	}

	maxAge := 365 * 24 * 60 * 60
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     voterCookieName,
		Value:    signedCookie,
		Path:     "/",
		MaxAge:   maxAge,
		Expires:  time.Now().UTC().Add(time.Duration(maxAge) * time.Second),
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: h.cfg.EffectiveSameSite(),
	})

	return rawToken
}

func (h *VoteHandler) handleVoteError(c *gin.Context, err error) {
	var valErr *utils.ValidationError
	switch {
	case errors.Is(err, repository.ErrAlreadyVoted):
		utils.RespondError(c, http.StatusConflict, "You have already voted in this poll", "already_voted")
	case errors.Is(err, services.ErrPollNotVotingOpen):
		msg := "Voting is not currently open for this poll"
		if errors.As(err, &valErr) {
			msg = valErr.Message
		}
		utils.RespondError(c, http.StatusConflict, msg, "voting_closed")
	case errors.Is(err, services.ErrMultipleSelectionDenied):
		utils.RespondError(c, http.StatusBadRequest, err.Error(), "single_choice_only")
	case errors.Is(err, services.ErrEmptyOptionSelection):
		utils.RespondError(c, http.StatusBadRequest, err.Error(), "empty_selection")
	case errors.Is(err, services.ErrDuplicateOptionSelection):
		utils.RespondError(c, http.StatusBadRequest, err.Error(), "duplicate_selection")
	case errors.Is(err, services.ErrInvalidOptionSelection):
		utils.RespondError(c, http.StatusBadRequest, err.Error(), "invalid_option")
	case errors.Is(err, services.ErrInvalidShareIdentifier):
		utils.RespondError(c, http.StatusBadRequest, "Invalid public poll identifier", "invalid_share_id")
	case errors.Is(err, repository.ErrPollNotFound):
		utils.RespondError(c, http.StatusNotFound, "Poll not found", "not_found")
	case repository.IsDatabaseUnavailableError(err):
		utils.RespondError(c, http.StatusServiceUnavailable, "Database is currently unavailable", "database_unavailable")
	case errors.As(err, &valErr):
		utils.RespondError(c, http.StatusBadRequest, valErr.Message, "validation_error")
	default:
		utils.RespondError(c, http.StatusInternalServerError, "Unable to process vote request", "internal_error")
	}
}
