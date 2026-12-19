package main

import (
	"context"
	adminhandler "github.com/abzalsag/fibonacci/internal/handler/http/admin"
	dealsHandler "github.com/abzalsag/fibonacci/internal/handler/http/deals"
	discoveryhandler "github.com/abzalsag/fibonacci/internal/handler/http/discovery"
	engagementhandler "github.com/abzalsag/fibonacci/internal/handler/http/engagement"
	extrashandler "github.com/abzalsag/fibonacci/internal/handler/http/extras"
	growthhandler "github.com/abzalsag/fibonacci/internal/handler/http/growth"
	operationshandler "github.com/abzalsag/fibonacci/internal/handler/http/operations"
	qahandler "github.com/abzalsag/fibonacci/internal/handler/http/qa"
	reviewshandler "github.com/abzalsag/fibonacci/internal/handler/http/reviews"
	discoveryrepo "github.com/abzalsag/fibonacci/internal/repository/postgres"
	engagementrepo "github.com/abzalsag/fibonacci/internal/repository/postgres"
	operationsrepo "github.com/abzalsag/fibonacci/internal/repository/postgres"
	discoveryservice "github.com/abzalsag/fibonacci/internal/service"
	engagementservice "github.com/abzalsag/fibonacci/internal/service"
	operationsservice "github.com/abzalsag/fibonacci/internal/service"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abzalsag/fibonacci/internal/config"
	activityhandler "github.com/abzalsag/fibonacci/internal/handler/http/activity"
	analyticshandler "github.com/abzalsag/fibonacci/internal/handler/http/analytics"
	authhandler "github.com/abzalsag/fibonacci/internal/handler/http/auth"
	cataloghandler "github.com/abzalsag/fibonacci/internal/handler/http/catalog"
	comparisonhandler "github.com/abzalsag/fibonacci/internal/handler/http/comparison"
	featureshandler "github.com/abzalsag/fibonacci/internal/handler/http/features"
	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	notificationshandler "github.com/abzalsag/fibonacci/internal/handler/http/notifications"
	productimages "github.com/abzalsag/fibonacci/internal/handler/http/productimages"
	recommendationshandler "github.com/abzalsag/fibonacci/internal/handler/http/recommendations"
	searchhandler "github.com/abzalsag/fibonacci/internal/handler/http/search"
	storeanalyticshandler "github.com/abzalsag/fibonacci/internal/handler/http/storeanalytics"
	swaggerdocs "github.com/abzalsag/fibonacci/internal/handler/http/swagger"
	"github.com/abzalsag/fibonacci/internal/platform/database"
	"github.com/abzalsag/fibonacci/internal/platform/objectstorage"
	redisplatform "github.com/abzalsag/fibonacci/internal/platform/redis"
	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env файлы табылмады")
	}
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config қатесі: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.NewPostgres(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("PostgreSQL қатесі: %v", err)
	}
	defer pool.Close()

	redisClient, err := redisplatform.NewClient(cfg.Redis)
	if err != nil {
		log.Fatalf("Redis қатесі: %v", err)
	}
	defer redisClient.Close()

	minioCtx, minioCancel := context.WithTimeout(context.Background(), 10*time.Second)
	imageStorage, err := objectstorage.NewMinIO(minioCtx, cfg.MinIO)
	minioCancel()
	if err != nil {
		log.Fatalf("MinIO қатесі: %v", err)
	}

	userRepository := postgres.NewUserRepository(pool)
	authService := service.NewAuthService(userRepository, cfg.JWTSecret)
	authHandler := authhandler.NewHandler(authService, userRepository)

	catalogRepository := postgres.NewCatalogRepository(pool)
	catalogCache := redisplatform.NewCache(redisClient)
	catalogService := service.NewCatalogService(catalogRepository, catalogCache)

	featuresRepository := postgres.NewFeaturesRepository(pool)
	featuresService := service.NewFeaturesService(featuresRepository)

	notificationsRepository := postgres.NewNotificationsRepository(pool)
	notificationsService := service.NewNotificationsService(notificationsRepository)
	notificationsHandler := notificationshandler.NewHandler(notificationsService)

	recommendationsRepository := postgres.NewRecommendationsRepository(pool)
	recommendationsService := service.NewRecommendationsService(recommendationsRepository)
	recommendationsHandler := recommendationshandler.NewHandler(recommendationsService)
	analyticsRepository := postgres.NewAnalyticsRepository(pool)
	analyticsService := service.NewAnalyticsService(analyticsRepository)
	analyticsHandler := analyticshandler.NewHandler(analyticsService)
	comparisonRepository := postgres.NewComparisonRepository(pool)
	comparisonService := service.NewComparisonService(comparisonRepository)
	comparisonHandler := comparisonhandler.NewHandler(comparisonService)
	searchRepository := postgres.NewSearchRepository(pool)
	searchService := service.NewSearchService(searchRepository, catalogCache)
	searchHandler := searchhandler.NewHandler(searchService)
	activityRepository := postgres.NewActivityRepository(pool)
	activityService := service.NewActivityService(activityRepository)
	activityHandler := activityhandler.NewHandler(activityService)
	storeAnalyticsRepository := postgres.NewStoreAnalyticsRepository(pool)
	storeAnalyticsService := service.NewStoreAnalyticsService(storeAnalyticsRepository)
	storeAnalyticsHandler := storeanalyticshandler.NewHandler(storeAnalyticsService)

	mux := http.NewServeMux()
	registerLeo(mux, searchRepository)

	// API documentation
	swaggerdocs.RegisterRoutes(mux)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","service":"fibonacci-api"}`))
	})

	mux.Handle("GET /metrics", promhttp.Handler())

	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)

	protected := middleware.Authenticate(cfg.JWTSecret)
	checkout(mux, pool, protected)

	mux.Handle(
		"GET /api/v1/users/me",
		protected(http.HandlerFunc(authHandler.CurrentUser)),
	)

	cataloghandler.RegisterRoutes(mux, catalogService)
	productImageHandler := productimages.NewHandler(catalogRepository, imageStorage, catalogCache)
	productimages.RegisterRoutes(mux, productImageHandler, protected)
	featureshandler.RegisterRoutes(mux, featuresService, protected)
	notificationshandler.RegisterRoutes(mux, notificationsHandler, protected)
	recommendationshandler.RegisterRoutes(mux, recommendationsHandler, protected)
	analyticshandler.RegisterRoutes(mux, analyticsHandler)
	comparisonhandler.RegisterRoutes(mux, comparisonHandler)
	searchhandler.RegisterRoutes(mux, searchHandler)
	activityhandler.RegisterRoutes(mux, activityHandler, protected)

	adminRepository := postgres.NewAdminRepository(pool)
	adminService := service.NewAdminService(adminRepository)
	adminHandler := adminhandler.NewHandler(adminService)
	adminhandler.RegisterRoutes(mux, adminHandler, protected)

	dealsRepository := postgres.NewDealsRepository(pool)
	dealsService := service.NewDealsService(dealsRepository)
	dealsHandlerInstance := dealsHandler.NewHandler(dealsService)
	dealsHandler.RegisterRoutes(mux, dealsHandlerInstance)

	reviewsRepository := postgres.NewReviewsRepository(pool)
	reviewsService := service.NewReviewsService(reviewsRepository)
	reviewsHandler := reviewshandler.NewHandler(reviewsService)
	reviewshandler.RegisterRoutes(mux, reviewsHandler, protected)

	qaRepository := postgres.NewQARepository(pool)
	qaService := service.NewQAService(qaRepository)
	qaHandler := qahandler.NewHandler(qaService)
	qahandler.RegisterRoutes(mux, qaHandler, protected)

	extrasRepository := postgres.NewExtrasRepository(pool)
	extrasService := service.NewExtrasService(extrasRepository)
	extrasHandler := extrashandler.NewHandler(extrasService)
	extrashandler.RegisterRoutes(mux, extrasHandler, protected)

	growthRepository := postgres.NewGrowthRepository(pool)
	growthService := service.NewGrowthService(growthRepository)
	growthHandler := growthhandler.NewHandler(growthService)
	growthhandler.RegisterRoutes(mux, growthHandler, protected)

	discoveryRepository := discoveryrepo.NewDiscoveryRepository(pool)
	discoveryService := discoveryservice.NewDiscoveryService(discoveryRepository)
	discoveryHandler := discoveryhandler.NewHandler(discoveryService)
	discoveryhandler.RegisterRoutes(mux, discoveryHandler)

	operationsRepository := operationsrepo.NewOperationsRepository(pool)
	operationsService := operationsservice.NewOperationsService(operationsRepository)
	operationsHandler := operationshandler.NewHandler(operationsService)
	operationshandler.RegisterRoutes(mux, operationsHandler, protected)

	engagementRepository := engagementrepo.NewEngagementRepository(pool)
	engagementService := engagementservice.NewEngagementService(engagementRepository)
	engagementHandler := engagementhandler.NewHandler(engagementService)
	engagementhandler.RegisterRoutes(mux, engagementHandler, protected)
	storeanalyticshandler.RegisterRoutes(mux, storeAnalyticsHandler)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErr := make(chan error, 1)

	go func() {
		log.Printf("Fibonacci API іске қосылды: %s", cfg.HTTPAddr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP қатесі: %v", err)
		}
	case <-serverCtx.Done():
		log.Println("API тоқтатылуда")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Shutdown қатесі: %v", err)
	}
}
