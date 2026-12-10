package service

import "testing"

// TestCleanNewCard checks that names are trimmed and the phone loses its spaces.
func TestCleanNewCard(t *testing.T) {
	c := cleanNewCard(NewCard{
		ParentName:  "  Omar ",
		ParentPhone: "06 11 11 11 11",
		Children:    []string{"  Ali  ", "   "},
	})
	if c.ParentName != "Omar" {
		t.Errorf("parent name = %q, want %q", c.ParentName, "Omar")
	}
	if c.ParentPhone != "0611111111" {
		t.Errorf("phone = %q, want %q", c.ParentPhone, "0611111111")
	}
	if c.Children[0] != "Ali" || c.Children[1] != "" {
		t.Errorf("children = %q, want [\"Ali\" \"\"]", c.Children)
	}
}
