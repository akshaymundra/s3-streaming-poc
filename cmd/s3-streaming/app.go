package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/akshaymundra/test-s3-streaming/config"
	"github.com/akshaymundra/test-s3-streaming/pkg/utils"
	"github.com/akshaymundra/test-s3-streaming/routes"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.uber.org/zap"
)

type App struct {
	config   *config.Config
	router   http.Handler
	s3Client *s3.Client
	logger   *zap.Logger
}

func NewApp(configI *config.Config) *App {
	loadOptions := []func(*awsConfig.LoadOptions) error{}

	if configI.AwsConfig.Region != "" {
		loadOptions = append(loadOptions, awsConfig.WithRegion(configI.AwsConfig.Region))
	}

	if configI.Env == "local" && configI.AwsConfig.S3Endpoint != "" {
		loadOptions = append(
			loadOptions,
			awsConfig.WithCredentialsProvider(
				credentials.NewStaticCredentialsProvider(
					configI.AwsConfig.AccessKey,
					configI.AwsConfig.SecretKey,
					"",
				),
			),
		)
	}

	awsCfg, err := awsConfig.LoadDefaultConfig(context.Background(), loadOptions...)
	if err != nil {
		panic(fmt.Sprintf("failed to load AWS config: %v", err))
	}

	s3Client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if configI.Env == "local" && configI.AwsConfig.S3Endpoint != "" {
			o.UsePathStyle = true
			o.BaseEndpoint = aws.String(configI.AwsConfig.S3Endpoint)
		}
	})

	app := &App{
		config:   configI,
		s3Client: s3Client,
	}

	// Initialize logger
	app.initLogger()

	// Load all the registered routes.
	app.loadRoutes()

	return app
}

func (app *App) initLogger() {
	app.logger = utils.GetLoggerWithoutCtx()
}

func (a *App) loadRoutes() {
	a.router = routes.NewRoutes(a.s3Client, a.logger)
}

func (a *App) Start(ctx context.Context) error {
	server := &http.Server{
		Addr:    fmt.Sprintf(":%v", a.config.ServerPort),
		Handler: a.router,
	}

	utils.LogInfoWithoutCtx(fmt.Sprintf("Starting server at port: %s", a.config.ServerPort))

	ch := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if err != nil {
			ch <- fmt.Errorf("failed to start server: %w", err)
		}

		close(ch)
	}()

	select {
	case err := <-ch:
		return err

	case <-ctx.Done():
		ctxWithTimeout, cancel := context.WithTimeout(context.Background(), time.Second*10)
		defer cancel()

		return server.Shutdown(ctxWithTimeout)
	}
}
