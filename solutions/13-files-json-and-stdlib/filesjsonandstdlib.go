package filesjsonandstdlib

import "encoding/json"

type Item struct {
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

// TotalQty decodes a JSON array of items and sums the quantities.
func TotalQty(data []byte) (int, error) {
	var items []Item
	if err := json.Unmarshal(data, &items); err != nil {
		return 0, err
	}
	total := 0
	for _, it := range items {
		total += it.Qty
	}
	return total, nil
}
