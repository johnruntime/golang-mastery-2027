# 11. Reflection

[Module index](../README.md)

## What You Will Learn

- Inspect types and values at run time
- Read struct tags
- Know the costs

## Why This Concept Matters

`encoding/json` and many libraries work this way.

## Core Explanation

`reflect.Type` describes a type and `reflect.Value` holds a value. `Kind` is the underlying category, such as struct or int. A value can be changed only if it is **settable**, which usually means you reached it through a pointer.

## Syntax and Fundamentals

```go
t := reflect.TypeOf(v)
rv := reflect.ValueOf(&v).Elem()
rv.Field(0).CanSet()
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Name  string `label:"Full name"`
	Age   int    `label:"Age"`
	token string
}

func describe(v any) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Struct {
		fmt.Println("not a struct:", rv.Kind())
		return
	}
	for field, value := range fields(rv) {
		fmt.Printf("%s = %v\n", field.Tag.Get("label"), value)
	}
}

// fields yields the exported fields of a struct value.
func fields(rv reflect.Value) func(func(reflect.StructField, any) bool) {
	return func(yield func(reflect.StructField, any) bool) {
		t := rv.Type()
		for i := range t.NumField() {
			f := t.Field(i)
			if f.IsExported() && !yield(f, rv.Field(i).Interface()) {
				return
			}
		}
	}
}

func main() {
	describe(User{Name: "Ada", Age: 36, token: "secret"})
	describe(42)

	n := 1
	reflect.ValueOf(&n).Elem().SetInt(5) // needs a pointer to be settable
	fmt.Println(n)
}
```
<!-- end -->

## Code Walkthrough

- `fields` is an iterator, so `range` can loop over it.
- The unexported `token` is skipped.
- `Elem` follows the pointer so `SetInt` works.

## Expected Output

<!-- output -->
```text
Full name = Ada
Age = 36
not a struct: int
5
```
<!-- end -->

## Common Mistakes

- Calling a method that does not fit the `Kind`, which panics.
- Calling `Interface` on an unexported field, which panics.

## Best Practices

- Prefer interfaces or generics. Use reflection when types are truly unknown until run time.

## Real-World Applications

Serialisation, validation and database row mapping.

## Practice Exercises

1. Print each field's type.
2. Add a `required` tag and report empty fields.

**Graded exercise:** complete [the stub](../../exercises/24-reflection/reflection.go), run `go test ./exercises/24-reflection`, then compare with [the solution](../../solutions/24-reflection/reflection.go).

## Challenge Questions

1. Why is reflection slower than direct access?
2. What compile-time safety do you lose?

## Further Reading

- [The laws of reflection](https://go.dev/blog/laws-of-reflection)

## What Comes Next

Memory, escape analysis and profiling are next. See the [roadmap](../../ROADMAP.md).
