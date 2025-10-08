package todo

import "testing"

func TextNewItem (t *testing.T) {
	item := NewItem("Learn Go")

	if item.Text != "Learn Go" {
		t.Errorf("Expected text to 'Learn Go' and got %s", item.Text)
	}

	if item.Done {
		t.Error("New Item should be marked as done")
	}
}