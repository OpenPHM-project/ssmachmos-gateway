package main

import "testing"

// "ssmachmos serve --no-console" must be noticed wherever it is among the options.
// Before, only the first option was checked, so "serve --other --no-console" ignored it.
func TestHasNoConsoleOption(t *testing.T) {
	tests := []struct {
		name    string
		options []string
		want    bool
	}{
		{"only option", []string{"--no-console"}, true},
		{"first of two", []string{"--no-console", "--other"}, true},
		{"second of two", []string{"--other", "--no-console"}, true},
		{"last of three", []string{"--a", "--b", "--no-console"}, true},
		{"middle of three", []string{"--a", "--no-console", "--b"}, true},
		{"repeated", []string{"--no-console", "--no-console"}, true},
		{"other options only", []string{"--other", "--another"}, false},
		{"no options", []string{}, false},
		{"nil options", nil, false},
		{"similar but different option", []string{"--no-console-please"}, false},
		{"missing dashes is not an option", []string{"no-console"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasNoConsoleOption(tt.options); got != tt.want {
				t.Errorf("hasNoConsoleOption(%v) = %v, want %v", tt.options, got, tt.want)
			}
		})
	}
}