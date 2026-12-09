package jsonstore

import "testing"

func TestStoreStub(t *testing.T) {
	s := New("tasks.json")
	if s == nil {
		t.Fatal("New returned nil")
	}
}
