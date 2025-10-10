package main

import (
	"context"

	_ "go.uber.org/automaxprocs"
	"go.uber.org/fx"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/app"
)

func main() {
	fx.New(
		// Provide all dependencies
		app.FXProviders,

		// Start application with FX lifecycle
		fx.Invoke(StartApplication),
	).Run()
}

// StartApplication starts the application using FX lifecycle
func StartApplication(
	lc fx.Lifecycle,
	application *app.Application,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return application.Run(ctx)
		},
		OnStop: func(ctx context.Context) error {
			return application.Shutdown(ctx)
		},
	})
}
