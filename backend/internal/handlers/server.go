package handlers

import (
	"job-seeker-api/internal/auth"
	"job-seeker-api/internal/embedding"
	"job-seeker-api/internal/geocoding"
	"job-seeker-api/internal/store"
)

type Server struct {
	store     *store.Store
	auth      *auth.Service
	embed     embedding.Embedder
	geo       *geocoding.Client
	uploadDir string
}

func NewServer(st *store.Store, authSvc *auth.Service, embed embedding.Embedder, geo *geocoding.Client, uploadDir string) *Server {
	return &Server{
		store:     st,
		auth:      authSvc,
		embed:     embed,
		geo:       geo,
		uploadDir: uploadDir,
	}
}
