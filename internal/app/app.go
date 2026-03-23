package app

import (
	"context"
	"log"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	authpb "github.com/tasker-iniutin/api-contracts/gen/go/proto/auth/v1alpha"
	taskpb "github.com/tasker-iniutin/api-contracts/gen/go/proto/task/v1alpha"
	"github.com/tasker-iniutin/api-gateway/internal/middleware"
	sec "github.com/tasker-iniutin/common/authsecurity"
	commonruntime "github.com/tasker-iniutin/common/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type App struct {
	cfg Config
}

func New(cfg Config) *App {
	return &App{cfg: cfg}
}

func (a *App) Run(ctx context.Context) error {
	// ---- jwt verifier (public key) ----
	pub, err := sec.LoadRSAPublicKeyFromPEMFile(a.cfg.PublicKeyPath)
	if err != nil {
		return err
	}
	verifier := sec.NewRS256Verifier(pub, a.cfg.JWTIssuer, a.cfg.JWTAudience)

	// ---- grpc-gateway mux ----
	// grpcgw := runtime.NewServeMux(
	// 	runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
	// 		if strings.EqualFold(key, "Authorization") {
	// 			return "authorization", true
	// 		}
	// 		return runtime.DefaultHeaderMatcher(key)
	// 	}),
	// )
	grpcgw := runtime.NewServeMux(
		runtime.WithMetadata(func(ctx context.Context, r *http.Request) metadata.MD {
			auth := r.Header.Get("Authorization")
			if auth == "" {
				return nil
			}
			return metadata.Pairs("authorization", auth)
		}),
	)

	dialOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	// Регистрируем хендлеры прокси
	if err := taskpb.RegisterTaskServiceHandlerFromEndpoint(ctx, grpcgw, a.cfg.TaskGRPCAddr, dialOpts); err != nil {
		return err
	}
	if err := authpb.RegisterAuthServiceHandlerFromEndpoint(ctx, grpcgw, a.cfg.AuthGRPCAddr, dialOpts); err != nil {
		return err
	}

	mux := http.NewServeMux()

	// healthz
	mux.Handle("/healthz", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	// всё остальное — grpc-gateway
	mux.Handle("/", grpcgw)

	// ---- middleware chain ----
	whitelist := map[string]struct{}{
		"/healthz":               {},
		"/v1alpha/auth/login":    {},
		"/v1alpha/auth/register": {},
		"/v1alpha/auth/refresh":  {},
		"/v1alpha/auth/logout":   {},
	}

	var handler http.Handler = mux
	handler = middleware.AuthJWT(handler, verifier, whitelist)
	handler = middleware.Cors(handler)

	log.Printf("api-gateway listening on %s (task=%s auth=%s)", a.cfg.HTTPAddr, a.cfg.TaskGRPCAddr, a.cfg.AuthGRPCAddr)

	return commonruntime.ServeHTTP(ctx, a.cfg.HTTPAddr, handler)
}
