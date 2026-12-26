# Golang Mastery 2027

![Go Course banner: a stepped path from first program to system design](assets/banners/banner.svg)

[![CI](https://github.com/johnruntime/golang-mastery-2027/actions/workflows/ci.yml/badge.svg)](https://github.com/johnruntime/golang-mastery-2027/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A free, open-source course that teaches Go through programs you can run, exercises that are graded by tests, and projects.

> **Status:** Module 1 (13 lessons), Module 2 (14 lessons), the first 9 lessons of Module 3 (backend), Module 6 (testing, 4 lessons), two projects and one system design case study are ready. The other modules are [planned](ROADMAP.md).

## Contents

- [What you will learn](#what-you-will-learn)
- [Prerequisites](#prerequisites)
- [Quick start](#quick-start)
- [How to study a lesson](#how-to-study-a-lesson)
- [Repository map](#repository-map)
- [Learning path](#learning-path)
- [Module 1: lessons and progress](#module-1-lessons-and-progress)
- [Module 2: lessons and progress](#module-2-lessons-and-progress)
- [Module 3: backend development](#module-3-backend-development-in-progress)
- [Module 6: testing and quality](#module-6-testing-and-quality)
- [Projects](#projects)
- [System design](#system-design)
- [Resources](#resources)
- [Contributing and community](#contributing-and-community)

## What you will learn

Available now:

- Go syntax, types, collections, structs, interfaces and errors
- Packages, modules, files and JSON
- Building, testing and shutting down an HTTP service cleanly
- Reasoning about capacity, caching and sharding for one worked system

## Prerequisites

Basic computer and terminal skills. No Go experience needed.

## Quick start

1. Install Go 1.25 or newer from [go.dev/dl](https://go.dev/dl/).
2. Clone and run:

```bash
git clone https://github.com/johnruntime/golang-mastery-2027.git
cd golang-mastery-2027/01-go-fundamentals/01-installation
go run .
```

3. Do an exercise from the repository root. It fails until you complete the stub:

```bash
go test ./exercises/01-installation
```

## How to study a lesson

1. Read the explanation.
2. Run the program with `go run .` in the lesson folder, then change it and run it again.
3. Complete the exercise until `go test` passes.
4. Compare your answer with the one in `solutions/`.

## Repository map

| Folder | Contents |
|--------|----------|
| [`00-roadmap/`](00-roadmap/README.md) | Where to start, based on your experience |
| [`01-go-fundamentals/`](01-go-fundamentals/README.md) | Lessons |
| [`02-advanced-go/`](02-advanced-go/README.md) | Concurrency lessons |
| [`03-backend-development/`](03-backend-development/README.md) | Backend lessons |
| [`06-testing-and-quality/`](06-testing-and-quality/README.md) | Testing lessons |
| [`exercises/`](exercises) and [`solutions/`](solutions) | Graded practice |
| [`05-system-design/`](05-system-design/case-studies/url-shortener.md) | Case study |
| [`09-real-world-projects/`](09-real-world-projects/02-url-shortener/README.md) | Projects |
| [`tools/`](tools) | Checks that lesson code and output stay correct |

## Learning path

```mermaid
flowchart LR
  A[Fundamentals<br/>ready] --> P[URL shortener<br/>ready]
  P --> B[Advanced Go<br/>ready]
  B --> C[Backend<br/>in progress]
  C --> D[Testing ready<br/>data planned]
  D --> E[System design<br/>one case study ready]
  E --> F[DevOps and security<br/>planned]
```

## Module 1: lessons and progress

Fork the repository and tick these off.

- [ ] [01. Installation and first program](01-go-fundamentals/01-installation/README.md)
- [ ] [02. Variables, types and operators](01-go-fundamentals/02-variables-and-types/README.md)
- [ ] [03. Control flow](01-go-fundamentals/03-control-flow/README.md)
- [ ] [04. Functions](01-go-fundamentals/04-functions/README.md)
- [ ] [05. Arrays and slices](01-go-fundamentals/05-arrays-and-slices/README.md)
- [ ] [06. Maps](01-go-fundamentals/06-maps/README.md)
- [ ] [07. Pointers](01-go-fundamentals/07-pointers/README.md)
- [ ] [08. Structs and embedding](01-go-fundamentals/08-structs/README.md)
- [ ] [09. Methods](01-go-fundamentals/09-methods/README.md)
- [ ] [10. Interfaces](01-go-fundamentals/10-interfaces/README.md)
- [ ] [11. Error handling](01-go-fundamentals/11-error-handling/README.md)
- [ ] [12. Packages and modules](01-go-fundamentals/12-packages-and-modules/README.md)
- [ ] [13. Files, JSON and the standard library](01-go-fundamentals/13-files-json-and-stdlib/README.md)

## Module 2: lessons and progress

- [ ] [Goroutines](02-advanced-go/01-goroutines/README.md)
- [ ] [WaitGroups and Mutexes](02-advanced-go/02-waitgroups/README.md)
- [ ] [Channels](02-advanced-go/03-channels/README.md)
- [ ] [Select, Timeouts and Cancellation](02-advanced-go/04-select/README.md)
- [ ] [Worker Pools](02-advanced-go/05-worker-pools/README.md)
- [ ] [Fan-out and Fan-in](02-advanced-go/06-fan-in-fan-out/README.md)
- [ ] [Race Conditions and Atomics](02-advanced-go/07-race-conditions/README.md)
- [ ] [Deadlocks](02-advanced-go/08-deadlocks/README.md)
- [ ] [Context in Depth](02-advanced-go/09-context/README.md)
- [ ] [Generics](02-advanced-go/10-generics/README.md)
- [ ] [Reflection](02-advanced-go/11-reflection/README.md)- [ ] [Memory Allocation and Garbage Collection](02-advanced-go/12-memory-and-gc/README.md)
- [ ] [Escape Analysis](02-advanced-go/13-escape-analysis/README.md)
- [ ] [Benchmarking and Profiling with pprof](02-advanced-go/14-benchmarking-and-pprof/README.md)
## Module 3: backend development (in progress)

- [ ] [REST API Design and Routing](03-backend-development/01-rest-api/README.md)
- [ ] [Middleware](03-backend-development/02-middleware/README.md)
- [ ] [Request Validation and Error Responses](03-backend-development/03-validation-and-errors/README.md)
- [ ] [Configuration and Structured Logging](03-backend-development/04-config-and-logging/README.md)
- [ ] [Password Hashing](03-backend-development/05-password-hashing/README.md)
- [ ] [Sessions and Cookies](03-backend-development/06-sessions/README.md)
- [ ] [Signed Tokens and JWT](03-backend-development/07-jwt/README.md)
- [ ] [Authorization](03-backend-development/08-authorization/README.md)
- [ ] [Rate Limiting](03-backend-development/09-rate-limiting/README.md)

## Module 6: testing and quality

- [ ] [Unit and Table-Driven Tests](06-testing-and-quality/01-unit-testing/README.md)
- [ ] [Mocking with Interfaces](06-testing-and-quality/02-mocking/README.md)
- [ ] [Integration Testing](06-testing-and-quality/03-integration-testing/README.md)
- [ ] [Fuzz Testing](06-testing-and-quality/04-fuzz-testing/README.md)

## Projects

[Concurrent link checker](09-real-world-projects/01-cli-tool/README.md): a command-line tool built on a worker pool.

[URL shortener](09-real-world-projects/02-url-shortener/README.md): a tested HTTP API built with the standard library.

## System design

[Scaling a URL shortener](05-system-design/case-studies/url-shortener.md): estimates, caching, replication, sharding and failure cases.

## Resources

- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go) (older, but still useful for idiom)
- [Standard library documentation](https://pkg.go.dev/std)
- [Go blog](https://go.dev/blog/)

## Contributing and community

Read [CONTRIBUTING.md](CONTRIBUTING.md) and the [Code of Conduct](CODE_OF_CONDUCT.md). Questions and corrections go in [GitHub issues](https://github.com/johnruntime/golang-mastery-2027/issues). Report security problems as described in [SECURITY.md](SECURITY.md).

Licensed under [MIT](LICENSE).
