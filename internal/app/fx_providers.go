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

var CoreModule = fx.Module("core",
	fx.Provide(NewConfig),
	fx.Provide(NewLogger),
)

var DatabaseModule = fx.Module("database",
	fx.Provide(NewMySQLConnection),
	fx.Provide(NewMongoDBConnection),
	fx.Provide(NewDatabaseManager),
	fx.Provide(NewProductRepository),
	fx.Provide(NewActivityRepository),
)

var DomainModule = fx.Module("domain",
	fx.Provide(NewProductDomainService),
)

var ApplicationModule = fx.Module("application",
	fx.Provide(NewProductApplicationService),
	fx.Provide(NewAuthApplicationService),
	fx.Provide(NewProductUseCase),
	fx.Provide(NewProductCommandUseCase),
	fx.Provide(NewProductQueryUseCase),
)

// =============================================================================
// INTERFACE MODULE - gRPC handlers and external interfaces
// =============================================================================

var InterfaceModule = fx.Module("interface",
	fx.Provide(NewProductCommandHandler),
	fx.Provide(NewProductQueryHandler),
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

func NewConfig() *config.Config {
	configPath := "config/config.yaml"
	return config.LoadWithDefaults(configPath)
}

func NewLogger(cfg *config.Config) *logger.Logger {
	return logger.New(logger.Config{
		Level:     cfg.Logging.Level,
		Format:    cfg.Logging.Format,
		AddSource: cfg.Logging.AddSource,
	})
}

func NewMySQLConnection(cfg *config.Config) (*sqlx.DB, error) {
	ctx := context.Background()
	return mysql.NewConnection(ctx, cfg.Database.MySQL)
}

func NewMongoDBConnection(cfg *config.Config) (*mongo.Database, error) {
	ctx := context.Background()
	return mongodb.NewConnection(ctx, cfg.Database.MongoDB)
}

func NewDatabaseManager(
	mysqlConn *sqlx.DB,
	mongoConn *mongo.Database,
	log *logger.Logger,
) *persistence.DatabaseManager {
	return persistence.NewDatabaseManager(mysqlConn, mongoConn, log)
}

func NewProductRepository(mysqlConn *sqlx.DB) repository.ProductRepository {
	return mysql.NewProductStore(mysqlConn)
}

func NewActivityRepository(mongoConn *mongo.Database) repository.ActivityRepository {
	return mongodb.NewActivityStore(mongoConn)
}

func NewProductDomainService(productRepo repository.ProductRepository) *domainservice.ProductDomainService {
	return domainservice.NewProductDomainService(productRepo)
}

func NewProductApplicationService(
	productRepo repository.ProductRepository,
	activityRepo repository.ActivityRepository,
	productDomainSvc *domainservice.ProductDomainService,
	logger *logger.Logger,
) *appservice.ProductApplicationService {
	return appservice.NewProductApplicationService(productRepo, activityRepo, productDomainSvc, logger)
}

func NewProductUseCase(productAppService *appservice.ProductApplicationService) usecase.ProductUseCase {
	return productAppService
}

func NewProductCommandUseCase(productAppService *appservice.ProductApplicationService) usecase.ProductCommandUseCase {
	return productAppService
}

func NewProductQueryUseCase(productAppService *appservice.ProductApplicationService) usecase.ProductQueryUseCase {
	return productAppService
}

func NewAuthApplicationService(cfg *config.Config, logger *logger.Logger) *appservice.AuthService {
	return appservice.NewAuthApplicationService(cfg, logger)
}

// NewProductCommandHandler creates a new product command handler
func NewProductCommandHandler(productCommandUseCase usecase.ProductCommandUseCase, logger *logger.Logger) *grpc.ProductCommandHandler {
	return grpc.NewProductCommandHandler(productCommandUseCase, logger)
}

// NewProductQueryHandler creates a new product query handler
func NewProductQueryHandler(productQueryUseCase usecase.ProductQueryUseCase, logger *logger.Logger) *grpc.ProductQueryHandler {
	return grpc.NewProductQueryHandler(productQueryUseCase, logger)
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *appservice.AuthService, logger *logger.Logger) *grpc.AuthHandler {
	return grpc.NewAuthHandler(authService, logger)
}

// NewServer creates a new server
func NewServer(
	cfg *config.Config,
	log *logger.Logger,
	productCommandHandler *grpc.ProductCommandHandler,
	productQueryHandler *grpc.ProductQueryHandler,
	authHandler *grpc.AuthHandler,
) *server.Server {
	return server.NewServer(cfg, log, productCommandHandler, productQueryHandler, authHandler)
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
