package app

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	memoryrepo "assignment1/internal/doctor/repository/memory"
	transporthttp "assignment1/internal/doctor/transport/http"
	"assignment1/internal/doctor/usecase"
	"github.com/gin-gonic/gin"
)

type Config struct {
	Address string
	Logger  *log.Logger
}

func NewServer(cfg Config) *http.Server {
	repo := memoryrepo.NewRepository()
	ids := &sequenceIDGenerator{prefix: "doctor"}
	service := usecase.NewService(repo, ids)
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
