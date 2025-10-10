package uow

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"go.mongodb.org/mongo-driver/mongo"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/repository"
	domainuow "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/uow"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/persistence/mongodb"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/persistence/mysql"
)

// MySQLUnitOfWork implements UnitOfWork for MySQL
type MySQLUnitOfWork struct {
	db      *sqlx.DB
	tx      *sqlx.Tx
	mongoDb *mongo.Database

	// Repositories
	productRepo  repository.ProductRepository
	activityRepo repository.ActivityRepository
}

// NewMySQLUnitOfWork creates a new MySQL unit of work
func NewMySQLUnitOfWork(db *sqlx.DB, mongoDb *mongo.Database) *MySQLUnitOfWork {
	return &MySQLUnitOfWork{
		db:      db,
		mongoDb: mongoDb,
	}
}

// Begin starts a new transaction
func (uow *MySQLUnitOfWork) Begin(ctx context.Context) error {
	tx, err := uow.db.BeginTxx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return err
	}

	uow.tx = tx

	// Initialize repositories with transaction
	uow.productRepo = mysql.NewProductStoreWithTx(tx)

	// MongoDB doesn't participate in MySQL transaction
	// Activity logging is eventual consistency
	uow.activityRepo = mongodb.NewActivityStore(uow.mongoDb)

	return nil
}

// Commit commits the transaction
func (uow *MySQLUnitOfWork) Commit(ctx context.Context) error {
	if uow.tx == nil {
		return nil
	}
	return uow.tx.Commit()
}

// Rollback rolls back the transaction
func (uow *MySQLUnitOfWork) Rollback(ctx context.Context) error {
	if uow.tx == nil {
		return nil
	}
	return uow.tx.Rollback()
}

// ProductRepository returns product repository within transaction
func (uow *MySQLUnitOfWork) ProductRepository() repository.ProductRepository {
	if uow.productRepo != nil {
		return uow.productRepo
	}
	// Return non-transactional repository if transaction not started
	return mysql.NewProductStore(uow.db)
}

// ActivityRepository returns activity repository
func (uow *MySQLUnitOfWork) ActivityRepository() repository.ActivityRepository {
	if uow.activityRepo != nil {
		return uow.activityRepo
	}
	return mongodb.NewActivityStore(uow.mongoDb)
}

// Ensure MySQLUnitOfWork implements UnitOfWork
var _ domainuow.UnitOfWork = (*MySQLUnitOfWork)(nil)

// MySQLUnitOfWorkFactory creates MySQL unit of work instances
type MySQLUnitOfWorkFactory struct {
	db      *sqlx.DB
	mongoDb *mongo.Database
}

// NewMySQLUnitOfWorkFactory creates a new factory
func NewMySQLUnitOfWorkFactory(db *sqlx.DB, mongoDb *mongo.Database) *MySQLUnitOfWorkFactory {
	return &MySQLUnitOfWorkFactory{
		db:      db,
		mongoDb: mongoDb,
	}
}

// Create creates a new unit of work
func (f *MySQLUnitOfWorkFactory) Create(ctx context.Context) domainuow.UnitOfWork {
	return NewMySQLUnitOfWork(f.db, f.mongoDb)
}

// Ensure MySQLUnitOfWorkFactory implements UnitOfWorkFactory
var _ domainuow.UnitOfWorkFactory = (*MySQLUnitOfWorkFactory)(nil)
