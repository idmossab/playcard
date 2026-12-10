package service

import "testing"

// TestBonusPoints checks the bonus rule with the default settings (50 -> 5%, 100 -> 10%).
func TestBonusPoints(t *testing.T) {
	cases := []struct{ amount, want int64 }{
		{10, 0},   // below both levels
		{49, 0},   // just below level 1
		{50, 2},   // 5% of 50 = 2.5, fraction dropped
		{70, 3},   // 5% of 70 = 3.5
		{99, 4},   // still level 1
		{100, 10}, // level 2
		{250, 25},
	}
	for _, c := range cases {
		got := bonusPoints(c.amount, 50, 5, 100, 10)
		if got != c.want {
			t.Errorf("bonusPoints(%d) = %d, want %d", c.amount, got, c.want)
		}
	}
}
