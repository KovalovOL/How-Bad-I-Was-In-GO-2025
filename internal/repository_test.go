package internal

import (
	"fmt"
	"testing"
)

func TestAddValue(t *testing.T) {
	tests := []struct {
		Key string
		Value bool
	}{
		{"Add1", false},
		{"add2", true},
		{"Add 3", true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s:%t", tt.Key, tt.Value), func(t *testing.T) {
			_, err := AddValue(tt.Key, tt.Value)
			if err != nil {
				fmt.Println("Error: %w", err)
				t.Errorf("Test failed %s:%t", tt.Key, tt.Value)
			}
		})
	}
}