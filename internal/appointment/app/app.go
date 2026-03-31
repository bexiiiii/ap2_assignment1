package app

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"assignment1/internal/appointment/client/httpclient"
	memoryrepo "assignment1/internal/appointment/repository/memory"
	transporthttp "assignment1/internal/appointment/transport/http"
	"assignment1/internal/appointment/usecase"
	"github.com/gin-gonic/gin"
)

type Config struct {
	Address              string
	DoctorServiceURL     string
	DoctorServiceTimeout time.Duration
	Logger               *log.Logger
}

func NewServer(cfg Config) *http.Server {
	repo := memoryrepo.NewRepository()
	doctorClient := httpclient.New(cfg.DoctorServiceURL, cfg.DoctorServiceTimeout)
	ids := &sequenceIDGenerator{prefix: "appointment"}
	service := usecase.NewService(repo, doctorClient, ids, cfg.Logger)
	handler := transporthttp.NewHandler(service)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	handler.Register(router)

	return &http.Server{
		Addr:              cfg.Address,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

type sequenceIDGenerator struct {
	prefix  string
	counter atomic.Uint64
}

func (g *sequenceIDGenerator) NewID() string {
	return fmt.Sprintf("%s-%d", g.prefix, g.counter.Add(1))
}
