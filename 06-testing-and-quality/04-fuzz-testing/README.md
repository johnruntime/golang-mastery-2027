# 04. Fuzz Testing

[Module index](../README.md)

## What You Will Learn

- Write fuzz targets
- Test properties instead of examples

## Why This Concept Matters

A fuzzer tries inputs you would not think of.

## Core Explanation

A `FuzzXxx` function takes **seed** inputs, then the toolchain mutates them. You assert a **property** that must hold for any input, such as a round trip. Plain `go test` runs only the seeds; `-fuzz` generates new inputs, and saves any failure under `testdata/fuzz` as a regression case.

## Syntax and Fundamentals

```bash
go test -fuzz=FuzzParsePair -fuzztime=10s
```

## Practical Code Examples

The program is in [`main.go`](main.go):

<!-- code -->
```go
package main

import (
	"fmt"
	"strings"
)

// parsePair splits "key=value" at the first "=".
func parsePair(s string) (key, value string, ok bool) {
	key, value, ok = strings.Cut(s, "=")
	if !ok || key == "" {
		return "", "", false
	}
	return key, value, true
}

func main() {
	for _, s := range []string{"a=1", "a=b=c", "=x", "plain"} {
		k, v, ok := parsePair(s)
		fmt.Printf("%q -> %q %q %v\n", s, k, v, ok)
	}
}
```
<!-- end -->

Its tests are in [`main_test.go`](main_test.go). Run them with `go test -v .`

<!-- test -->
```go
package main

import "testing"

func FuzzParsePair(f *testing.F) {
	f.Add("a=1")
	f.Add("=")
	f.Fuzz(func(t *testing.T, s string) {
		k, v, ok := parsePair(s)
		if ok && k+"="+v != s {
			t.Errorf("parsePair(%q) = %q, %q", s, k, v)
		}
	})
}
```
<!-- end -->

## Code Walkthrough

- When parsing succeeds, joining the parts must rebuild the input.
- The split happens at the first `=`.

## Expected Output

<!-- output -->
```text
"a=1" -> "a" "1" true
"a=b=c" -> "a" "b=c" true
"=x" -> "" "" false
"plain" -> "" "" false
```
<!-- end -->

## Common Mistakes

- Properties that repeat the implementation.
- Running without `-fuzztime` in CI, which never ends.

## Best Practices

- Fuzz anything that parses untrusted input.
- Commit failing inputs.

## Real-World Applications

Parsers, decoders and protocol handling.

## Practice Exercises

1. Fuzz a JSON round trip.
2. Break `parsePair` on purpose and watch the fuzzer find it.

**Graded exercise:** complete [the stub](../../exercises/31-fuzz-testing/fuzzing.go), run `go test ./exercises/31-fuzz-testing`, then compare with [the solution](../../solutions/31-fuzz-testing/fuzzing.go).

## Challenge Questions

1. Why must a fuzz target be deterministic?
2. Which properties suit a sorting function?

## Further Reading

- [Go fuzzing](https://go.dev/doc/security/fuzz/)

## What Comes Next

Review [benchmarking and profiling](../../02-advanced-go/14-benchmarking-and-pprof/README.md). Backend development is next on the [roadmap](../../ROADMAP.md).
