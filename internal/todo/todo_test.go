package todo

import "testing"

func TextNewItem (t *testing.T) {
	item := NewItem("Do Go")

	if item.Text != "Do Go" {
		t.Errorf("Expected text to 'DO Go' and got %s", item.Text)
	}

	if item.Done {
		t.Error("New Item should be marked as done")
	}
}