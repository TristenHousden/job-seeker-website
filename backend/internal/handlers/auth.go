package handlers

import (
	"net/http"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/auth"
	"job-seeker-api/internal/httputil"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *Server) PostAuthSignup(c *gin.Context) {
	var body api.PostAuthSignupJSONRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	if len(body.Password) < 8 {
		httputil.BadRequest(c, "password must be at least 8 characters")
		return
	}
	exists, err := h.store.EmailExists(c.Request.Context(), string(body.Email))
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if exists {
		httputil.BadRequest(c, "email already taken")
		return
	}
	if err := h.auth.Signup(c.Request.Context(), string(body.Email), body.Password, auth.Role(body.Role)); err != nil {
		httputil.BadRequest(c, err.Error())
		return
	}
	c.Status(http.StatusCreated)
}

func (h *Server) PostAuthLogin(c *gin.Context) {
	var body api.PostAuthLoginJSONRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	tokens, _, _, err := h.auth.Login(c.Request.Context(), string(body.Email), body.Password)
	if err != nil {
		httputil.Unauthorized(c, "Invalid email or password")
		return
	}
	c.JSON(http.StatusOK, tokenResponse(tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresIn))
}

func (h *Server) PostAuthLogout(c *gin.Context) {
	uid, ok := auth.UserID(c)
	if !ok {
		httputil.Unauthorized(c, "")
		return
	}
	userID, err := uuid.Parse(uid)
	if err != nil {
		httputil.Unauthorized(c, "")
		return
	}
	_ = h.auth.Logout(c.Request.Context(), userID)
	httputil.NoContent(c)
}

func (h *Server) PostAuthRefresh(c *gin.Context) {
	var body api.PostAuthRefreshJSONRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.BadRequest(c, "invalid request body")
		return
	}
	tokens, err := h.auth.Refresh(c.Request.Context(), body.RefreshToken)
	if err != nil {
		httputil.Unauthorized(c, "Refresh token is invalid or expired")
		return
	}
	c.JSON(http.StatusOK, tokenResponse(tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresIn))
}
