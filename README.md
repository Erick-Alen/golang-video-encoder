# Go video encoder

A Go module that downloads MP4 files from Google Cloud Storage and packages them for MPEG-DASH playback with Bento4. The video service handles downloads, fragmentation, DASH packaging, and cleanup. GORM repositories store video and job records.

The project follows the Codeflix video encoder exercise.

The implementation lives in the Go packages. Running `go run .` prints a greeting. Use the [video processing guide](docs/video-processing.md) to call the service and configure its dependencies.

## Build and test locally

Use Go 1.25 or newer. Enable CGO and install a C compiler for the SQLite tests.

```sh
go build ./...
go vet ./...
go test ./domain ./application/repositories ./application/services
```

These tests use an in-memory database, a local HTTP server, and substitute Bento4 commands. To run the cloud-backed test in `go test ./...`, follow the [integration test setup](docs/video-processing.md#run-the-integration-test).

## Browse the source

| Directory | Contents |
| --- | --- |
| [`domain/`](domain/) | Video and job models, validation, and job statuses. |
| [`application/services/`](application/services/) | Google Cloud Storage downloads, Bento4 commands, and cleanup. |
| [`application/repositories/`](application/repositories/) | GORM persistence for videos and jobs. |
| [`application/use_cases/`](application/use_cases/) | The `VideoUseCase` alias for `VideoService` and the cloud-backed integration test. |
| [`framework/database/`](framework/database/) | Database connection and in-memory SQLite test setup. |

See the [repository guidelines](AGENTS.md) for contributor conventions.
