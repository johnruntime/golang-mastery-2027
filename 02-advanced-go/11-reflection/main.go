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
