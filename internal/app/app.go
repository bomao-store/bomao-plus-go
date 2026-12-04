// Package app wires configuration, infrastructure and the HTTP server.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bomaos-admin-api-go/internal/cache"
	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/handler"
	"bomaos-admin-api-go/internal/integration"
	"bomaos-admin-api-go/internal/repo"
	"bomaos-admin-api-go/internal/router"
	"bomaos-admin-api-go/internal/service"
	"bomaos-admin-api-go/internal/storage"
	"bomaos-admin-api-go/internal/worker"
)

func Run(cfg *config.Config, migrateOnly bool) error {
	loc := config.Location()
	time.Local = loc
	storage.SetMaxUploadSize(int64(cfg.App.FileMaxUploadMB) << 20)

	store, err := repo.Open(cfg, loc)
	if err != nil {
		return err
	}
	defer store.Close()

	if err := repo.InitializeSchemaIfNeeded(store, cfg, loc); err != nil {
		return fmt.Errorf("initialize base schema: %w", err)
	}
	if err := repo.EnsurePhysicalShippingSchema(store.DB); err != nil {
		return fmt.Errorf("ensure physical shipping schema: %w", err)
	}
	if err := repo.EnsureRebateIntegritySchema(store.DB); err != nil {
		return fmt.Errorf("ensure rebate integrity schema: %w", err)
	}
	if err := repo.EnsureResellerSchema(store.DB); err != nil {
		return fmt.Errorf("ensure reseller schema: %w", err)
	}
	if err := repo.EnsureIntegrationSchema(store.DB); err != nil {
		return fmt.Errorf("ensure integration schema: %w", err)
	}
	if err := repo.EnsureIndexNowSchema(store.DB); err != nil {
		return fmt.Errorf("ensure indexnow schema: %w", err)
	}
	if err := repo.EnsureProductSkuSchema(store.DB); err != nil {
		return fmt.Errorf("ensure product sku schema: %w", err)
	}
	if err := repo.EnsureAISchema(store.DB); err != nil {
		return fmt.Errorf("ensure ai schema: %w", err)
	}
	if err := repo.EnsureFeatureSchema(store.DB); err != nil {
		return fmt.Errorf("ensure feature schema: %w", err)
	}
	if err := repo.EnsureStockLockSchema(store.DB); err != nil {
		return fmt.Errorf("ensure stock lock schema: %w", err)
	}
	if err := repo.EnsureHomeDisplaySchema(store.DB); err != nil {
		return fmt.Errorf("ensure home display schema: %w", err)
	}
	if err := repo.EnsureCardScreenMenuRemoved(store.DB); err != nil {
		return fmt.Errorf("remove card screen menu: %w", err)
	}
	if err := repo.EnsureFileRecordSchema(store.DB); err != nil {
		return fmt.Errorf("ensure file record schema: %w", err)
	}
	if err := repo.EnsureHotProductSchema(store.DB); err != nil {
		return fmt.Errorf("ensure hot product schema: %w", err)
	}
	if migrateOnly {
		slog.Info("additive migrations applied; physical shipping, reseller, integration, indexnow, product sku, AI and stock lock schemas are ready")
		return nil
	}

	redisClient := cache.New(cfg)
	defer redisClient.Close()
	pingCtx, cancelPing := context.WithTimeout(context.Background(), 3*time.Second)
	if err := redisClient.Ping(pingCtx); err != nil {
		slog.Warn("redis is not reachable; verification codes and locks will fail", "error", err)
	}
	cancelPing()

	svc := service.New(cfg, store, redisClient)
	appCtx, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()

	svc.IndexNow.StartScheduler(appCtx)

	expiryWorker := worker.NewPackageExpiry(store.DB, redisClient)
	expiryWorker.Start(appCtx)

	settlementWorker := worker.NewResellerSettlement(store.DB, redisClient)
	settlementWorker.Start(appCtx)

	integrationService := integration.New(cfg, store.DB)
	integrationWorker := worker.NewIntegration(store.DB, redisClient, integrationService)
	integrationWorker.Start(appCtx)

	stockLockWorker := worker.NewStockLockRelease(store.DB, redisClient)
	stockLockWorker.Start(appCtx)

	h := handler.New(svc, cfg)
	engine := router.New(cfg, svc, h)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           engine,
		ReadHeaderTimeout: 15 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("server started", "port", cfg.Server.Port, "mode", cfg.Server.Mode)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-serverErrors:
		return err
	case sig := <-stop:
		slog.Info("shutting down", "signal", sig.String())
	}
	cancelApp()
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelShutdown()
	return server.Shutdown(shutdownCtx)
}
