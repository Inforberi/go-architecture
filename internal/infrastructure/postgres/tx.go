package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// TxFunc — функция, выполняемая в транзакции. При возврате ошибки — rollback.
type TxFunc func(ctx context.Context, tx pgx.Tx) error

// WithTx выполняет fn в транзакции. Commit при nil, иначе Rollback.
func (p *Pool) WithTx(ctx context.Context, fn TxFunc) error {
	tx, err := p.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	if err := fn(ctx, tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
