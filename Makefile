build_proto:
	protoc --go_out=. --go-grpc_out=. proto/*.proto

tidy:
	go mod tidy

server_run:
	go run server/server.go

client_run:
	go run client/client.go