package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/mycams/mycams/internal/api"
	"github.com/mycams/mycams/internal/auth"
	"github.com/mycams/mycams/internal/config"
	"github.com/mycams/mycams/internal/crypto"
	"github.com/mycams/mycams/internal/db"
	"github.com/mycams/mycams/internal/media"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer store.Close()

	if err := store.RunMigrations(ctx); err != nil {
		log.Fatalf("database migrations failed: %v", err)
	}

	cipher := crypto.NewCipher(cfg.AppSecret)
	sessions := auth.NewSessionManager(cfg.AppSecret, cfg.CookieSecure)
	go2rtc := media.NewGo2RTCClient(cfg.Go2RTCURL)

	go go2rtc.SyncAllCameras(ctx, store, cipher)
	go runHealthWorker(ctx, store)

	srv := api.NewServer(store, cipher, sessions, go2rtc, cfg.StaticDir, cfg.LANSubnet)
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      0, // Required for long-lived WebSocket MSE streaming
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("MyCams listening on :%s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down MyCams...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}

func runHealthWorker(ctx context.Context, store *db.Store) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	checkOnce := func() {
		cams, err := store.ListEnabledCameras(ctx)
		if err != nil {
			return
		}
		for _, cam := range cams {
			if ctx.Err() != nil {
				return
			}
			if cam.StreamProtocol == "tuya" || cam.Host == "" {
				continue
			}
			port := cam.Port
			if port <= 0 {
				if cam.StreamProtocol == "dvrip" {
					port = 34567
				} else {
					port = 554
				}
			}
			conn, err := net.DialTimeout("tcp", net.JoinHostPort(cam.Host, strconv.Itoa(port)), 1500*time.Millisecond)
			if err == nil {
				_ = conn.Close()
				now := time.Now()
				_ = store.UpdateCameraStatus(ctx, cam.ID, "online", &now)
			} else {
				_ = store.UpdateCameraStatus(ctx, cam.ID, "offline", nil)
			}
		}

		nvrs, nerr := store.ListEnabledNVRs(ctx)
		if nerr != nil {
			return
		}
		for _, nvr := range nvrs {
			if ctx.Err() != nil {
				return
			}
			if nvr.Host == "" {
				continue
			}
			port := nvr.Port
			if port <= 0 {
				if nvr.Protocol == "dvrip" {
					port = 34567
				} else {
					port = 554
				}
			}
			conn, err := net.DialTimeout("tcp", net.JoinHostPort(nvr.Host, strconv.Itoa(port)), 1500*time.Millisecond)
			if err == nil {
				_ = conn.Close()
				now := time.Now()
				_ = store.UpdateNVRStatusAndInfo(ctx, nvr.ID, "online", 0, nil, &now)
			} else {
				_ = store.UpdateNVRStatusAndInfo(ctx, nvr.ID, "offline", 0, nil, nil)
			}
		}
	}

	select {
	case <-ctx.Done():
		return
	case <-time.After(5 * time.Second):
		checkOnce()
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			checkOnce()
		}
	}
}
