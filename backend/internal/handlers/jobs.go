package handlers

import (
	"job-seeker-api/internal/api"

	"github.com/gin-gonic/gin"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func (h *Server) GetJobs(c *gin.Context, params api.GetJobsParams) {
	notImplemented(c)
}

func (h *Server) PostJobs(c *gin.Context) {
	notImplemented(c)
}

func (h *Server) GetJobsRecommendations(c *gin.Context) {
	notImplemented(c)
}

func (h *Server) DeleteJobsJobId(c *gin.Context, jobId openapi_types.UUID) {
	notImplemented(c)
}

func (h *Server) GetJobsJobId(c *gin.Context, jobId openapi_types.UUID) {
	notImplemented(c)
}

func (h *Server) PutJobsJobId(c *gin.Context, jobId openapi_types.UUID) {
	notImplemented(c)
}

func (h *Server) GetJobsJobIdApplications(c *gin.Context, jobId openapi_types.UUID) {
	notImplemented(c)
}

func (h *Server) PostJobsJobIdApplications(c *gin.Context, jobId openapi_types.UUID) {
	notImplemented(c)
}
