// Package postgres implementa los repositorios del dominio sobre PostgreSQL
// (y TimescaleDB para las series temporales).
//
// El pool se crea de forma perezosa: no se conecta hasta la primera consulta.
// Eso permite que la API arranque aunque la base de datos todavia no exista,
// que es el escenario inicial del proyecto.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"net"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/domain"
	"backend/internal/platform/config"
)

// Querier abstrae lo comun entre el pool y una transaccion.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// DB envuelve el pool de conexiones. El pool puede ser nil cuando no hay
// DATABASE_URL configurado: en ese caso toda operacion devuelve
// domain.ErrStorageUnavailable en lugar de provocar un panic.
type DB struct {
	pool *pgxpool.Pool
}

// txKey identifica la transaccion en curso dentro del context.
type txKey struct{}

// New construye el pool sin establecer conexiones.
// Si no hay cadena de conexion, devuelve un DB inutilizable pero seguro.
func New(cfg config.DB) (*DB, error) {
	if !cfg.Configured() {
		return &DB{}, nil
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL invalida: %w", err)
	}
	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns

	// NewWithConfig no abre conexiones mientras MinConns sea 0.
	pool, err := pgxpool.NewWithConfig(context.Background(), poolCfg)
	if err != nil {
		return nil, fmt.Errorf("creando pool de conexiones: %w", err)
	}
	return &DB{pool: pool}, nil
}

// Configured indica si hay un pool disponible.
func (db *DB) Configured() bool {
	return db != nil && db.pool != nil
}

// Ping verifica la conectividad real con la base de datos.
func (db *DB) Ping(ctx context.Context) error {
	if !db.Configured() {
		return domain.ErrStorageUnavailable
	}
	if err := db.pool.Ping(ctx); err != nil {
		return translateError(err)
	}
	return nil
}

// Close libera el pool.
func (db *DB) Close() {
	if db.Configured() {
		db.pool.Close()
	}
}

// querier devuelve la transaccion en curso o el pool.
func (db *DB) querier(ctx context.Context) (Querier, error) {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx, nil
	}
	if !db.Configured() {
		return nil, domain.ErrStorageUnavailable
	}
	return db.pool, nil
}

// WithinTx ejecuta fn dentro de una transaccion. Los repositorios que reciban
// el context derivado usaran automaticamente esa transaccion.
func (db *DB) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if !db.Configured() {
		return domain.ErrStorageUnavailable
	}
	// Transaccion anidada: se reutiliza la existente.
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return translateError(err)
	}

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			return errors.Join(err, fmt.Errorf("rollback: %w", rbErr))
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return translateError(err)
	}
	return nil
}

// Codigos SQLSTATE relevantes para la traduccion de errores.
const (
	sqlStateUndefinedTable    = "42P01"
	sqlStateUndefinedColumn   = "42703"
	sqlStateUndefinedFunction = "42883"
	sqlStateInvalidSchemaName = "3F000"
	sqlStateUniqueViolation   = "23505"
	sqlStateForeignKey        = "23503"
	sqlStateCheckViolation    = "23514"
	sqlStateNotNullViolation  = "23502"
	sqlStateInvalidCatalog    = "3D000" // la base de datos no existe
	sqlStateInvalidPassword   = "28P01"
	sqlStateInsufficientPriv  = "42501"
	sqlStateTooManyConns      = "53300"
	sqlStateCannotConnectNow  = "57P03"
)

// translateError convierte errores de pgx/PostgreSQL en errores del dominio,
// para que la capa HTTP no tenga que conocer el motor de base de datos.
//
// Distingue explicitamente "no puedo conectarme" y "las tablas no existen":
// ambos son 503 con una pista accionable, no un 500 opaco.
func translateError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case sqlStateUndefinedTable, sqlStateUndefinedColumn, sqlStateUndefinedFunction, sqlStateInvalidSchemaName:
			return fmt.Errorf("%w: falta %q", domain.ErrSchemaNotInitialized, pgErr.TableName+pgErr.ColumnName)
		case sqlStateInvalidCatalog:
			return fmt.Errorf("%w: la base de datos indicada en DATABASE_URL no existe", domain.ErrSchemaNotInitialized)
		case sqlStateUniqueViolation:
			return fmt.Errorf("%w (%s)", domain.ErrAlreadyExists, pgErr.ConstraintName)
		case sqlStateForeignKey:
			return fmt.Errorf("%w: referencia inexistente (%s)", domain.ErrInvalidInput, pgErr.ConstraintName)
		case sqlStateCheckViolation, sqlStateNotNullViolation:
			return fmt.Errorf("%w: %s", domain.ErrInvalidInput, pgErr.ConstraintName)
		case sqlStateInvalidPassword, sqlStateInsufficientPriv, sqlStateTooManyConns, sqlStateCannotConnectNow:
			return fmt.Errorf("%w: %s", domain.ErrStorageUnavailable, pgErr.Code)
		}
		return fmt.Errorf("error de base de datos %s: %w", pgErr.Code, err)
	}

	// Fallos de red o de handshake: la base de datos no esta levantada.
	var connErr *pgconn.ConnectError
	var netErr *net.OpError
	if errors.As(err, &connErr) || errors.As(err, &netErr) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("%w: %v", domain.ErrStorageUnavailable, err)
	}

	return err
}
