package interfaces

type Notifier interface {
	Notify(msg string) error
}

// Broadcast sends msg to all notifiers and returns how many succeeded.
func Broadcast(msg string, ns ...Notifier) int {
	sent := 0
	for _, n := range ns {
		if n.Notify(msg) == nil {
			sent++
		}
	}
	return sent
}
