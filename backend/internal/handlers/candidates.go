package handlers

import (
	"job-seeker-api/internal/api"

	"github.com/gin-gonic/gin"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func (h *Server) GetCandidates(c *gin.Context, params api.GetCandidatesParams) {
	notImplemented(c)
}

func (h *Server) GetCandidatesRecommendationsJobId(c *gin.Context, jobId openapi_types.UUID) {
	notImplemented(c)
}
