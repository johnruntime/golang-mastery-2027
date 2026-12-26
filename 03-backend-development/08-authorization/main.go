package main

import "fmt"

type Role string

const (
	Member Role = "member"
	Admin  Role = "admin"
)

type User struct {
	ID, Org string
	Role    Role
}

type Document struct{ Owner, Org string }

// canEdit denies unless a rule explicitly allows.
func canEdit(u User, d Document) bool {
	if u.ID == "" || u.Org != d.Org {
		return false // never cross organisations, even for admins
	}
	return u.Role == Admin || u.ID == d.Owner
}

func main() {
	doc := Document{Owner: "ada", Org: "acme"}
	for _, u := range []User{
		{"ada", "acme", Member},
		{"bob", "acme", Member},
		{"cat", "acme", Admin},
		{"eve", "other", Admin},
		{},
	} {
		fmt.Printf("%q %q: %v\n", u.ID, u.Role, canEdit(u, doc))
	}
}
