package logging

import "testing"

func TestGetLevel(t *testing.T) {
	tests := []struct {
		name    string
		input   LogLevel
		wantErr bool
	}{
		{name: "default empty", input: "", wantErr: false},
		{name: "info", input: InfoLevel, wantErr: false},
		{name: "debug", input: DebugLevel, wantErr: false},
		{name: "error", input: ErrorLevel, wantErr: false},
		{name: "invalid", input: "warn", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := getLevel(tt.input)
			if tt.wantErr && err == nil {
				t.Fatalf("expected an error for input %q", tt.input)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("did not expect an error for input %q: %v", tt.input, err)
			}
		})
	}
}

func TestGetLogFormat(t *testing.T) {
	tests := []struct {
		name    string
		input   LogFormat
		wantErr bool
	}{
		{name: "default empty", input: "", wantErr: false},
		{name: "json", input: JsonFormat, wantErr: false},
		{name: "text", input: TxtFormat, wantErr: false},
		{name: "invalid", input: "xml", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := getLogFormat(tt.input)
			if tt.wantErr && err == nil {
				t.Fatalf("expected an error for input %q", tt.input)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("did not expect an error for input %q: %v", tt.input, err)
			}
		})
	}
}
