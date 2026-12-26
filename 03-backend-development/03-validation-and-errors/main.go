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
