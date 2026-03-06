package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"github.com/joho/godotenv"

	"quick-poll/db"
	"quick-poll/handler"
	"quick-poll/middleware"
	"quick-poll/repo"
)

func main() {
	godotenv.Load("../.env", ".env")

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx := context.Background()

	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	pollRepo := repo.NewPollRepo(pool)
	pollHandler := handler.NewPollHandler(pollRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/polls", pollHandler.CreatePoll)
	mux.HandleFunc("GET /api/polls/{slug}", pollHandler.GetPoll)
	mux.HandleFunc("POST /api/polls/{slug}/vote", pollHandler.CastVote)
	mux.HandleFunc("GET /api/polls/{slug}/results", pollHandler.GetResults)

	rateLimiter := middleware.NewRateLimiter(10, 20)
	var h http.Handler = mux
	h = rateLimiter.Middleware(h)
	h = middleware.CORS(h)
	h = middleware.Logging(h)

	// Lambda mode: wrap the handler with the Lambda adapter
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		lambda.Start(httpadapter.NewV2(h).ProxyWithContext)
		return
	}

	// Local mode: run as a normal HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      h,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("server listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Println("server stopped")
}
