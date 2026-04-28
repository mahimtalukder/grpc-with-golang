# gRPC With Golang

Small Go gRPC example project that demonstrates all four common RPC styles:

- Unary RPC
- Server streaming RPC
- Client streaming RPC
- Bidirectional streaming RPC

The project defines a `GreetService` in Protocol Buffers, generates Go stubs from that schema, and implements both a server and a demo client.

## What This Project Does

The service exposes four methods:

- `SayHello`: returns a single greeting response.
- `SayHelloServerStreaming`: accepts a list of names and streams greetings back one by one.
- `SayHelloClientStreaming`: accepts a stream of names and returns a single aggregated response.
- `SayHelloBidirectionalStreaming`: sends and receives greetings over the same stream.

The current greeting text used across the handlers is `Assalamualikum`.

## Project Structure

```text
.
├── client/
│   ├── main.go
│   ├── unary.go
│   ├── serverStream.go
│   ├── clientStream.go
│   └── biStream.go
├── proto/
│   ├── greet.proto
│   ├── greet.pb.go
│   └── greet_grpc.pb.go
├── server/
│   ├── main.go
│   ├── unary.go
│   ├── serverStream.go
│   ├── clientStream.go
│   └── biStream.go
├── go.mod
├── go.sum
└── run.sh
```

## Prerequisites

- Go installed
- `protoc` installed if you want to regenerate the gRPC code
- Go protobuf plugins installed:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Make sure your Go bin directory is on `PATH` before running `protoc`.

## Install Dependencies

```bash
go mod tidy
```

## Run The Server

From the project root:

```bash
go run ./server
```

The server listens on `localhost:8080`.

## Run The Client

In a separate terminal:

```bash
go run ./client
```

## Switching Between RPC Examples

The client entry point is [client/main.go](/D:/CodeBase/golang/gRPC/client/main.go). Only one example call should be active at a time.

Current state:

- Unary call is commented out
- Server streaming call is commented out
- Client streaming call is commented out
- Bidirectional streaming call is enabled

To try a different RPC style, comment the current call and uncomment the one you want:

```go
// callSayHello(client)
// callSayHelloServerStream(client, names)
// callSayHelloClientStream(client, names)
callSayHelloBidirectionalStreaming(client, names)
```

## Sample Data

The client currently sends these names:

```go
[]string{"Akaid", "Oishi", "Mahim"}
```

## Regenerate Protobuf / gRPC Code

The repo already includes generated files under `proto/`. If you update `proto/greet.proto`, regenerate them from the project root with:

```bash
protoc --go-grpc_out=. --go_out=. proto/*.proto
```

That same command is also stored in `run.sh`.

## Notes About The Implementation

- The server registers `GreetService` and starts a gRPC server on port `8080`.
- The server-streaming and bidirectional demos pause for 2 seconds between messages.
- The client-streaming implementation collects all received names and returns them as a single `MessagesList`.
- The client uses insecure local transport credentials, which is fine for local development but not for production.

## Verification

The project was verified to compile successfully with:

```bash
go build ./...
```
