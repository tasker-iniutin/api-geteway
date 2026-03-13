package app

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	authpb "github.com/tasker-iniutin/api-contracts/gen/go/proto/auth/v1alpha"
	taskpb "github.com/tasker-iniutin/api-contracts/gen/go/proto/task/v1alpha"
	"github.com/tasker-iniutin/api-gateway/internal/middleware"
	sec "github.com/tasker-iniutin/common/authsecurity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type App struct {
	httpAddr    string
	taskGRPC    string
	authGRPC    string
	pubKeyPath  string
	jwtIssuer   string
	jwtAudience string
}

func New(httpAddr, taskGRPC, authGRPC, pubKeyPath, issuer, audience string) *App {
	return &App{
		httpAddr:    httpAddr,
		taskGRPC:    taskGRPC,
		authGRPC:    authGRPC,
		pubKeyPath:  pubKeyPath,
		jwtIssuer:   issuer,
		jwtAudience: audience,
	}
}

func (a *App) Run(ctx context.Context) error {
	// ---- jwt verifier (public key) ----
	pub, err := sec.LoadRSAPublicKeyFromPEMFile(a.pubKeyPath)
	if err != nil {
		return err
	}
	verifier := sec.NewRS256Verifier(pub, a.jwtIssuer, a.jwtAudience)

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
	if err := taskpb.RegisterTaskServiceHandlerFromEndpoint(ctx, grpcgw, a.taskGRPC, dialOpts); err != nil {
		return err
	}
	if err := authpb.RegisterAuthServiceHandlerFromEndpoint(ctx, grpcgw, a.authGRPC, dialOpts); err != nil {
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

	srv := &http.Server{
		Addr:              a.httpAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ln, err := net.Listen("tcp", a.httpAddr)
	if err != nil {
		return err
	}

	// shutdown по ctx
	errCh := make(chan error, 1)
	go func() {
		log.Printf("api-gateway listening on %s (task=%s auth=%s)", a.httpAddr, a.taskGRPC, a.authGRPC)
		errCh <- srv.Serve(ln)
	}()

	select {
	case <-ctx.Done():
		shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shCtx)
		log.Printf("api-gateway stopped")
		return nil
	case err := <-errCh:
		if err == nil || err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}
