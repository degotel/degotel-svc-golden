test:
	go test -v --count=1 ./...
proto:
	protoc \
	-I internal/infrastructure/proto \
	--go_out=internal/infrastructure/grpc \
	--go_opt=paths=source_relative \
	--go-grpc_out=internal/infrastructure/grpc \
	--go-grpc_opt=paths=source_relative \
	internal/infrastructure/proto/model.proto