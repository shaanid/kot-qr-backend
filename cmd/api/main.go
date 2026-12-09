/**
 * Command api starts the HTTP server.
 * Run it with `make run`.
 */
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"kot-qr-backend/internal/config"
	"kot-qr-backend/internal/database"
	"kot-qr-backend/internal/platform/token"
	"kot-qr-backend/internal/routes"

	"github.com/gin-gonic/gin"
)

/**
 * main loads the config, connects to the database, starts the server
 * and stops it cleanly on Ctrl+C or SIGTERM.
 */
func main() {
	/**
	 * Read settings from .env and the environment.
	 */
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	/**
	 * Token maker for logins; refuses a missing or short JWT_SECRET.
	 */
	tokens, err := token.NewManager(cfg.JWTSecret, cfg.JWTTTL)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	/**
	 * ctx is cancelled when the process receives Ctrl+C or SIGTERM.
	 */
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	/**
	 * Open the database pool; closed when main returns.
	 */
	db, err := database.Connect(ctx, cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	/**
	 * Set up the router: quiet mode in production, request log and panic recovery.
	 */
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	routes.Register(r, db, tokens)

	/**
	 * Serve in the background so main can wait for the stop signal.
	 */
	srv := &http.Server{Addr: ":" + cfg.AppPort, Handler: r, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		log.Printf("%s listening on %s", cfg.AppName, srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	/**
	 * Wait for the stop signal, then give open requests up to 10s to finish.
	 */
	<-ctx.Done()
	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
