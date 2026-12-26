# 13. Files, JSON and the Standard Library

[Module index](../README.md)

## What You Will Learn

- Read and write files
- Encode and decode JSON
- Find your way around the standard library

## Why This Concept Matters

Most programs move data between files, networks and structs.

## Core Explanation

`io.Reader` and `io.Writer` connect files, buffers and network streams. `encoding/json` sees only exported fields; struct tags set the JSON names. Useful packages: `strings`, `strconv`, `time`, `slices`, `maps`, `io`, `os`, `net/http`, `log/slog`, `context`, `testing`.

## Syntax and Fundamentals

```go
os.ReadFile(path)
os.WriteFile(path, data, 0o600)
json.Marshal(v)
json.NewDecoder(r).Decode(&v)
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type Task struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
	Note  string `json:"note,omitempty"`
}

func run() error {
	dir, err := os.MkdirTemp("", "tasks")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "tasks.json")

	data, err := json.MarshalIndent([]Task{{Title: "learn Go", Done: true}, {Title: "ship it"}}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var tasks []Task
	if err := json.NewDecoder(f).Decode(&tasks); err != nil {
		return fmt.Errorf("decode tasks: %w", err)
	}
	for _, t := range tasks {
		fmt.Println(t.Title, t.Done)
	}

	lines := bufio.NewScanner(strings.NewReader("one\ntwo\n"))
	for lines.Scan() {
		fmt.Println("line:", lines.Text())
	}
	return lines.Err()
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
```
<!-- end -->

## Code Walkthrough

- `run` returns errors so deferred cleanup happens; `log.Fatal` is only in `main`.
- `0o600` lets only the owner read and write.
- `Note` is omitted from JSON when empty.

## Expected Output

<!-- output -->
```text
learn Go true
ship it false
line: one
line: two
```
<!-- end -->

## Common Mistakes

- Unexported fields, which silently stay empty.
- Ignoring `Scanner.Err`.
- Ignoring the error from `Close` on a file you wrote to.

## Best Practices

- Stream large inputs instead of reading them whole.
- Limit the size of untrusted input.

## Real-World Applications

Configuration loaders, log processors and every JSON API.

## Practice Exercises

1. Count the lines in a file.
2. Reject unknown fields with `Decoder.DisallowUnknownFields`.

**Graded exercise:** complete [the stub](../../exercises/13-files-json-and-stdlib/filesjsonandstdlib.go), then run `go test ./exercises/13-files-json-and-stdlib`. Compare with [the solution](../../solutions/13-files-json-and-stdlib/filesjsonandstdlib.go) afterwards.

## Challenge Questions

1. What is the default maximum token size of `bufio.Scanner`?
2. How would you make a file write atomic?

## Further Reading

- [JSON and Go](https://go.dev/blog/json)
- [Standard library](https://pkg.go.dev/std)

## What Comes Next

Build the [URL shortener](../../09-real-world-projects/02-url-shortener/README.md).
