# 08. Authorization

[Module index](../README.md)

## What You Will Learn

- Authentication versus authorization
- Roles, ownership and deny by default

## Why This Concept Matters

Letting a signed-in user read someone else's record is one of the most common serious API flaws.

## Core Explanation

**Authentication** asks who you are. **Authorization** asks what you may do. Check it on the server for every request and every object. Roles alone are not enough: check ownership and tenant too. Answer 401 when not authenticated and 403 when not allowed; 404 can hide that an object exists.

## Syntax and Fundamentals

```sql
SELECT * FROM documents WHERE id = $1 AND org_id = $2;
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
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
```
<!-- end -->

## Code Walkthrough

- The tenant check comes first, so an admin elsewhere is refused.
- The zero-value user is refused.

## Expected Output

<!-- output -->
```text
"ada" "member": true
"bob" "member": false
"cat" "admin": true
"eve" "admin": false
"" "": false
```
<!-- end -->

## Common Mistakes

- Trusting a role sent by the client.
- Hiding a button instead of checking on the server.
- Checking the route but not the object.

## Best Practices

- Keep rules in one place and test the refusals.
- Filter by tenant in the query itself.

## Real-World Applications

Any multi-user or multi-tenant product.

## Practice Exercises

1. Add a read-only role.
2. Write middleware that requires a role.

**Graded exercise:** complete [the stub](../../exercises/39-authorization/authz.go), run `go test ./exercises/39-authorization`, then compare with [the solution](../../solutions/39-authorization/authz.go).

## Challenge Questions

1. What is an insecure direct object reference?
2. When do roles stop scaling?

## Further Reading

- [OWASP authorization](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html)

## What Comes Next

[Rate Limiting](../09-rate-limiting/README.md)
