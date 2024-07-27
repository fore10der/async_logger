In this task, you will learn how to build a microservice based on the gRPC framework.

*In this task, you must not use global variables. Store everything you need in fields of a struct that lives inside a closure.*

You need to implement:

- Generate the required code from the proto file
- A microservice base with the ability to stop the server
- ACL (access control) for different clients
- A logging system for called methods
- A statistics collection system (just counters) for called methods

The microservice will consist of 2 parts:

- Some business logic. In our example, it does nothing; it only needs to be callable.
- An administration module that contains logging and statistics.

The first part is simple — there is no logic there.

The second part is more interesting. In real microservices, logging and statistics usually run as a single instance, but in this task they will be available via a streaming interface to anyone who connects to the service. This means that 2 logging clients can connect to the service and both will receive the log stream. Likewise, 2 (or more) statistics modules can connect with different statistics intervals (for example, every 2, 3, and 5 seconds), and statistics will be sent asynchronously over each interface.

Since async was mentioned, this task will involve goroutines, timers, mutexes, and context with timeouts/cancellation.

Task specifics:

The contents of `service.pb.go` and `service_grpc.pb.go` (generated from the proto file) must be placed into `service.go` so submission is a single file.

In this task, global variables are not allowed. Everything needed must be stored in struct fields.

Run tests with:

- `go test -v -race`

Versions used:

- `libprotoc 3.19.3`
- `protoc-gen-go v1.27.1`
- `protoc-gen-go-grpc 1.2.0`
