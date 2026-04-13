package server

import (
	"context"
	"fmt"
	"image-processing-service/db/dbgen"
	"image-processing-service/handlers"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func StartServer(port string, origin string) {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	connstr := os.Getenv("DB_URL")
	if connstr == "" {
		log.Fatal("DB_URL environment variable not set")
	}

	conectdb, cancelConnect := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelConnect()

	db, err := pgxpool.New(conectdb, connstr)
	if err != nil {
		log.Fatalf("Error connecting to data base: %v", err)
	}
	queries := dbgen.New(db)
	defer db.Close()

	/////
	mux := setupRoutes(queries)

	var wg = sync.WaitGroup{}

	addr := fmt.Sprintf(":%s", port)
	srv := &http.Server{
		Addr:    addr,
		Handler: handlers.CORSMiddleware(mux),
	}

	go func() {
		fmt.Printf("Listening on %s\n", port)
		err := srv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			fmt.Printf("Error starting server: %s\n", err)
		}
	}()

	shutdownCTX, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	if err := srv.Shutdown(shutdownCTX); err != nil {
		fmt.Printf("Error stoping server: %v\n", err)
	}

	wg.Wait()
}

func setupRoutes(queries *dbgen.Queries) *http.ServeMux {
	mux := http.NewServeMux()

	taskQueue := make(chan func(), 100)

	authHandler := &handlers.AuthHandler{Q: queries}
	imageHandler := &handlers.ImageHandler{Q: queries, TaskQueue: taskQueue}

	imageHandler.StartUniversalHandler(3)

	mux.HandleFunc("POST /register", authHandler.HandleRegister)
	mux.HandleFunc("POST /login", authHandler.HandleLogin)

	//with middleware
	mux.Handle("POST /images", handlers.AuthMiddleware(http.HandlerFunc(imageHandler.HandleUpload)))
	mux.Handle("GET /images/{id}", handlers.AuthMiddleware(http.HandlerFunc(imageHandler.HandleGetIMages)))
	mux.Handle("POST /images/{id}/transform", handlers.AuthMiddleware(http.HandlerFunc(imageHandler.ImageTransform)))
	mux.Handle("GET /images", handlers.AuthMiddleware(http.HandlerFunc(imageHandler.HandleGetListImages)))
	mux.Handle("DELETE /images/{id}", handlers.AuthMiddleware(http.HandlerFunc(imageHandler.HandleDeleteImage)))
	mux.Handle("GET /images/{id}/download", handlers.AuthMiddleware(http.HandlerFunc(imageHandler.HandleDownloadImage)))

	return mux

}
