package app

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"

	"doctor-service/internal/cache"
	"doctor-service/internal/event"
	"doctor-service/internal/middleware"
	"doctor-service/internal/repository"
	transportgrpc "doctor-service/internal/transport/grpc"
	"doctor-service/internal/usecase"
	doctorpb "doctor-service/proto"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type App struct {
	grpcServer *grpc.Server
	listener   net.Listener
	db         *sql.DB
	publisher  *event.NATSPublisher
	cache      cache.CacheRepository
}

func NewApp(dbURL, natsURL, redisURL, grpcPort string) (*App, error) {
	// Connect to PostgreSQL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	log.Println("Connected to PostgreSQL")

	// Run migrations
	if err := runMigrations(db, dbURL); err != nil {
		log.Printf("Migration warning: %v", err)
	}

	// Connect to Redis (optional - log warning but don't fail)
	var cacheRepo cache.CacheRepository
	cacheTTL := getCacheTTL()

	redisCache, err := cache.NewRedisCache(redisURL)
	if err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v. Caching disabled.", err)
		cacheRepo = nil
	} else {
		log.Println("Connected to Redis")
		cacheRepo = redisCache
	}

	// Connect to NATS
	publisher, err := event.NewNATSPublisher(natsURL)
	if err != nil {
		log.Printf("Warning: Failed to connect to NATS: %v", err)
	}

	// Initialize repository with cache
	var doctorRepo repository.DoctorRepository
	if cacheRepo != nil {
		doctorRepo = repository.NewCachedDoctorRepository(db, cacheRepo, cacheTTL)
		log.Println("Using cached doctor repository")
	} else {
		doctorRepo = repository.NewDoctorRepository(db)
		log.Println("Using standard doctor repository (no cache)")
	}

	// Initialize use case
	doctorUseCase := usecase.NewDoctorUseCase(doctorRepo, publisher)

	// Setup rate limiter interceptor
	rateLimiter, err := middleware.NewRateLimiter(redisURL, getRateLimit())
	if err != nil {
		log.Printf("Warning: Failed to create rate limiter: %v", err)
	}

	// Initialize gRPC server with interceptors
	var grpcServer *grpc.Server
	if rateLimiter != nil {
		grpcServer = grpc.NewServer(
			grpc.UnaryInterceptor(rateLimiter.UnaryInterceptor()),
		)
	} else {
		grpcServer = grpc.NewServer()
	}

	doctorServer := transportgrpc.NewDoctorServer(doctorUseCase)
	doctorpb.RegisterDoctorServiceServer(grpcServer, doctorServer)
	reflection.Register(grpcServer)

	// Create listener
	listener, err := net.Listen("tcp", grpcPort)
	if err != nil {
		return nil, err
	}

	return &App{
		grpcServer: grpcServer,
		listener:   listener,
		db:         db,
		publisher:  publisher,
		cache:      cacheRepo,
	}, nil
}

func getCacheTTL() int {
	ttl := 60 // default 60 seconds
	if ttlStr := os.Getenv("CACHE_TTL_SECONDS"); ttlStr != "" {
		if val, err := strconv.Atoi(ttlStr); err == nil {
			ttl = val
		}
	}
	return ttl
}

func getRateLimit() int {
	limit := 100 // default 100 RPM
	if limitStr := os.Getenv("RATE_LIMIT_RPM"); limitStr != "" {
		if val, err := strconv.Atoi(limitStr); err == nil {
			limit = val
		}
	}
	return limit
}

func runMigrations(db *sql.DB, dbURL string) error {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return err
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://./migrations",
		"postgres",
		driver,
	)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}

	log.Println("Migrations completed successfully")
	return nil
}

func (a *App) Run() error {
	return a.grpcServer.Serve(a.listener)
}

func (a *App) Stop() {
	a.grpcServer.GracefulStop()
	if a.db != nil {
		a.db.Close()
	}
	if a.publisher != nil {
		a.publisher.Close()
	}
}
