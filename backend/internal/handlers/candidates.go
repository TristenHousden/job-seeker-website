package handlers

import (
	"net/http"
	"strings"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/auth"
	"job-seeker-api/internal/httputil"
	"job-seeker-api/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func (h *Server) GetCandidates(c *gin.Context, params api.GetCandidatesParams) {
	if !auth.RequireRole(c, auth.RoleEmployer) {
		return
	}
	search := store.CandidateSearchParams{
		Query:         params.Q,
		MinExperience: params.MinExperience,
	}
	if params.Education != nil {
		e := string(*params.Education)
		search.Education = &e
	}
	if params.Skills != nil && *params.Skills != "" {
		parts := strings.Split(*params.Skills, ",")
		sk := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				sk = append(sk, p)
			}
		}
		search.Skills = sk
	}
	rows, err := h.store.SearchCandidates(c.Request.Context(), search)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if len(rows) == 0 {
		httputil.NoContent(c)
		return
	}
	out := make([]api.CandidateProfile, len(rows))
	for i, r := range rows {
		out[i] = toAPICandidate(r)
	}
	c.JSON(http.StatusOK, out)
}

func (h *Server) GetCandidatesRecommendationsJobId(c *gin.Context, jobId openapi_types.UUID, params api.GetCandidatesRecommendationsJobIdParams) {
	if !auth.RequireRole(c, auth.RoleEmployer) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	jid := uuid.UUID(jobId)
	ctx := c.Request.Context()

	active, err := h.store.JobExistsActive(ctx, jid)
	if err != nil || !active {
		httputil.NotFound(c, "Job posting not found")
		return
	}
	owned, _ := h.store.JobOwnedByUser(ctx, jid, userID)
	if !owned {
		httputil.Forbidden(c, "Caller is not an employer or does not own the job posting")
		return
	}

	isPremium, _, err := h.store.PremiumActive(ctx, userID)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	limit, ok := recommendationLimit(isPremium, params.Limit)
	if !ok {
		httputil.BadRequest(c, "limit must be at least 1")
		return
	}

	rows, err := h.store.RecommendCandidatesForJob(ctx, jid, limit)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if len(rows) == 0 {
		httputil.NoContent(c)
		return
	}
	out := make([]api.CandidateProfile, len(rows))
	for i, r := range rows {
		out[i] = toAPICandidate(r)
	}
	c.JSON(http.StatusOK, out)
}
