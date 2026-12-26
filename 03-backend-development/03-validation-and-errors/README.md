# 03. Request Validation and Error Responses

[Module index](../README.md)

## What You Will Learn

- Decode input strictly
- Validate fields
- Return consistent errors

## Why This Concept Matters

All input from a client is untrusted.

## Core Explanation

Do it in two steps. **Decoding** checks shape: valid JSON, known fields, bounded size. **Validation** checks meaning: required values and ranges. Use one error format across the API. 400 suits a malformed request and 422 a well-formed one with invalid values; choose a convention and keep it.

## Syntax and Fundamentals

```go
r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
dec.DisallowUnknownFields()
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type SignUp struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type FieldErrors map[string]string

func (s SignUp) Validate() FieldErrors {
	errs := FieldErrors{}
	if strings.TrimSpace(s.Name) == "" {
		errs["name"] = "is required"
	}
	if s.Age < 13 || s.Age > 120 {
		errs["age"] = "must be between 13 and 120"
	}
	return errs
}

func decode(r io.Reader, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r, 1<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("body must contain one JSON value")
	}
	return nil
}

func main() {
	for _, body := range []string{
		`{"name":"Ada","age":36}`,
		`{"name":" ","age":5}`,
		`{"admin":true}`,
		`{"name":"a","age":20}{}`,
	} {
		var in SignUp
		if err := decode(strings.NewReader(body), &in); err != nil {
			fmt.Println("400", err)
			continue
		}
		if errs := in.Validate(); len(errs) > 0 {
			out, _ := json.Marshal(map[string]any{"error": "validation failed", "fields": errs})
			fmt.Println("422", string(out))
			continue
		}
		fmt.Println("201 created", in.Name)
	}
}
```
<!-- end -->

## Code Walkthrough

- Unknown fields are rejected.
- A second value after the first is rejected.
- All field problems are returned together.
- `LimitReader` truncates silently; in a handler use `MaxBytesReader`, which reports the limit.

## Expected Output

<!-- output -->
```text
201 created Ada
422 {"error":"validation failed","fields":{"age":"must be between 13 and 120","name":"is required"}}
400 json: unknown field "admin"
400 body must contain one JSON value
```
<!-- end -->

## Common Mistakes

- Sending internal error messages to clients. This program prints decoder errors for learning; an API should return a fixed message.
- Validating only in the browser.

## Best Practices

- Validate at the boundary.
- Use parameterised queries too; validation does not replace them.

## Real-World Applications

Sign-up forms, payments and imports.

## Practice Exercises

1. Add email validation with `net/mail`.
2. Report the name of the unknown field.

**Graded exercise:** complete [the stub](../../exercises/34-validation-and-errors/validation.go), run `go test ./exercises/34-validation-and-errors`, then compare with [the solution](../../solutions/34-validation-and-errors/validation.go).

## Challenge Questions

1. Why limit body size?
2. How do you tell a missing number from zero?

## Further Reading

- [Package encoding/json](https://pkg.go.dev/encoding/json)

## What Comes Next

[Configuration and Structured Logging](../04-config-and-logging/README.md)
