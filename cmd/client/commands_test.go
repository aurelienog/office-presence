package main

import (
	"flag"
	"testing"
)

func TestValidateNoExtraArguments(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
		wantErr   bool
	}{
		{
			name: "no extra arguments",
		},
		{
			name:      "one extra argument",
			arguments: []string{"unexpected"},
			wantErr:   true,
		},
		{
			name:      "multiple extra arguments",
			arguments: []string{"unexpected", "another"},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flags := flag.NewFlagSet("test", flag.ContinueOnError)

			if err := flags.Parse(tt.arguments); err != nil {
				t.Fatalf("Parse() returned error: %v", err)
			}

			err := validateNoExtraArguments(flags)

			if (err != nil) != tt.wantErr {
				t.Errorf("validateNoExtraArguments() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
