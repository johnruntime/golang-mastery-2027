# 12. Packages and Modules

[Module index](../README.md)

## What You Will Learn

- Split code into packages
- Control what is exported
- Manage dependencies

## Why This Concept Matters

Package boundaries decide how maintainable a codebase stays.

## Core Explanation

The import path is the module path plus the folder. Capitalised names are exported. A folder named `internal` can only be imported from within its parent tree. Import cycles are not allowed.

## Syntax and Fundamentals

```bash
go get example.com/lib@v1.2.3
go mod tidy
go list -m all
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"

	"github.com/johnruntime/golang-mastery-2027/01-go-fundamentals/12-packages-and-modules/mathx"
)

func main() {
	fmt.Println("clamp:", mathx.Clamp(15, 0, 10))
	fmt.Println("clamp:", mathx.Clamp(-3, 0, 10))
}
```
<!-- end -->

## Code Walkthrough

`main` imports the local [`mathx`](mathx/mathx.go) package by its full path and calls its exported function.

## Expected Output

<!-- output -->
```text
clamp: 10
clamp: 0
```
<!-- end -->

## Common Mistakes

- Packages called `utils` or `common` that collect unrelated code.
- Repeating the package name, as in `user.UserService`.

## Best Practices

- Name packages after what they provide.
- Start with one package and split when there is a reason.

## Real-World Applications

Services keep private code under `internal/` and entry points under `cmd/`.

## Practice Exercises

1. Add `mathx.Abs`.
2. Move a helper under `internal/` and try importing it from elsewhere.

**Graded exercise:** complete [the stub](../../exercises/12-packages-and-modules/packagesandmodules.go), then run `go test ./exercises/12-packages-and-modules`. Compare with [the solution](../../solutions/12-packages-and-modules/packagesandmodules.go) afterwards.

## Challenge Questions

1. Why does a v2 module need `/v2` in its path?
2. What is `go.sum` for?

## Further Reading

- [Organizing a Go module](https://go.dev/doc/modules/layout)
- [Modules reference](https://go.dev/ref/mod)

## What Comes Next

[Files, JSON and the Standard Library](../13-files-json-and-stdlib/README.md)
