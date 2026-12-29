package core_repository_postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ConnPool struct {
	*pgxpool.Pool
	opTimeout time.Duration
}

type Pool interface {
	OpTimeout() time.Duration
	Close()
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

func NewConnPool(ctx context.Context, config Config) (*ConnPool, error) {

	connString := fmt.Sprintf(
		`postgres://%s:%s@%s:%s/%s?sslmode=disable`,
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.DB,
	)

	pgxCfg, err := pgxpool.ParseConfig(connString)

	if err != nil {
		return nil, fmt.Errorf(
			"parse pgx pool config: %w", err,
		)
	}

	pgxPool, err := pgxpool.NewWithConfig(ctx, pgxCfg)

	if err != nil {
		return nil, fmt.Errorf("get pgx pool: %w", err)
	}

	return &ConnPool{
		Pool:      pgxPool,
		opTimeout: config.OpTimeout,
	}, nil

}

func (p *ConnPool) OpTimeout() time.Duration {
	return p.opTimeout
}
