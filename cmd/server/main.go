package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "url-shortener/internal/config"
    "url-shortener/internal/db"
    "url-shortener/internal/handlers"
    "url-shortener/internal/repository"
    "url-shortener/internal/version"
)

func main() {
    cfg := config.Load()
    log.Printf("url-shortener %s (%s)", version.Version, version.Commit)

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    pool, err := db.Connect(ctx, cfg.DatabaseURL)
    if err != nil { log.Fatalf("database connect: %v", err) }
    defer pool.Close()

    if err := db.Migrate(context.Background(), pool); err != nil {
        log.Fatalf("migrate: %v", err)
    }

    repo := repository.NewURLRepository(pool, cfg.HashSalt)
    srv := handlers.NewServer(repo, cfg.BaseURL)

    httpSrv := &http.Server{
        Addr:         ":" + cfg.Port,
        Handler:      srv.Router(),
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    go func() {
        log.Printf("listening on :%s", cfg.Port)
        if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("server: %v", err)
        }
    }()

    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
    <-sigCh
    log.Println("shutting down...")
    ctxShut, cancel2 := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel2()
    if err := httpSrv.Shutdown(ctxShut); err != nil {
        log.Printf("shutdown error: %v", err)
    }
    log.Println("bye")
}
