package handlers

import (
	"net/http"
	"strings"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/httputil"

	"github.com/gin-gonic/gin"
)

func (h *Server) GetTitlesSearch(c *gin.Context, params api.GetTitlesSearchParams) {
	q := strings.TrimSpace(params.Q)
	if q == "" {
		httputil.BadRequest(c, "Missing query parameter q")
		return
	}
	rows, err := h.store.SearchTitlesFuzzy(c.Request.Context(), q)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	type item struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	}
	out := make([]item, 0, len(rows))
	for _, r := range rows {
		out = append(out, item{ID: r.ID, Title: r.Title})
	}
	c.JSON(http.StatusOK, out)
}
