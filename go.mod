module github.com/tasker-iniutin/api-gateway

go 1.25.0

replace github.com/tasker-iniutin/common => ../common

require (
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.28.0
	github.com/tasker-iniutin/api-contracts v0.1.1-alpha
	github.com/tasker-iniutin/common v0.1.1-alpha
	google.golang.org/grpc v1.79.1
	google.golang.org/protobuf v1.36.11
)

require (
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	golang.org/x/crypto v0.48.0 // indirect
	golang.org/x/net v0.51.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/text v0.34.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20260209200024-4cfbd4190f57 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260226221140-a57be14db171 // indirect
)
