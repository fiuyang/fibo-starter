package server

import (
	"context"
	"errors"
	"fibo/database"
	"fibo/database/migrations"
	"fibo/docs"
	"fibo/internal/common"
	"fibo/internal/common/provider"
	"fibo/internal/common/store"
	"fibo/internal/config"
	"fibo/internal/exception"
	"fibo/internal/feature/activitylog"
	"fibo/internal/feature/auth"
	"fibo/internal/feature/user"
	ws "fibo/internal/feature/websocket"
	"fibo/internal/middleware"
	"fibo/internal/repository"
	"fibo/pkg/cache"
	cloudflarer2 "fibo/pkg/cloudflare-r2"
	"fibo/pkg/logger"
	"fibo/pkg/payment"
	"fibo/pkg/utils"
	"fibo/pkg/validator"
	"fmt"
	swagger "github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	fiberlog "github.com/gofiber/fiber/v3/middleware/logger"

	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"html/template"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	_ "embed"
)

//go:embed swagger_script.js
var swaggerScript string

type App struct {
	Config          *config.AppConfig
	Logger          logger.ILogger
	DB              database.IDatabase
	FiberApp        *fiber.App
	JWT             utils.Manager
	Store           store.Store
	Validator       validator.Validator
	MidtransService payment.IMidtrans
	R2              cloudflarer2.IR2
	RedisCache      cache.Cache
	Redis           *redis.Client
}

type AppContainer struct {
	AuthHandler        auth.IAuthHandler
	UserHandler        user.IUserHandler
	ActivityLogHandler *activitylog.Handler
	Repo               repository.Querier
	WSHub              *ws.Hub
}

