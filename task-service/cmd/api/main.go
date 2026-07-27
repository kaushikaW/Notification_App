package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"journal_app/internal/config"
	"journal_app/internal/database"
	"journal_app/internal/docs"
	"journal_app/internal/task"
	"journal_app/internal/user"
)

func main() {

	cfg := config.Load()


	// Database connection
	db, err := database.NewPostgresConnection(database.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
	})

	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	defer db.Close()

	log.Println("database connected")



	// Auth/User service client
	//
	// Task service uses this client to communicate with
	// Auth service for user information.
	userClient := user.NewClient(
		cfg.AuthServiceURL,
	)



	// Dependency injection chain:
	//
	// User Client
	//       |
	//       v
	// Task Service
	//       |
	//       v
	// Task Handler
	//
	taskRepository := task.NewTaskRepository(db)

	taskService := task.NewTaskService(
		taskRepository,
		userClient,
	)

	taskHandler := task.NewTaskHandler(
		taskService,
	)



	router := chi.NewRouter()


	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))


	router.Use(cors.Handler(cors.Options{

		AllowedOrigins: []string{"*"},

		AllowedMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},

		AllowedHeaders: []string{
			"Accept",
			"Content-Type",
			"Authorization",
		},

		AllowCredentials: false,

		MaxAge: 300,
	}))



	// Health check
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {

		ctx, cancel := context.WithTimeout(
			r.Context(),
			2*time.Second,
		)

		defer cancel()


		if err := db.PingContext(ctx); err != nil {

			w.WriteHeader(
				http.StatusServiceUnavailable,
			)

			_, _ = w.Write(
				[]byte("db unavailable"),
			)

			return
		}


		w.WriteHeader(
			http.StatusOK,
		)

		_, _ = w.Write(
			[]byte("ok"),
		)
	})



	// Swagger documentation
	router.Get(
		"/docs/openapi.yaml",
		func(w http.ResponseWriter, r *http.Request) {

			http.ServeFileFS(
				w,
				r,
				docs.OpenAPISpecFS(),
				"openapi.yaml",
			)
		},
	)


	router.Get(
		"/swagger/*",
		func(w http.ResponseWriter, r *http.Request) {

			docs.SwaggerUIHandler().ServeHTTP(
				w,
				r,
			)
		},
	)



	// Protected task routes
	//
	// JWT middleware:
	// - validates token
	// - extracts user claims
	// - stores user information in request context
	router.Mount(
		"/tasks",
		task.TaskRoutes(
			taskHandler,
			cfg.JWTSecret,
		),
	)



	server := &http.Server{

		Addr: ":" + cfg.AppPort,

		Handler: router,

		ReadTimeout: 15 * time.Second,

		WriteTimeout: 15 * time.Second,

		IdleTimeout: 60 * time.Second,
	}



	go func() {

		log.Printf(
			"starting server on port %s",
			cfg.AppPort,
		)


		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {

			log.Fatalf(
				"server error: %v",
				err,
			)
		}

	}()



	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		os.Interrupt,
		syscall.SIGTERM,
	)


	<-quit


	log.Println(
		"shutting down server...",
	)



	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()



	if err := server.Shutdown(ctx); err != nil {

		log.Fatalf(
			"server forced to shutdown: %v",
			err,
		)
	}


	log.Println(
		"server stopped",
	)
}