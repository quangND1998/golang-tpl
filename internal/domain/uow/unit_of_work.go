package uow

import (
	"context"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/repository"
)

// UnitOfWork represents a transaction boundary
// All repository operations within a UnitOfWork share the same transaction
type UnitOfWork interface {
	// Begin starts a new transaction
	Begin(ctx context.Context) error

	// Commit commits the transaction
	Commit(ctx context.Context) error

	// Rollback rolls back the transaction
	Rollback(ctx context.Context) error

	// Repositories - Get repository instances within transaction context
	ProductRepository() repository.ProductRepository
	ActivityRepository() repository.ActivityRepository
}

// UnitOfWorkFactory creates new UnitOfWork instances
type UnitOfWorkFactory interface {
	Create(ctx context.Context) UnitOfWork
}
