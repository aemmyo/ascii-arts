package main

import "testing"

func TestGenerateArt(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		banner  string
		wantErr bool
	}{
		{
			name:    "simple lowercase",
			input:   "hello",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "simple uppercase",
			input:   "HELLO",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "mixed case with space",
			input:   "HeLlo HuMaN",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "numbers and letters",
			input:   "1Hello 2There",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "single newline",
			input:   "Hello\\nThere",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "double newline",
			input:   "Hello\\n\\nThere",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "special characters",
			input:   "{Hello & There #}",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "all printable special characters",
			input:   `\!" #$%&'()*+,-./`,
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "all uppercase letters",
			input:   "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "all lowercase letters",
			input:   "abcdefghijklmnopqrstuvwxyz",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "empty input returns empty",
			input:   "",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "invalid banner file returns error",
			input:   "hello",
			banner:  "nonexistent.txt",
			wantErr: true,
		},
		{
			name:    "only newline",
			input:   "\\n",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "numbers only",
			input:   "12345",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "single character",
			input:   "A",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "space only",
			input:   " ",
			banner:  "standard.txt",
			wantErr: false,
		},
		{
			name:    "shadow banner",
			input:   "hello",
			banner:  "shadow.txt",
			wantErr: false,
		},
		{
			name:    "thinkertoy banner",
			input:   "hello",
			banner:  "thinkertoy.txt",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GenerateArt(tt.input, tt.banner)
			if tt.wantErr {
				if result != "error in reading input" {
					t.Errorf("expected error message, got: %q", result)
				}
				return
			}
			if result == "error in reading input" {
				t.Errorf("unexpected error for input %q with banner %q", tt.input, tt.banner)
			}
		})
	}
}

func TestRender(t *testing.T) {
	// minimal charMap with just space for basic render tests
	charMap := map[string][]string{
		" ": {"  ", "  ", "  ", "  ", "  ", "  ", "  ", "  "},
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "empty string returns empty",
			input: "",
			want:  "",
		},
		{
			name:  "single newline produces one blank line",
			input: "\\n",
			want:  "\n",
		},
		{
			name:  "double newline produces two blank lines",
			input: "\\n\\n",
			want:  "\n\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := render(tt.input, charMap)
			if result != tt.want {
				t.Errorf("render(%q) = %q, want %q", tt.input, result, tt.want)
			}
		})
	}
}

func TestLoadBanner(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr bool
	}{
		{
			name:    "valid standard banner",
			file:    "standard.txt",
			wantErr: false,
		},
		{
			name:    "nonexistent file returns error",
			file:    "nonexistent.txt",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := loadBanner(tt.file)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error for file %q but got none", tt.file)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error for file %q: %v", tt.file, err)
			}
			if len(result) == 0 {
				t.Errorf("expected non-empty result for file %q", tt.file)
			}
		})
	}
}
