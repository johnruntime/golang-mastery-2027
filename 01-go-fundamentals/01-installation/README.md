# 01. Installation, Modules and Your First Program

[Module index](../README.md)

## What You Will Learn

- Install Go and check the version
- Create a module
- Run, build, format and test a program

## Why This Concept Matters

Every later lesson uses these commands. Go ships the compiler, formatter, test runner and dependency manager as one tool.

## Core Explanation

A **package** is a folder of `.go` files compiled together. A **module** is a tree of packages with a `go.mod` file that names it and records dependencies. A program starts at `func main` in `package main`. You can keep a project in any folder; the old `GOPATH` workspace layout is not required. A `go.work` file can join several modules during development.

## Syntax and Fundamentals

Download Go from [go.dev/dl](https://go.dev/dl/) and follow the [install guide](https://go.dev/doc/install).

```bash
go version
mkdir hello && cd hello
go mod init example.com/hello
# create main.go, then:
go run .
go build -o hello .
go fmt ./...
go vet ./...
go test ./...
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"os"
	"strings"
)

func greeting(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Gopher"
	}
	return fmt.Sprintf("Hello, %s!", name)
}

func main() {
	var name string
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(greeting(name))
}
```
<!-- end -->

## Code Walkthrough

1. `package main` makes this an executable.
2. `import` lists the standard library packages used; an unused import is a compile error.
3. `os.Args[0]` is the program name, so the first argument is `os.Args[1]`.
4. `greeting` holds the logic, so it can be tested without running the program.

## Expected Output

<!-- output -->
```text
Hello, Gopher!
```
<!-- end -->

## Common Mistakes

- Reading `os.Args[1]` without checking the length, which panics.
- Putting the opening brace on its own line. It does not compile.
- Running `go run main.go` in a package with several files. Use `go run .`

## Best Practices

- Keep `main` small.
- Format on save.
- Commit `go.mod` and `go.sum`.

## Real-World Applications

Command-line tools such as Docker, `kubectl` and Terraform are Go programs that start exactly this way.

## Practice Exercises

1. Run `go run . Ada`.
2. Build a binary and run it directly.
3. Cross-compile with `GOOS=windows GOARCH=amd64 go build`.

**Graded exercise:** complete [the stub](../../exercises/01-installation/installation.go), then run `go test ./exercises/01-installation`. Compare with [the solution](../../solutions/01-installation/installation.go) afterwards.

## Challenge Questions

1. Why does Go reject unused imports?
2. What is the difference between a package and a module?

## Further Reading

- [Tutorial: get started](https://go.dev/doc/tutorial/getting-started)
- [Managing module source](https://go.dev/doc/modules/managing-source)

## What Comes Next

[Variables, Constants, Types and Operators](../02-variables-and-types/README.md)
