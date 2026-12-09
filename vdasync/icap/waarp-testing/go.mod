module github.com/t-beigbeder/otvl_share/vdasync/icap/waarp-testing

go 1.26.5

replace github.com/t-beigbeder/otvl_share/vdasync/icap/waarp-testing => .

require github.com/stretchr/testify v1.12.1

require (
	filippo.io/hpke v0.4.0 // indirect
	golang.org/x/crypto v0.58.0 // indirect
	golang.org/x/net v0.61.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261012220534-4341edf3f941 // indirect
	google.golang.org/grpc v1.84.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

require (
	code.waarp.fr/lib/icap v1.0.0 // indirect
	filippo.io/age v1.4.0
	github.com/goccy/go-yaml v1.19.2
	github.com/google/uuid v1.6.0
	github.com/t-beigbeder/vdasync v1.12.1
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sys v0.51.0
	golang.org/x/time v0.16.0
)
