package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gomodule/redigo/redis"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog"
	"github.com/uber/jaeger-client-go"
	jaegerConfig "github.com/uber/jaeger-client-go/config"
	"go.mongodb.org/mongo-driver/mongo"
	"gorm.io/gorm"

	"gin-starter/app"
	"gin-starter/common/helper"
	"gin-starter/common/interfaces"
	"gin-starter/common/logger"
	"gin-starter/config"
	"gin-starter/middleware"
	userBuilderv1 "gin-starter/modules/auth"
	"gin-starter/sdk/elastic"
	miniosdk "gin-starter/sdk/minio"
)

const (
	statusOK = "OK"
)

var environment string

// Health is a base struct for health check
type Health struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

var health *Health

// splash print plain text message to console
func splash() {
	fmt.Print(`
        .__                           __                 __                
   ____ |__| ____             _______/  |______ ________/  |_  ___________ 
  / ___\|  |/    \   ______  /  ___/\   __\__  \\_  __ \   __\/ __ \_  __ \
 / /_/  >  |   |  \ /_____/  \___ \  |  |  / __ \|  | \/|  | \  ___/|  | \/
 \___  /|__|___|  /         /____  > |__| (____  /__|   |__|  \___  >__|   
/_____/         \/               \/            \/                 \/       
`)
}

func main() {
	// Set default location to UTC
	time.Local = time.UTC

	health = &Health{}
	cfg, err := config.LoadConfig(".env")
	checkError(err)

	splash()

	environment = cfg.Env

	logger.Init("gin-starter", "1.0.0", cfg.Env, logger.LevelDebug)
	logger.Info("API starting...")

	// Initialize zerolog
	zeroLog := zerolog.New(os.Stdout).With().Timestamp().Logger()

	db, err := helper.NewPostgresGormDB(&cfg.Postgres)
	checkError(err)

	mongoDB, err := helper.NewMongoDB(&cfg.MongoDB)
	checkError(err)

	health.Database = statusOK

	redisPool := buildRedisPool(cfg)
	health.Redis = statusOK

	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.LogErrorMiddleware(zeroLog))

	// tracer, closer, _ := NewJaegerTracer(cfg.AppName, fmt.Sprintf("%s:%s", cfg.Jaeger.Address, cfg.Jaeger.Port))
	//
	// defer func() {
	//	 if err := closer.Close(); err != nil {
	//	 	logger.Info("failed to close opentracing closer:", err)
	//	 }
	// }()

	// opentracing.SetGlobalTracer(tracer)

	router.Use(OpenTracing())
	router.Use(CORSMiddleware(*cfg))
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.GET("/", Home)
	router.GET("/health-check", HealthGET)

	// Uncomment if you use AWS S3
	// awsSession := helper.InitAWSS3(*cfg)

	// Empty session just to handle error
	// Comment this line if you end up using aws s3
	// awsSession := &awssdk.S3Bucket{}

	// Uncomment if you use gcs S3
	// gcsSession := gcs.NewGoogleCloudStorage(*cfg)

	minioSession, err := miniosdk.NewMinioBucket(context.Background(), *cfg)

	if err != nil {
		logger.Info("Failed to initialize Minio bucket: " + err.Error())
		panic(err)
	}

	cache := helper.NewClient(redisPool)

	// Start elastic connection
	// esClient, err := elastic.NewClient(cfg.ElasticSearch)
	// checkError(err)

	// Auto-migrate all mappings in db/migrations/es
	// err = esClient.MigrateAll(context.Background(), "db/es_migrations")
	// checkError(err)

	esClient := &elastic.Client{}

	BuildHandler(*cfg, router, db, mongoDB, esClient, cache, minioSession, redisPool)
	buildCronjob(*cfg, db, cache, minioSession)

	// Uncomment if you use Google pub/sub
	// psClient := createPubSubClient(cfg.Google.ProjectID, cfg.Google.ServiceAccountFile)
	// psHandlers := registerPubsubHandlers(context.Background(), cfg, db, redisPool)
	//
	// _ = psClient.StartSubscriptions(psHandlers...)

	health.Status = statusOK
	if err := router.Run(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		panic(err)
	}
}

