package handlers

import (
	"net/http"

	"log"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/auth"
	"job-seeker-api/internal/httputil"
	"job-seeker-api/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func (h *Server) GetJobs(c *gin.Context, params api.GetJobsParams) {
	ctx := c.Request.Context()
	search := store.JobSearchParams{RadiusKm: 50}
	if params.Radius != nil {
		search.RadiusKm = *params.Radius
	}
	if params.Q != nil && *params.Q != "" && h.embed != nil {
		if v, err := h.embed.Embed(ctx, *params.Q); err == nil {
			search.TitleVector = &v
		}
	}
	if params.Keyword != nil {
		search.Keyword = params.Keyword
	}
	if params.WorkMode != nil {
		m := string(*params.WorkMode)
		search.WorkMode = &m
	}
	if params.Education != nil {
		e := string(*params.Education)
		search.EducationMin = &e
	}
	search.MinExperience = params.MinExperience
	if params.Lat != nil && params.Lng != nil {
		la, ln := float64(*params.Lat), float64(*params.Lng)
		search.Lat, search.Lng = &la, &ln
	} else if locationName := c.Query("locationName"); locationName != "" {
		la, ln, err := h.resolveCoords(ctx, &locationName, nil, nil)
		if err == nil && la != nil && ln != nil {
			log.Printf("Job search: geocoded %q to (%f, %f), using geo radius %dkm", locationName, *la, *ln, search.RadiusKm)
			search.Lat, search.Lng = la, ln
		} else {
			log.Printf("Job search: geocoding failed for %q (err=%v), falling back to keyword", locationName, err)
			if search.Keyword == nil || *search.Keyword == "" {
				search.Keyword = &locationName
			}
		}
	}
	limit := 50
	if params.Limit != nil && *params.Limit > 0 {
		limit = *params.Limit
	}
	search.Limit = &limit

	rows, err := h.store.SearchJobs(ctx, search)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if len(rows) == 0 {
		httputil.NoContent(c)
		return
	}
	out := make([]api.JobResponse, len(rows))
	for i, r := range rows {
		out[i] = toAPIJob(r)
	}
	c.JSON(http.StatusOK, out)
}

func (h *Server) bindJobInput(c *gin.Context, body api.JobRequest, companyID uuid.UUID) (store.JobInput, error) {
	ctx := c.Request.Context()
	lat, lng, err := h.resolveCoords(ctx, body.LocationName, body.Latitude, body.Longitude)
	if err != nil {
		return store.JobInput{}, err
	}
	skills := []string{}
	if body.RequiredSkills != nil {
		skills = *body.RequiredSkills
	}
	years := 0
	if body.YearsOfExperience != nil {
		years = *body.YearsOfExperience
	}
	in := store.JobInput{
		CompanyID:         companyID,
		StandardTitleID:   body.StandardTitleId,
		Title:             body.Title,
		Description:       body.Description,
		RequiredEducation: string(body.RequiredEducation),
		RequiredSkills:    skills,
		YearsOfExperience: years,
		Mode:              string(body.WorkMode),
		LocationName:      body.LocationName,
		Latitude:          lat,
		Longitude:         lng,
	}
	if in.StandardTitleID == nil && h.embed != nil {
		if v, err := h.embed.Embed(ctx, body.Title); err == nil {
			if id, err := h.store.MatchStandardTitleByVector(ctx, v); err == nil {
				in.StandardTitleID = id
			}
		}
	}
	in.Embedding = h.embedOptional(ctx, jobEmbedText(body.Title, body.Description, skills))
	return in, nil
}

func (h *Server) PostJobs(c *gin.Context) {
	if !auth.RequireRole(c, auth.RoleEmployer) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	ctx := c.Request.Context()

	companyID, err := h.store.CompanyIDForUser(ctx, userID)
	if err != nil {
		httputil.Forbidden(c, "Caller is not an employer")
		return
	}
	var body api.JobRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	in, err := h.bindJobInput(c, body, companyID)
	if err != nil {
		httputil.BadRequest(c, "could not geocode location")
		return
	}
	row, err := h.store.CreateJob(ctx, in)
	if err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusCreated, toAPIJob(*row))
}

