package restapi

// Page returns the items on a 1-based page. It returns nil when page or size
// is below 1 or the page is past the end.
func Page(items []string, page, size int) []string {
	if page < 1 || size < 1 || len(items) == 0 || page-1 > (len(items)-1)/size {
		return nil
	}
	start := (page - 1) * size
	return items[start : start+min(size, len(items)-start)]
}