func InitApp() *App {
	if err := godotenv.Overload(); err != nil {
		if os.Getenv("APP_ENV") != "production" {
			log.Println("Warning: .env file not found or could not be overloaded")
		}
	}

	cfg := config.Load()
	log := logger.New(cfg)

	db, err := database.NewDatabase(cfg, log, migrations.FS)
	if err != nil {
		log.Fatalf("Failed to initialize PostgreSQL: %v", err)
	}

	jwtManager := utils.NewJWTManager(cfg)
	val := validator.NewValidator()

	fiberApp := fiber.New(fiber.Config{
		AppName:      cfg.Server.AppName,
		ErrorHandler: CustomErrorHandler(log),
	})

	docs.SwaggerInfo.Host = "localhost:" + cfg.Server.Port

	// Global Middlewares
	fiberApp.Use(recover.New())
	fiberApp.Use(middleware.NewSentryMiddleware())
	midtransService := payment.NewMidtransService(cfg, log)

	log.Infof("Initializing R2 Storage with Bucket: %s", cfg.CloudflareR2.Bucket)
	newR2, err := cloudflarer2.NewCloudflareR2(cfg, log)
	if err != nil {
		log.Errorf("Failed to initialize Cloudflare R2: %v", err)
	} else {
		log.Info("Successfully initialized Cloudflare R2 provider")
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Host + ":" + cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	redisCache := cache.NewRedisCache(rdb)

	return &App{
		Config:          cfg,
		Logger:          log,
		DB:              db,
		FiberApp:        fiberApp,
		JWT:             jwtManager,
		Validator:       val,
		MidtransService: midtransService,
		R2:              newR2,
		RedisCache:      redisCache,
		Redis:           rdb,
	}
}

func BuildAppContainer(app *App) *AppContainer {
	wsHub := ws.InitHub()
	// Init Repository
	repo := repository.New(app.DB.GetPool())
	// Init Provider
	storageProvider := provider.NewStorageProvider(app.Logger, app.R2)

	// ActivityLog Module
	activityService := activitylog.NewActivityService(repo, app.Logger)
	activityHandler := activitylog.NewActivityLogHandler(activityService, app.Logger)

	// Auth Module
	authService := auth.NewAuthService(repo, app.Logger, app.Validator, app.JWT, storageProvider, activityService)
	authHandler := auth.NewAuthHandler(authService, app.Logger, app.Config)

	// User Module
	userService := user.NewUserService(repo, app.Logger, app.Validator, activityService, storageProvider)
	userHandler := user.NewUserHandler(userService, app.Logger)

	return &AppContainer{
		Repo:               repo,
		UserHandler:        userHandler,
		ActivityLogHandler: activityHandler,
		AuthHandler:        authHandler,
		WSHub:              wsHub,
	}
}

func StartServer(app *App) {
	SetupMiddleware(app)
	container := BuildAppContainer(app)

	SetupRoutes(app, container)

	app.Logger.Infof("Starting app on port %s...", app.Config.Server.Port)
	if err := app.FiberApp.Listen(":" + app.Config.Server.Port); err != nil {
		app.Logger.Fatalf("Error starting app: %v", err)
	}
}

func SetupMiddleware(app *App) {
	origins := strings.TrimSpace(app.Config.Server.CorsAllowOrigins)

	if origins != "" {
		app.FiberApp.Use(cors.New(cors.Config{
			AllowOrigins:     strings.Split(origins, ","),
			AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
			ExposeHeaders:    []string{"Content-Length", "Access-Control-Allow-Origin", "Access-Control-Allow-Headers", "Access-Control-Allow-Methods"},
			AllowCredentials: true,
			MaxAge:           300,
		}))
	}

	app.FiberApp.Use(fiberlog.New())
	app.FiberApp.Use(recover.New())

	app.FiberApp.Get("/swagger/*", swagger.New(
		swagger.Config{
			URL:                    "/swagger/doc.json",
			CustomScript:           template.JS(swaggerScript),
			ShowExtensions:         true,
			DisplayRequestDuration: true,
		}))

	app.Logger.Infof("Swagger UI available at http://localhost:%s/swagger/index.html", app.Config.Server.Port)
}

func Cleanup(app *App) {
	if app.DB != nil {
		app.DB.Close()
	}
}

func WaitForShutdown(app *App) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	app.Logger.Info("Shutting down app...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.FiberApp.ShutdownWithContext(ctx); err != nil {
		app.Logger.Fatalf("Server shutdown failed: %v", err)
	}
}

func CustomErrorHandler(log logger.ILogger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {

		// 1. Validation error
		var valErr *validator.ValidationErrors
		if errors.As(err, &valErr) {
			log.Warnf("[Validate] path=%s method=%s errors=%v", c.Path(), c.Method(), valErr.Errors)
			return c.Status(fiber.StatusBadRequest).JSON(common.ResponseValidate{
				Code:    fiber.StatusBadRequest,
				Message: "Validation Failed",
				Errors:  valErr.Errors,
			})
		}

		// 2. App error
		var appErr *exception.AppError
		if errors.As(err, &appErr) {
			log.Warnf("[AppError] path=%s method=%s code=%d message=%s", c.Path(), c.Method(), appErr.Code, appErr.Message)
			return c.Status(appErr.Code).JSON(common.ResponseError{
				Code:    appErr.Code,
				Message: appErr.Message,
				Error:   fmt.Sprintf("%v", appErr.Errors),
			})
		}

		// 3. Fiber error
		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			log.Warnf("[FiberError] path=%s method=%s code=%d message=%s", c.Path(), c.Method(), fiberErr.Code, fiberErr.Message)
			return c.Status(fiberErr.Code).JSON(common.ResponseError{
				Code:    fiberErr.Code,
				Message: fiberErr.Message,
			})
		}

		// 4. Unexpected error
		log.Errorf("[ErrorHandler] path=%s method=%s error=%v", c.Path(), c.Method(), err)
		return c.Status(fiber.StatusInternalServerError).JSON(common.ResponseError{
			Code:    fiber.StatusInternalServerError,
			Message: "Internal Server Error",
		})
	}
}
