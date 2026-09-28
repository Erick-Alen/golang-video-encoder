# Repository Guidelines

## Project Structure & Module Organization

This Go module is named `encoder` and implements video processing with Google Cloud Storage and Bento4.

- `domain/`: video and job entities, validation, and job status constants.
- `application/repositories/`: repository interfaces and GORM persistence implementations.
- `application/services/`: video downloading, fragmentation, DASH encoding, cleanup, and persistence.
- `application/use_cases/`: compatibility API exposing the video service as `VideoUseCase`.
- `framework/database/`: database configuration and in-memory SQLite test setup.
- Tests live beside their implementation in `*_test.go` files. `main.go` currently only logs a greeting.

## Build, Test, and Development Commands

Use a Go toolchain compatible with `go.mod` (Go 1.25 or newer). SQLite tests require CGO and a C compiler.

- `go build ./...`: compile all packages.
- `go run .`: execute the placeholder entry point.
- `go test ./domain ./application/repositories ./application/services`: run local tests without cloud credentials or Bento4 binaries.
- `go test ./...`: run the complete suite, including the environment-dependent use-case test.
- `gofmt -w <changed-files>`: format modified Go files.
- `go vet ./...`: perform static checks.

The Dockerfile provisions Bento4 and FFmpeg, but its Go 1.17 runtime image predates the module requirement; update it before relying on container builds.

## Coding Style & Naming Conventions

Follow `gofmt` and `.editorconfig`: tabs for Go indentation, UTF-8, LF endings, and a final newline. Use descriptive Go identifiers, exported names such as `VideoService`, and snake_case filenames such as `video_service.go`. Keep entity rules in `domain`, persistence behind repository interfaces, and external processing in services. Return errors and close files and clients reliably.

## Testing Guidelines

Use Go's `testing` package and `testify/require`; name tests `Test<Behavior>`. Prefer temporary directories, HTTP test servers, and command substitutes for isolated service tests. Repository tests use in-memory SQLite. No coverage threshold is configured.

The existing `TestVideoDownload` loads `.env` from its package directory and needs cloud credentials, a bucket, and Bento4. Report this prerequisite when full-suite execution fails.

## Commit & Pull Request Guidelines

History uses Conventional Commit prefixes such as `feat:` and `chore:` with imperative descriptions. Keep commits focused. Pull requests should describe behavior changes, link relevant issues, list validation commands and results, and disclose environment-dependent checks that could not run.

## Security & Configuration

Use `.env.example` as the configuration reference. Keep credentials and real `.env` values out of commits. Configure `LOCAL_STORAGE_PATH`, `GOOGLE_APPLICATION_CREDENTIALS`, and the download bucket; `BENTO4_BIN` optionally overrides the Bento4 executable directory.
