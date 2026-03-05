module todo/api-gateway

go 1.24.0

replace github.com/you/todo/api-contracts => ../api-contracts

replace github.com/you/todo/common => ../common

require (
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.28.0
	github.com/you/todo/api-contracts v0.0.0
	github.com/you/todo/common v0.0.0
	google.golang.org/grpc v1.79.1
)

require (
	github.com/golang-jwt/jwt/v5 v5.2.1 // indirect
	golang.org/x/crypto v0.48.0 // indirect
	golang.org/x/net v0.49.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/text v0.34.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20260209200024-4cfbd4190f57 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260209200024-4cfbd4190f57 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
)
