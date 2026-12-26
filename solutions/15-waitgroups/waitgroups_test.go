package waitgroups

import "testing"

func TestSum(t *testing.T) {
	nums := make([]int, 500)
	for i := range nums {
		nums[i] = i + 1
	}
	if got := Sum(nums); got != 125250 {
		t.Errorf("got %d", got)
	}
}
