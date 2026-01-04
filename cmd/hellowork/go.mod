module github.com/fluxorio/fluxor/cmd/hellowork

go 1.25.5

replace github.com/fluxorio/fluxor => ../..

replace github.com/fluxorio/fluxor/examples/fluxor-project/common => ../../examples/fluxor-project/common

require (
	github.com/fluxorio/fluxor v0.0.0-00010101000000-000000000000
	github.com/fluxorio/fluxor/examples/fluxor-project/common v0.0.0
)

require (
	github.com/google/uuid v1.6.0 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	github.com/klauspost/compress v1.18.2 // indirect
	github.com/nats-io/nats.go v1.48.0 // indirect
	github.com/nats-io/nkeys v0.4.12 // indirect
	github.com/nats-io/nuid v1.0.1 // indirect
	golang.org/x/crypto v0.46.0 // indirect
	golang.org/x/sys v0.39.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
