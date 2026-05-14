package app

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"

	"appointment-service/internal/cache"
	"appointment-service/internal/client"
	"appointment-service/internal/event"
	"appointment-service/internal/middleware"
	"appointment-service/internal/repository"
	transportgrpc "appointment-service/internal/transport/grpc"
	"appointment-service/internal/usecase"
	appointmentpb "appointment-service/proto"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

type App struct {
	grpcServer *grpc.Server
	listener   net.Listener
	db         *sql.DB
	conn       *grpc.ClientConn
	publisher  *event.NATSPublisher
	cache      cache.CacheRepository
}

func NewApp(dbURL, natsURL, redisURL, grpcPort, doctorServiceAddr string) (*App, error) {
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

	// Connect to Doctor Service
	conn, err := grpc.Dial(doctorServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to doctor service: %w", err)
	}
	log.Println("Connected to Doctor Service at", doctorServiceAddr)

	// Create Doctor Service client
	doctorGRPCClient := client.NewGRPCDoctorClient(conn)

	// Initialize repository with cache
	var appointmentRepo repository.AppointmentRepository
	if cacheRepo != nil {
		appointmentRepo = repository.NewCachedAppointmentRepository(db, cacheRepo, cacheTTL)
		log.Println("Using cached appointment repository")
	} else {
		appointmentRepo = repository.NewAppointmentRepository(db)
		log.Println("Using standard appointment repository (no cache)")
	}

	// Initialize use case
	appointmentUseCase := usecase.NewAppointmentUseCase(appointmentRepo, doctorGRPCClient, publisher)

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

	appointmentServer := transportgrpc.NewAppointmentServer(appointmentUseCase)
	appointmentpb.RegisterAppointmentServiceServer(grpcServer, appointmentServer)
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
		conn:       conn,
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
	if a.conn != nil {
		a.conn.Close()
	}
	if a.publisher != nil {
		a.publisher.Close()
	}
}
