package routes

import (
	"net/http"

	"github.com/akshaymundra/test-s3-streaming/pkg/handlers"
	"github.com/akshaymundra/test-s3-streaming/pkg/services"
	"github.com/akshaymundra/test-s3-streaming/pkg/utils"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func NewRoutes(
	s3Client *s3.Client,
	logger *zap.Logger,
) http.Handler {
	router := chi.NewRouter()

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	s3Util := utils.NewS3ManagerUtil(s3Client)
	s3Service := services.NewS3Service(s3Util, logger)
	s3Handler := handlers.NewS3Handler(s3Service)
	RegisterS3Routes(router, s3Handler)

	return router
}
