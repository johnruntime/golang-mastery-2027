package filesjsonandstdlib

type Item struct {
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

// TotalQty decodes a JSON array of items and sums the quantities.
func TotalQty(data []byte) (int, error) {
	return 0, nil // TODO
}
