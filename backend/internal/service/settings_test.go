package service

import "testing"

// TestSettingValueOK checks the value rule for numbers and opening hours.
func TestSettingValueOK(t *testing.T) {
	cases := []struct {
		key   string
		value string
		want  bool
	}{
		{"zone_1p_1h", "35", true},
		{"zone_1p_1h", "0", true},
		{"zone_1p_1h", "-1", false},
		{"zone_1p_1h", "abc", false},
		{"zone_1p_1h", "", false},
		{"zone_1p_1h", "3.5", false},
		{"hours_mon", "10:00-20:00", true},
		{"hours_mon", "20:00-10:00", false},
		{"hours_mon", "10:00-10:00", false},
		{"hours_mon", "25:00-26:00", false},
		{"hours_mon", "10:00", false},
		{"hours_mon", "35", false},
	}
	for _, c := range cases {
		if got := settingValueOK(c.key, c.value); got != c.want {
			t.Errorf("%s = %q: got %v, want %v", c.key, c.value, got, c.want)
		}
	}
}
