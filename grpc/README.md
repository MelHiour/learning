# Simple gRPC Client/Server in Go

This project demonstrates a simple gRPC implementation with a client and server written in Go.

## Project Structure

*   **`server.go`**: The gRPC server entry point. It implements the `Greeter` service defined in the proto file and listens on port `50051`.
*   **`client.go`**: The gRPC client entry point. It connects to the server and makes a `SayHello` request.
*   **`hello.proto`**: The Protocol Buffer definition file. It defines the service (`Greeter`) and the messages (`HelloRequest`, `HelloResponse`).
*   **`pb/`**: This directory contains the Go code generated from `hello.proto`. You generally do not edit files in this directory manually.
*   **`go.mod` & `go.sum`**: Go module definitions and dependencies.

## Prerequisites

*   [Go](https://go.dev/dl/) installed on your machine.
*   (Optional) `protoc` compiler and Go plugins (`protoc-gen-go`, `protoc-gen-go-grpc`) if you want to modify the `.proto` file and regenerate the code.

## Setup

1.  Navigate to the project directory:
    ```bash
    cd grpc
    ```

2.  Download the required dependencies:
    ```bash
    go mod tidy
    ```

## How to Run

### 1. Start the Server

Open a terminal and run the server:

```bash
go run server.go
```

You should see output indicating the server is starting:
```text
2024/02/15 14:00:00 Server is starting on :50051...
```
*(The server will keep running and listening for connections.)*

### 2. Run the Client

Open a **separate** terminal window (or tab) and run the client:

```bash
go run client.go
```

**Important Note on Connection Address:**
The `client.go` file currently attempts to connect to `192.168.0.120:50051`.
*   If you are running the server on the **same machine**, you may need to update line 17 in `client.go` to use `localhost`:
    ```go
    addr := "localhost:50051"
    ```
*   If you are running the server on a different device (e.g., a Raspberry Pi), ensure that IP address matches your server's IP.

**Expected Output:**
If successful, the client will output the response from the server:
```text
2024/02/15 14:00:05 Greeting from Server: Hello Raspberry User! This is the Server at 192.168.0.120.
```

## Making Changes to the Proto File (Optional)

If you modify `hello.proto`, you need to regenerate the Go code in the `pb/` directory. Run the following command from the `grpc` folder:

```bash
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    hello.proto
```
