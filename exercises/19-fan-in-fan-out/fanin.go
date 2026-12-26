package fanin

// Merge forwards every value from all channels, then closes the result.
func Merge(channels ...<-chan string) <-chan string {
	out := make(chan string)
	close(out) // TODO
	return out
}
