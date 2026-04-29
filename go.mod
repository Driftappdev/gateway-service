module dift_backend_go/gateway-service

go 1.25.1

require (
	dift_backend_go/pricing-service v0.0.0
	dift_backend_go/risk-scoring-service v0.0.0
	dift_backend_go/routing-service v0.0.0
	github.com/driftappdev/libpackage/goauth v0.0.0
	github.com/driftappdev/libpackage/gocircuit v0.0.0
	github.com/driftappdev/libpackage/goerror v0.0.0
	github.com/driftappdev/libpackage/gologger v0.0.0
	github.com/driftappdev/libpackage/gometrics v0.0.0
	github.com/driftappdev/libpackage/goratelimit v0.0.0
	github.com/driftappdev/libpackage/goretry v0.0.0
	github.com/driftappdev/libpackage/gosanitizer v0.0.0
	github.com/driftappdev/libpackage/gotimeout v0.0.0
	github.com/driftappdev/libpackage/gotracing v0.0.0
	github.com/driftappdev/libpackage/logmid/logging-middleware v0.0.0
	github.com/driftappdev/libpackage/resilience/cache v0.0.0
	github.com/driftappdev/libpackage/resilience/pagination v0.0.0
	github.com/driftappdev/libpackage/resilience/validate v0.0.0
	github.com/driftappdev/libpackage/resilience/validator v0.0.0
	google.golang.org/grpc v1.80.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	golang.org/x/net v0.49.0 // indirect
	golang.org/x/sys v0.40.0 // indirect
	golang.org/x/text v0.33.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260120221211-b8f7ae30c516 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
)

replace github.com/driftappdev/libpackage/goauth => ../../libpackage/goauth

replace github.com/driftappdev/libpackage/resilience/cache => ../../libpackage/resilience/cache

replace github.com/driftappdev/libpackage/gocircuit => ../../libpackage/gocircuit

replace github.com/driftappdev/libpackage/goerror => ../../libpackage/goerror

replace github.com/driftappdev/libpackage/gologger => ../../libpackage/gologger

replace github.com/driftappdev/libpackage/logmid/logging-middleware => ../../libpackage/logging-middleware

replace github.com/driftappdev/libpackage/gometrics => ../../libpackage/gometrics

replace github.com/driftappdev/libpackage/resilience/pagination => ../../libpackage/resilience/pagination

replace github.com/driftappdev/libpackage/goratelimit => ../../libpackage/goratelimit

replace github.com/driftappdev/libpackage/goretry => ../../libpackage/goretry

replace github.com/driftappdev/libpackage/gosanitizer => ../../libpackage/gosanitizer

replace github.com/driftappdev/libpackage/gotimeout => ../../libpackage/gotimeout

replace github.com/driftappdev/libpackage/gotracing => ../../libpackage/gotracing

replace github.com/driftappdev/libpackage/resilience/validate => ../../libpackage/resilience/validate

replace github.com/driftappdev/libpackage/resilience/validator => ../../libpackage/resilience/validator

replace dift_backend_go/pricing-service => ../pricing-service

replace dift_backend_go/risk-scoring-service => ../risk-scoring-service

replace dift_backend_go/routing-service => ../routing-service
