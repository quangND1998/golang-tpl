package app

import (
	"context"

	"github.com/jmoiron/sqlx"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/fx"

	appservice "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/application/service"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/application/usecase"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/repository"
	domainservice "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/service"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/config"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/persistence"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/persistence/mongodb"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/persistence/mysql"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/server"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/interfaces/grpc"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// FXProviders provides all dependencies for the application
var FXProviders = fx.Options(
	// Core infrastructure
	CoreModule,

	// Database layer
	DatabaseModule,

	// Domain layer
	DomainModule,

	// Application layer
	ApplicationModule,

	// Interface layer
	InterfaceModule,

	// Server layer
	ServerModule,

	// Application orchestration
	AppModule,
)

// =============================================================================
// CORE MODULE - Basic infrastructure (Config, Logger)
// =============================================================================

var CoreModule = fx.Module("core",
	fx.Provide(NewConfig),
	fx.Provide(NewLogger),
)

// =============================================================================
// DATABASE MODULE - Database connections and management
// =============================================================================

var DatabaseModule = fx.Module("database",
	fx.Provide(NewMySQLConnection),
	fx.Provide(NewMongoDBConnection),
	fx.Provide(NewDatabaseManager),
	fx.Provide(NewProductRepository),
	fx.Provide(NewActivityRepository),
)

// =============================================================================
// DOMAIN MODULE - Domain services and business logic
// =============================================================================

var DomainModule = fx.Module("domain",
	fx.Provide(NewProductDomainService),
)

// =============================================================================
// APPLICATION MODULE - Application services and use cases
// =============================================================================

var ApplicationModule = fx.Module("application",
	fx.Provide(NewProductApplicationService),
	fx.Provide(NewAuthService),
	fx.Provide(NewProductUseCase),
)

// =============================================================================
// INTERFACE MODULE - gRPC handlers and external interfaces
// =============================================================================

var InterfaceModule = fx.Module("interface",
	fx.Provide(NewProductHandler),
	fx.Provide(NewAuthHandler),
)

// =============================================================================
// SERVER MODULE - Server infrastructure
// =============================================================================

var ServerModule = fx.Module("server",
	fx.Provide(NewServer),
)

// =============================================================================
// APP MODULE - Application orchestration
// =============================================================================

var AppModule = fx.Module("app",
	fx.Provide(NewApplication),
)

// =============================================================================
// PROVIDER FUNCTIONS
// =============================================================================

// NewConfig creates a new configuration
func NewConfig() *config.Config {
	configPath := "config/config.yaml"
	return config.LoadWithDefaults(configPath)
}

// NewLogger creates a new logger
func NewLogger(cfg *config.Config) *logger.Logger {
	return logger.New(logger.Config{
		Level:     cfg.Logging.Level,
		Format:    cfg.Logging.Format,
		AddSource: cfg.Logging.AddSource,
	})
}

// NewMySQLConnection creates a new MySQL connection
func NewMySQLConnection(cfg *config.Config) (*sqlx.DB, error) {
	return mysql.NewConnection(cfg.Database.MySQL)
}

// NewMongoDBConnection creates a new MongoDB connection
func NewMongoDBConnection(cfg *config.Config) (*mongo.Database, error) {
	ctx := context.Background()
	return mongodb.NewConnection(ctx, cfg.Database.MongoDB)
}

// NewDatabaseManager creates a new database manager
func NewDatabaseManager(
	mysqlConn *sqlx.DB,
	mongoConn *mongo.Database,
	log *logger.Logger,
) *persistence.DatabaseManager {
	return persistence.NewDatabaseManager(mysqlConn, mongoConn, log)
}

// NewProductRepository creates a new product repository
func NewProductRepository(mysqlConn *sqlx.DB) repository.ProductRepository {
	return mysql.NewProductStore(mysqlConn)
}

// NewActivityRepository creates a new activity repository
func NewActivityRepository(mongoConn *mongo.Database) repository.ActivityRepository {
	return mongodb.NewActivityStore(mongoConn)
}

// NewProductDomainService creates a new product domain service
func NewProductDomainService(productRepo repository.ProductRepository) *domainservice.ProductDomainService {
	return domainservice.NewProductDomainService(productRepo)
}

// NewProductApplicationService creates a new product application service
func NewProductApplicationService(
	productRepo repository.ProductRepository,
	activityRepo repository.ActivityRepository,
	productDomainSvc *domainservice.ProductDomainService,
	logger *logger.Logger,
) *appservice.ProductApplicationService {
	return appservice.NewProductApplicationService(productRepo, activityRepo, productDomainSvc, logger)
}

// NewProductUseCase creates a new product use case
func NewProductUseCase(productAppService *appservice.ProductApplicationService) usecase.ProductUseCase {
	return productAppService
}

// NewAuthService creates a new auth service
func NewAuthService(cfg *config.Config, logger *logger.Logger) *appservice.AuthService {
	return appservice.NewAuthService(cfg, logger)
}

// NewProductHandler creates a new product handler
func NewProductHandler(productUseCase usecase.ProductUseCase, logger *logger.Logger) *grpc.ProductHandler {
	return grpc.NewProductHandler(productUseCase, logger)
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *appservice.AuthService, logger *logger.Logger) *grpc.AuthHandler {
	return grpc.NewAuthHandler(authService, logger)
}

// NewServer creates a new server
func NewServer(
	cfg *config.Config,
	log *logger.Logger,
	productHandler *grpc.ProductHandler,
	authHandler *grpc.AuthHandler,
) *server.Server {
	return server.NewServer(cfg, log, productHandler, authHandler)
}

// NewApplication creates a new application
func NewApplication(
	cfg *config.Config,
	log *logger.Logger,
	srv *server.Server,
	dbManager *persistence.DatabaseManager,
) *Application {
	return &Application{
		cfg:             cfg,
		log:             log,
		server:          srv,
		databaseManager: dbManager,
	}
}
