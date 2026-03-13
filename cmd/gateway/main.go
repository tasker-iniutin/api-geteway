package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/tasker-iniutin/api-gateway/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a := app.New(
		getenv("GATEWAY_ADDR", ":8080"),
		getenv("TASK_GRPC_ADDR", "127.0.0.1:50051"),
		getenv("AUTH_GRPC_ADDR", "127.0.0.1:50052"),
		getenv("JWT_PUBLIC_KEY_PEM", "./keys/public.pem"),
		getenv("JWT_ISSUER", "todo-auth"),
		getenv("JWT_AUDIENCE", "todo-api"),
	)

	if err := a.Run(ctx); err != nil {
		log.Fatal(err)
	}
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}
