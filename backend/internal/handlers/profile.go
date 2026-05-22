package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/auth"
	"job-seeker-api/internal/httputil"
	"job-seeker-api/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (h *Server) GetProfileMe(c *gin.Context) {
	uid, ok := auth.UserID(c)
	if !ok {
		httputil.Unauthorized(c, "")
		return
	}
	userID, _ := uuid.Parse(uid)
	role, _ := auth.RoleFromContext(c)
	ctx := c.Request.Context()

	switch role {
	case auth.RoleCandidate:
		row, err := h.store.GetCandidateByUserID(ctx, userID)
		if err != nil {
			if err == pgx.ErrNoRows {
				httputil.NotFound(c, "profile not found")
				return
			}
			httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		c.JSON(http.StatusOK, toAPICandidate(*row))
	case auth.RoleEmployer:
		row, err := h.store.GetCompanyByUserID(ctx, userID)
		if err != nil {
			if err == pgx.ErrNoRows {
				httputil.NotFound(c, "profile not found")
				return
			}
			httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		c.JSON(http.StatusOK, toAPICompany(*row))
	default:
		httputil.Forbidden(c, "")
	}
}

func (h *Server) bindCandidateInput(c *gin.Context, body api.CandidateProfile) (store.CandidateInput, error) {
	ctx := c.Request.Context()
	lat, lng, err := h.resolveCoords(ctx, body.LocationName, body.Latitude, body.Longitude)
	if err != nil {
		return store.CandidateInput{}, err
	}
	skills := []string{}
	if body.Skills != nil {
		skills = *body.Skills
	}
	edu := string(ptrVal(body.Education, api.BachelorsDegree))
	years := ptrInt(body.YearsOfExperience, 0)
	var prefs json.RawMessage
	if body.JobSearchPreferences != nil {
		b, _ := json.Marshal(body.JobSearchPreferences)
		prefs = b
	}
	var quest json.RawMessage
	if body.QuestionnaireResponses != nil {
		b, _ := json.Marshal(body.QuestionnaireResponses)
		quest = b
	}
	fullName := ptrStr(body.FullName, "")
	in := store.CandidateInput{
		FullName:               fullName,
		Phone:                  body.Phone,
		Education:              edu,
		Major:                  body.Major,
		YearsOfExperience:      years,
		Skills:                 skills,
		JobSearchPreferences:   prefs,
		QuestionnaireResponses: quest,
		LocationName:           body.LocationName,
		Latitude:               lat,
		Longitude:              lng,
	}
	in.Embedding = h.embedOptional(ctx, candidateProfileText(fullName, skills, body.Major, edu, prefs))
	return in, nil
}

func (h *Server) PostProfileCandidate(c *gin.Context) {
	if !auth.RequireRole(c, auth.RoleCandidate) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	ctx := c.Request.Context()

	exists, _ := h.store.CandidateProfileExists(ctx, userID)
	if exists {
		httputil.Conflict(c, "Profile already exists; use PUT to update")
		return
	}
	var body api.CandidateProfile
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	in, err := h.bindCandidateInput(c, body)
	if err != nil {
		httputil.BadRequest(c, "could not geocode location")
		return
	}
	if in.FullName == "" || in.Education == "" {
		httputil.BadRequest(c, "fullName and education are required")
		return
	}
	row, err := h.store.CreateCandidate(ctx, userID, in)
	if err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusCreated, toAPICandidate(*row))
}

func (h *Server) PutProfileCandidate(c *gin.Context) {
	if !auth.RequireRole(c, auth.RoleCandidate) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)

	var body api.CandidateProfile
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	in, err := h.bindCandidateInput(c, body)
	if err != nil {
		httputil.BadRequest(c, "could not geocode location")
		return
	}
	row, err := h.store.UpdateCandidate(c.Request.Context(), userID, in)
	if err != nil {
		if err == pgx.ErrNoRows {
			httputil.NotFound(c, "profile not found")
			return
		}
		httputil.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, toAPICandidate(*row))
}

func (h *Server) PutProfileCandidateQuestionnaire(c *gin.Context) {
	if !auth.RequireRole(c, auth.RoleCandidate) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)

	var body api.QuestionnaireResponses
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	raw, _ := json.Marshal(body)
	row, err := h.store.UpdateQuestionnaire(c.Request.Context(), userID, raw)
	if err != nil {
		if err == pgx.ErrNoRows {
			httputil.NotFound(c, "Candidate profile not found")
			return
		}
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	c.JSON(http.StatusOK, toAPICandidate(*row))
}

func (h *Server) PostProfileCandidateResume(c *gin.Context) {
	if !auth.RequireRole(c, auth.RoleCandidate) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)

	file, err := c.FormFile("file")
	if err != nil {
		httputil.BadRequest(c, "file is required")
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".pdf" && ext != ".docx" {
		httputil.BadRequest(c, "file must be PDF or DOCX")
		return
	}
	_ = os.MkdirAll(h.uploadDir, 0o755)
	dest := filepath.Join(h.uploadDir, userID.String()+ext)
	if err := c.SaveUploadedFile(file, dest); err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	url := fmt.Sprintf("/uploads/resumes/%s%s", userID.String(), ext)
	if err := h.store.UpdateResumeURL(c.Request.Context(), userID, url); err != nil {
		httputil.NotFound(c, "profile not found")
		return
	}
	c.JSON(http.StatusOK, gin.H{"resumeFileUrl": url})
}

func (h *Server) PostProfileEmployer(c *gin.Context) {
	if !auth.RequireRole(c, auth.RoleEmployer) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	ctx := c.Request.Context()

	exists, _ := h.store.CompanyExists(ctx, userID)
	if exists {
		httputil.Conflict(c, "Profile already exists; use PUT to update")
		return
	}
	var body api.CompanyProfile
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	name := ptrStr(body.CompanyName, "")
	if name == "" {
		httputil.BadRequest(c, "companyName is required")
		return
	}
	row, err := h.store.CreateCompany(ctx, userID, store.CompanyInput{
		CompanyName: name,
		Description: body.Description,
		Website:     body.Website,
	})
	if err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusCreated, toAPICompany(*row))
}

func (h *Server) PutProfileEmployer(c *gin.Context) {
	if !auth.RequireRole(c, auth.RoleEmployer) {
		return
	}
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)

	var body api.CompanyProfile
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	row, err := h.store.UpdateCompany(c.Request.Context(), userID, store.CompanyInput{
		CompanyName: ptrStr(body.CompanyName, ""),
		Description: body.Description,
		Website:     body.Website,
	})
	if err != nil {
		httputil.NotFound(c, "profile not found")
		return
	}
	c.JSON(http.StatusOK, toAPICompany(*row))
}

func ptrStr(p *string, def string) string {
	if p == nil {
		return def
	}
	return *p
}

func ptrInt(p *int, def int) int {
	if p == nil {
		return def
	}
	return *p
}

func ptrVal[T ~string](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}
