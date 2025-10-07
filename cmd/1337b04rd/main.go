package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"1337b04rd/helper"
	"1337b04rd/internal/adapters/http/handlers"
	"1337b04rd/internal/adapters/repositories/postgres"
	"1337b04rd/internal/adapters/storage"
	"1337b04rd/internal/config"
	"1337b04rd/internal/core/services"
)

func main() {
	port := flag.Int("port", 8080, "Listening port number")
	help := flag.Bool("help", false, "Show help")
	flag.Parse()

	if *help {
		helper.PrintUsage()
		return
	}

	db := config.ConnectPostgres()
	defer db.Close()

	cfg := config.LoadConfig()

	postImageStorage := storage.NewS3Storage(cfg.S3Endpoint, cfg.S3BucketPosts, cfg.S3BucketComments)

	slog.Info("S3 Storage initialized",
		"endpoint", cfg.S3Endpoint,
		"postsBucket", cfg.S3BucketPosts,
		"commentsBucket", cfg.S3BucketComments,
	)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	userRepo := postgres.NewUserRepo(db, logger)
	userService := services.NewUserService(userRepo, logger)

	postRepo := postgres.NewpostRepo(db)
	postService := services.NewPostService(postRepo)
	postService.StartArchiveWorker(context.Background())
	postHandler := handlers.NewPostHandler(postService, postImageStorage)

	commentRepo := postgres.NewCommentRepo(db)
	commentService := services.NewCommentService(commentRepo)
	commentHandler := handlers.NewCommentHandler(commentService, userService, postImageStorage)

	pageHandler := handlers.NewPageHandler(userService, postService, commentService)

	mux := http.NewServeMux()
	config.SetupRoutes(mux, pageHandler, postHandler, commentHandler, userService)

	if *port < 1 || *port > 65535 {
		log.Fatal("Invalid port number")
	}

	addr := fmt.Sprintf(":%d", *port)

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	go func() {
		log.Printf("🚀 1337b04rd server is running on: %s\n", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Graceful shutdown failed: %v", err)
	}

	log.Println("Server exited gracefully")
}