// BuildHandler is a function to build all handlers
func BuildHandler(cfg config.Config, router *gin.Engine, db *gorm.DB, mongoDB *mongo.Client, esClient interfaces.ElasticSearchUseCase,
	cache interfaces.Cacheable, cloudStorage interfaces.CloudStorageUseCase, redisPool *redis.Pool) {
	app.DefaultHTTPHandler(cfg, router)
	userBuilderv1.BuildUserHandler(cfg, router, db, cache, cloudStorage)
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

// CORSMiddleware returns a Gin middleware that applies CORS headers
// with support for multiple comma-separated origins from config.
func CORSMiddleware(cfg config.Config) gin.HandlerFunc {
	var allowedOrigins []string

	if cfg.CORSOrigin != "" {
		// Split and trim spaces
		for _, o := range strings.Split(cfg.CORSOrigin, ",") {
			allowedOrigins = append(allowedOrigins, strings.TrimSpace(o))
		}
	} else {
		allowedOrigins = []string{"*"}
	}

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Check if the request origin is allowed
		allowOrigin := ""
		for _, o := range allowedOrigins {
			if o == "*" || o == origin {
				allowOrigin = o
				break
			}
		}

		// Only set if origin is allowed
		if allowOrigin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", allowOrigin)
			c.Writer.Header().Set("Vary", "Origin") // prevent caching mismatched origins
		}

		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, POST, PUT, DELETE, OPTIONS, PATCH")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// registerPubsubHandlers is a function to register pubsub handlers
// func registerPubsubHandlers(
//	ctx context.Context,
//	cfg *config.Config,
//	gconn *gorm.DB,
//	redisPool *redis.Pool,
// ) []pubsubSDK.Subscriber {
//	var handlers []pubsubSDK.Subscriber
//
//	handlers = append(handlers, notificationBuilder.BuildSendEmailPubsubHandler(*cfg, gconn))
//	return handlers
// }

// buildCronjob is a function to build cronjob
func buildCronjob(cfg config.Config, db *gorm.DB, cache interfaces.Cacheable, cloudStorage interfaces.CloudStorageUseCase) {
	c := cron.New(
		cron.WithSeconds(), // enable seconds field, useful for fine-grained jobs
	)

	exampleCron := userBuilderv1.BuildExampleCronjobHandler(cfg, db, cache, cloudStorage)

	// Example: Run every day at midnight
	_, err := c.AddFunc("0 0 0 * * *", func() {
		logger.Info("[CRON] Midnight job running: " + time.Now().String())
		errExampleCron := exampleCron.ProcessCronjob(cfg)
		if errExampleCron != nil {
			logger.Info("[CRON] failed to run cron example: " + errExampleCron.Error())
		}
	})
	if err != nil {
		logger.Info("failed to schedule cron job: " + err.Error())
	}

	// Start the cron scheduler
	c.Start()

	logger.Info("cronjob started successfully")
}

// buildRedisPool is a function to build redis pool
func buildRedisPool(cfg *config.Config) *redis.Pool {
	cachePool := helper.NewPool(cfg.Redis.Address, cfg.Redis.Password)

	ctx := context.Background()
	_, err := cachePool.GetContext(ctx)

	if err != nil {
		checkError(err)
	}

	logger.Info("redis successfully connected!")
	return cachePool
}

// createPubSubClient is a function to create pubsub client
// func createPubSubClient(projectID, googleSaFile string) *pubsubSDK.PubSub {
//	return pubsubSDK.NewPubSub(projectID, &googleSaFile)
// }

// NewJaegerTracer is a function to create a new Jaeger tracer
func NewJaegerTracer(serviceName string, jaegerHostPort string) (opentracing.Tracer, io.Closer, error) {
	cfg := jaegerConfig.Configuration{
		Sampler: &jaegerConfig.SamplerConfig{
			Type:  "const",
			Param: 1,
		},
		Reporter: &jaegerConfig.ReporterConfig{
			LogSpans:            true,
			BufferFlushInterval: 1 * time.Second,
			LocalAgentHostPort:  jaegerHostPort,
		},

		ServiceName: serviceName,
	}

	tracer, closer, err := cfg.NewTracer(jaegerConfig.Logger(jaeger.StdLogger))
	if err != nil {
		panic(fmt.Sprintf("ERROR: cannot init Jaeger: %v\n", err))
	}

	fmt.Println("tracer:", tracer)

	return tracer, closer, err
}

// OpenTracing is a function to add OpenTracing middleware
func OpenTracing() gin.HandlerFunc {
	return func(c *gin.Context) {
		wireCtx, _ := opentracing.GlobalTracer().Extract(
			opentracing.HTTPHeaders,
			opentracing.HTTPHeadersCarrier(c.Request.Header))

		serverSpan := opentracing.StartSpan(c.Request.URL.Path,
			ext.RPCServerOption(wireCtx))
		defer serverSpan.Finish()
		c.Request = c.Request.WithContext(opentracing.ContextWithSpan(c.Request.Context(), serverSpan))
		c.Next()
	}
}

// HealthGET is a function to handle health check
func HealthGET(c *gin.Context) {
	c.JSON(http.StatusOK, health)
}

// Home is a function to handle home page
func Home(c *gin.Context) {
	appVersion := os.Getenv("APP_VERSION")

	c.JSON(http.StatusOK, gin.H{
		"app_name":    "gin-starter-api",
		"environment": environment,
		"version":     appVersion,
		"status":      "running",
	})
}
