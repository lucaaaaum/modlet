package uow

import (
	"context"
	"database/sql"
	"errors"
	"modlet/ent"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
)

var errNoUnitOfWork = errors.New("no unit of work in context")

// Manager runs work inside a single database transaction, committing only when
// the work succeeds.
type Manager struct {
	db *sql.DB
}

func NewManager(db *sql.DB) *Manager {
	return &Manager{
		db: db,
	}
}

func (manager *Manager) Write(ctx context.Context, work func(context.Context) error) error {
	return run(ctx, manager.db, nil, work)
}

// Read runs work in a read-only transaction, which PostgreSQL enforces.
func (manager *Manager) Read(ctx context.Context, work func(context.Context) error) error {
	return run(ctx, manager.db, &sql.TxOptions{ReadOnly: true}, work)
}

// unit owns the *sql.Tx rather than an ent.Tx, so code outside ent, such as
// River inserting a job, can join the same transaction.
type unit struct {
	transaction *sql.Tx
	client      *ent.Client
}

func run(ctx context.Context, db *sql.DB, options *sql.TxOptions, work func(context.Context) error) (err error) {
	transaction, err := db.BeginTx(ctx, options)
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
	current := &unit{
		transaction: transaction,
		client:      ent.NewClient(ent.Driver(transactionDriver{entsql.NewDriver(dialect.Postgres, entsql.Conn{ExecQuerier: transaction})})),
	}
	if err = work(context.WithValue(ctx, unitKey{}, current)); err != nil {
		return err
	}
	return transaction.Commit()
}

// transactionDriver runs ent on a transaction that is already open: the
// transactions ent opens for multi-statement writes join it instead.
type transactionDriver struct {
	*entsql.Driver
}

func (driver transactionDriver) Tx(context.Context) (dialect.Tx, error) {
	return dialect.NopTx(driver), nil
}

func (driver transactionDriver) Close() error {
	return nil
}

type unitKey struct{}

func unitFrom(ctx context.Context) (*unit, error) {
	current, found := ctx.Value(unitKey{}).(*unit)
	if !found {
		return nil, errNoUnitOfWork
	}
	return current, nil
}

// Client returns the client bound to the transaction of the unit of work in ctx.
func Client(ctx context.Context) (*ent.Client, error) {
	current, err := unitFrom(ctx)
	if err != nil {
		return nil, err
	}
	return current.client, nil
}

// Transaction returns the transaction of the unit of work in ctx, for writes
// that don't go through ent but must commit or roll back with it.
func Transaction(ctx context.Context) (*sql.Tx, error) {
	current, err := unitFrom(ctx)
	if err != nil {
		return nil, err
	}
	return current.transaction, nil
}
