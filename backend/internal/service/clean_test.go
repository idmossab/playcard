package service

import (
	"testing"

	"panda-land/internal/store"
)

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

// TestIsSameSale: a used request_id is a retry only for a card_sale of the same uid.
func TestIsSameSale(t *testing.T) {
	sale := store.RequestUse{Type: "card_sale", CardUID: "04:A1"}
	if !isSameSale(sale, "04:A1") {
		t.Error("same uid, card_sale: should be a retry")
	}
	if isSameSale(sale, "05:B2") {
		t.Error("other uid: should not be a retry")
	}
	if isSameSale(store.RequestUse{Type: "topup", CardUID: "04:A1"}, "04:A1") {
		t.Error("a topup row: should not be a retry")
	}
}
