// Command api es el punto de entrada de la API REST de monitoreo de flotas.
//
// El servidor arranca aunque PostgreSQL no este disponible: las conexiones son
// perezosas y los endpoints de negocio responden 503 con una pista accionable
// hasta que se importe el esquema (schema.sql) y se configure DATABASE_URL.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend/internal/application"
	"backend/internal/infrastructure/postgres"
	"backend/internal/infrastructure/security"
	"backend/internal/interfaces/httpapi"
	"backend/internal/platform/config"
	"backend/internal/platform/logger"
)

func main() {
	if err := run(); err != nil {
		// El logger puede no existir todavia si fallo la configuracion.
		fmt.Fprintf(os.Stderr, "error fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	envFile := flag.String("env", ".env", "ruta del archivo .env (opcional)")
	flag.Parse()

	cfg, err := config.Load(*envFile)
	if err != nil {
		return err
	}

	log := logger.New(cfg.App.LogLevel, cfg.App.Env)
	log.Info("iniciando api de monitoreo de flotas",
		slog.String("env", cfg.App.Env),
		slog.String("port", cfg.HTTP.Port))

	// --- Infraestructura ---
	db, err := postgres.New(cfg.DB)
	if err != nil {
		return err
	}
	defer db.Close()

	if !db.Configured() {
		log.Warn("DATABASE_URL no configurado: los endpoints de negocio responderan 503",
			slog.String("accion", "define DATABASE_URL en .env e importa schema.sql"))
	} else {
		// Sonda informativa: no impide el arranque.
		ctx, cancel := context.WithTimeout(context.Background(), cfg.DB.PingTimeout)
		if err := db.Ping(ctx); err != nil {
			log.Warn("base de datos no disponible al arrancar; la api sigue activa",
				slog.Any("error", err))
		} else {
			log.Info("conexion con la base de datos verificada")
		}
		cancel()
	}

	companyRepo := postgres.NewCompanyRepository(db)
	userRepo := postgres.NewUserRepository(db)
	vehicleRepo := postgres.NewVehicleRepository(db)

	hasher := security.NewBcryptHasher(0)
	tokens := security.NewJWTIssuer(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.TTL)

	// --- Casos de uso ---
	authService := application.NewAuthService(companyRepo, userRepo, db, hasher, tokens)
	companyService := application.NewCompanyService(companyRepo)
	vehicleService := application.NewVehicleService(vehicleRepo)

	// --- Capa HTTP ---
	apiServer := httpapi.NewServer(httpapi.Deps{
		Logger:      log,
		Auth:        authService,
		Companies:   companyService,
		Vehicles:    vehicleService,
		Health:      db,
		Tokens:      tokens,
		PingTimeout: cfg.DB.PingTimeout,
		MaxBodyByte: cfg.HTTP.MaxBodyBytes,
		CORSOrigins: cfg.CORS.AllowedOrigins,

		CORSAllowCredentials:    cfg.CORS.AllowCredentials,
		CORSAllowPrivateNetwork: cfg.CORS.AllowPrivateNetwork,
	})

	srv := &http.Server{
		Addr:              cfg.HTTP.Addr(),
		Handler:           apiServer.Handler(),
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		ReadHeaderTimeout: cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
	}

	// --- Arranque y apagado ordenado ---
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		log.Info("servidor http escuchando", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("servidor http: %w", err)
	case <-ctx.Done():
		log.Info("senial de apagado recibida, cerrando servidor")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("apagado ordenado: %w", err)
	}

	log.Info("servidor detenido correctamente")
	return nil
}
