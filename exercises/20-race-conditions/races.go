package races

// Tickets sells a limited number of tickets and is safe for concurrent use.
type Tickets struct{ Left int }

// Buy sells one ticket, reporting false when sold out.
func (t *Tickets) Buy() bool {
	return false // TODO
}
