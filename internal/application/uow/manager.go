package uow

import (
	"context"
	"database/sql"
	"errors"
	"modlet/ent"
)

var errNoUnitOfWork = errors.New("no unit of work in context")

// Manager runs work inside a single database transaction, committing only when
// the work succeeds.
type Manager struct {
	client *ent.Client
}

func NewManager(client *ent.Client) *Manager {
	return &Manager{
		client: client,
	}
}

func (manager *Manager) Write(ctx context.Context, work func(context.Context) error) error {
	return run(ctx, manager.client, nil, work)
}

// Read runs work in a read-only transaction, which PostgreSQL enforces.
func (manager *Manager) Read(ctx context.Context, work func(context.Context) error) error {
	return run(ctx, manager.client, &sql.TxOptions{ReadOnly: true}, work)
}

func run(ctx context.Context, client *ent.Client, options *sql.TxOptions, work func(context.Context) error) (err error) {
	transaction, err := client.BeginTx(ctx, options)
	if err != nil {
		return err
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			transaction.Rollback()
			panic(recovered)
		}
		if err != nil {
			transaction.Rollback()
		}
	}()
	if err = work(context.WithValue(ctx, transactionKey{}, transaction)); err != nil {
		return err
	}
	return transaction.Commit()
}

type transactionKey struct{}

// Client returns the client bound to the transaction of the unit of work in ctx.
func Client(ctx context.Context) (*ent.Client, error) {
	transaction, err := transactionFrom(ctx)
	if err != nil {
		return nil, err
	}
	return transaction.Client(), nil
}

func transactionFrom(ctx context.Context) (*ent.Tx, error) {
	transaction, found := ctx.Value(transactionKey{}).(*ent.Tx)
	if !found {
		return nil, errNoUnitOfWork
	}
	return transaction, nil
}

// OnCommit runs effect once the transaction has committed. An error from
// effect is returned by the commit, but the data is already persisted.
func OnCommit(ctx context.Context, effect func(context.Context) error) error {
	transaction, err := transactionFrom(ctx)
	if err != nil {
		return err
	}
	transaction.OnCommit(func(next ent.Committer) ent.Committer {
		return ent.CommitFunc(func(ctx context.Context, transaction *ent.Tx) error {
			if err := next.Commit(ctx, transaction); err != nil {
				return err
			}
			return effect(ctx)
		})
	})
	return nil
}