func (h *Server) GetJobsRecommendations(c *gin.Context, params api.GetJobsRecommendationsParams) {
	if !auth.RequireRole(c, auth.RoleCandidate) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	ctx := c.Request.Context()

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

	rows, err := h.store.RecommendJobsForCandidate(ctx, userID, limit)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if len(rows) == 0 {
		rows, err = h.store.ListRecentActiveJobs(ctx, limit)
		if err != nil {
			httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
	}
	if len(rows) == 0 {
		httputil.NoContent(c)
		return
	}
	out := make([]api.JobResponse, len(rows))
	for i, r := range rows {
		out[i] = toAPIJob(r)
	}
	c.JSON(http.StatusOK, out)
}

func (h *Server) GetJobsJobId(c *gin.Context, jobId openapi_types.UUID) {
	row, err := h.store.GetJob(c.Request.Context(), uuid.UUID(jobId))
	if err != nil {
		if err == pgx.ErrNoRows {
			httputil.NotFound(c, "Job not found")
			return
		}
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, toAPIJob(*row))
}

func (h *Server) PutJobsJobId(c *gin.Context, jobId openapi_types.UUID) {
	if !auth.RequireRole(c, auth.RoleEmployer) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	jid := uuid.UUID(jobId)
	ctx := c.Request.Context()

	owned, err := h.store.JobOwnedByUser(ctx, jid, userID)
	if err != nil || !owned {
		httputil.Forbidden(c, "Caller does not own this job posting")
		return
	}
	var body api.JobRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	companyID, _ := h.store.CompanyIDForUser(ctx, userID)
	in, err := h.bindJobInput(c, body, companyID)
	if err != nil {
		httputil.BadRequest(c, "could not geocode location")
		return
	}
	in.CompanyID = companyID
	row, err := h.store.UpdateJob(ctx, jid, in)
	if err != nil {
		httputil.NotFound(c, "Job not found")
		return
	}
	c.JSON(http.StatusOK, toAPIJob(*row))
}

func (h *Server) DeleteJobsJobId(c *gin.Context, jobId openapi_types.UUID) {
	if !auth.RequireRole(c, auth.RoleEmployer) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	jid := uuid.UUID(jobId)
	ctx := c.Request.Context()

	owned, err := h.store.JobOwnedByUser(ctx, jid, userID)
	if err != nil || !owned {
		httputil.Forbidden(c, "Caller does not own this job posting")
		return
	}
	if _, err := h.store.GetJob(ctx, jid); err != nil {
		httputil.NotFound(c, "Job not found")
		return
	}
	_ = h.store.DeactivateJob(ctx, jid)
	httputil.NoContent(c)
}

func (h *Server) GetJobsJobIdApplications(c *gin.Context, jobId openapi_types.UUID) {
	if !auth.RequireRole(c, auth.RoleEmployer) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	jid := uuid.UUID(jobId)
	ctx := c.Request.Context()

	owned, err := h.store.JobOwnedByUser(ctx, jid, userID)
	if err != nil || !owned {
		httputil.Forbidden(c, "Caller is not an employer or does not own this job")
		return
	}
	if _, err := h.store.GetJob(ctx, jid); err != nil {
		httputil.NotFound(c, "Job not found")
		return
	}
	apps, cands, err := h.store.ListApplicationsForJob(ctx, jid)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if len(apps) == 0 {
		httputil.NoContent(c)
		return
	}
	type row struct {
		api.Application
		Candidate api.CandidateProfile `json:"candidate"`
	}
	out := make([]row, len(apps))
	for i := range apps {
		out[i].Application = toAPIApplication(apps[i])
		out[i].Candidate = toAPICandidate(cands[i])
	}
	c.JSON(http.StatusOK, out)
}

func (h *Server) PostJobsJobIdApplications(c *gin.Context, jobId openapi_types.UUID) {
	if !auth.RequireRole(c, auth.RoleCandidate) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	jid := uuid.UUID(jobId)
	ctx := c.Request.Context()

	cand, err := h.store.GetCandidateByUserID(ctx, userID)
	if err != nil {
		httputil.Forbidden(c, "Caller is not a candidate")
		return
	}
	active, err := h.store.JobExistsActive(ctx, jid)
	if err != nil || !active {
		httputil.NotFound(c, "Job not found")
		return
	}
	exists, _ := h.store.ApplicationExists(ctx, cand.ID, jid)
	if exists {
		httputil.BadRequest(c, "Already applied")
		return
	}
	app, err := h.store.CreateApplication(ctx, cand.ID, jid)
	if err != nil {
		httputil.BadRequest(c, "Already applied or job not accepting applications")
		return
	}
	c.JSON(http.StatusCreated, toAPIApplication(*app))
}
