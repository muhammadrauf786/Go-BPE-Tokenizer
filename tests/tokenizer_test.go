package main

import (
	"reflect"
	"testing"
)

func TestTokenizer(t *testing.T) {
	tok := NewTokenizer()

	encoded := tok.Encode("hello world")
	expected := []int{1, 3, 2}
	
	if !reflect.DeepEqual(encoded, expected) {
		t.Errorf("Expected %v, got %v", expected, encoded)
	}

	decoded := tok.Decode(encoded)
	if decoded != "hello world" {
		t.Errorf("Expected 'hello world', got '%s'", decoded)
	}
}
