package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"MyStartApp/internal/infrastructure/config"
	myJWT "MyStartApp/internal/infrastructure/jwt"
	"MyStartApp/internal/infrastructure/postgres"
	"MyStartApp/internal/infrastructure/s3"
	"MyStartApp/internal/repository"
	myHttp "MyStartApp/internal/transport/http"
	"MyStartApp/internal/transport/http/artist"
	"MyStartApp/internal/transport/http/news"
	"MyStartApp/internal/transport/http/payment"
	"MyStartApp/internal/transport/http/user"
	artistServicePCKG "MyStartApp/internal/usecase/artist"
	newsServicePCKG "MyStartApp/internal/usecase/news"
	paymentServicePCKG "MyStartApp/internal/usecase/payment"
	userServicePCKG "MyStartApp/internal/usecase/user"

	"github.com/rs/cors"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "MyStartApp/docs"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				fmt.Printf("PANIC: %v\n", err)
				fmt.Printf("Stack trace: %s\n", debug.Stack())
				myHttp.Error(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// @title           MusiciansAPP API
// @version         1.0
// @description     API MusiciansAPP
// @description     Авторизация через заголовок X-Access-Token: <token>.
// @host            localhost:8080
// @BasePath        /api/v1

// @securityDefinitions.apikey ApiKeyAuth
// @in              header
// @name            X-Access-Token
// @description     Введите "Bearer <access_token>"
func main() {
	cfg := config.MustLoad()

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	logger.Info("starting application SCRapers")

	if err := postgres.Up(cfg.DB.DSN()); err != nil {
		logger.Fatal(
			"migration failed",
			zap.Error(err),
		)
	}

	logger.Info("migrations applied")

	pg, err := postgres.New(cfg.DB)
	if err != nil {
		logger.Fatal(
			"postgres connect failed",
			zap.Error(err),
		)
	}

	defer pg.DB.Close()

	validate := validator.New()

	S3Client, err := s3.New(cfg.S3)
	if err != nil {
		panic(err)
	}

	router := mux.NewRouter()

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders: []string{
			"Content-Type",
			"Authorization",
			"X-Access-Token",
		},
		AllowCredentials: true,
	})
	server := &http.Server{
		Addr:         ":8080",
		Handler:      c.Handler(router),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	userRepo := repository.NewUserRepository(pg.DB, cfg)
	userService := userServicePCKG.NewUserService(userRepo, &cfg.JWT)
	jwtSvc := myJWT.NewJWTService(cfg.JWT.SecretKey)
	userHandler := user.NewHandler(userService, validate, jwtSvc)

	artistRepo := repository.NewArtistRepository(pg.DB)
	bucketURL := fmt.Sprintf("%s/%s", cfg.S3.S3Endpoint, cfg.S3.BucketName)
	artistService := artistServicePCKG.NewService(artistRepo, S3Client, bucketURL)
	artistHandler := artist.NewHandler(artistService, validate, jwtSvc)

	newsRepo := repository.NewNewsRepository(pg.DB)
	newsService := newsServicePCKG.NewService(newsRepo, artistRepo, S3Client, bucketURL)
	newsHandler := news.NewHandler(newsService, validate, jwtSvc)

	paymentRepo := repository.NewPaymentRepository(pg.DB)
	planRepo := repository.NewPlanRepository(pg.DB)
	paymentService := paymentServicePCKG.NewService(
		paymentRepo,
		newsRepo,
		planRepo,
		cfg.Payment.MerchantLogin,
		cfg.Payment.PasswordFirst,
		cfg.Payment.IsTest,
		cfg.Payment.SuccessURL,
		cfg.Payment.FailURL,
	)
	paymentHandler := payment.NewHandler(paymentService, jwtSvc)
	paymentHandler.RegisterRoutes(router)

	userHandler.RegisterRoutes(router)
	artistHandler.RegisterRoutes(router)
	newsHandler.RegisterRoutes(router)
	paymentHandler.RegisterRoutes(router)

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	router.Use(RecoveryMiddleware)

	go func() {
		logger.Info("http server started")

		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			logger.Fatal(
				"http server failed",
				zap.Error(err),
			)
		}
	}()

	stop := make(chan os.Signal, 1)

	signal.Notify(
		stop,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-stop

	logger.Info("shutdown signal received")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error(
			"http shutdown failed",
			zap.Error(err),
		)
	}

	logger.Info("application stopped")
}
