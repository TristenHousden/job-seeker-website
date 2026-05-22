package handlers

import (
	"net/http"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/auth"
	"job-seeker-api/internal/httputil"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func (h *Server) GetApplicationsMe(c *gin.Context) {
	if !auth.RequireRole(c, auth.RoleCandidate) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)

	cand, err := h.store.GetCandidateByUserID(c.Request.Context(), userID)
	if err != nil {
		httputil.Forbidden(c, "Caller is not a candidate")
		return
	}
	rows, err := h.store.ListApplicationsForCandidate(c.Request.Context(), cand.ID)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if len(rows) == 0 {
		httputil.NoContent(c)
		return
	}
	type item struct {
		api.Application
		Job api.JobResponse `json:"job"`
	}
	out := make([]item, len(rows))
	for i, r := range rows {
		out[i].Application = toAPIApplication(r.Application)
		out[i].Job = toAPIJob(r.Job)
	}
	c.JSON(http.StatusOK, out)
}

func (h *Server) PatchApplicationsApplicationId(c *gin.Context, applicationId openapi_types.UUID) {
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	role, _ := auth.RoleFromContext(c)
	aid := uuid.UUID(applicationId)
	ctx := c.Request.Context()

	var body api.PatchApplicationsApplicationIdJSONRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	newStatus := string(body.Status)

	app, err := h.store.GetApplication(ctx, aid)
	if err != nil {
		if err == pgx.ErrNoRows {
			httputil.NotFound(c, "Application not found")
			return
		}
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	switch role {
	case auth.RoleEmployer:
		owned, _ := h.store.JobOwnedByUser(ctx, app.JobID, userID)
		if !owned {
			httputil.Forbidden(c, "Not allowed to update this application")
			return
		}
		if app.Status != "pending" || (newStatus != "accepted" && newStatus != "rejected") {
			httputil.BadRequest(c, "Invalid status transition")
			return
		}
	case auth.RoleCandidate:
		cand, err := h.store.GetCandidateByUserID(ctx, userID)
		if err != nil || cand.ID != app.CandidateID {
			httputil.Forbidden(c, "Not allowed to update this application")
			return
		}
		if newStatus != "withdrawn" {
			httputil.BadRequest(c, "Invalid status transition")
			return
		}
	default:
		httputil.Forbidden(c, "")
		return
	}

	updated, err := h.store.UpdateApplicationStatus(ctx, aid, newStatus)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, toAPIApplication(*updated))
}
