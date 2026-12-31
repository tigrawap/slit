package ansi

import "testing"

func TestNewAstring_24BitAnd256ColorEscapes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantText string
		wantFg   bool
		wantBg   bool
	}{
		{
			name:     "24-bit foreground color",
			input:    "\x1b[38;2;255;128;64mhello\x1b[0m",
			wantText: "hello",
			wantFg:   true,
		},
		{
			name:     "24-bit background color",
			input:    "\x1b[48;2;10;20;30mworld\x1b[0m",
			wantText: "world",
			wantBg:   true,
		},
		{
			name:     "combined style and 24-bit fg+bg",
			input:    "\x1b[1;38;2;255;0;0;48;2;0;0;255mtext\x1b[0m",
			wantText: "text",
			wantFg:   true,
			wantBg:   true,
		},
		{
			name:     "colon-separated 24-bit foreground",
			input:    "\x1b[38:2::200:100:50mcolon\x1b[0m",
			wantText: "colon",
			wantFg:   true,
		},
		{
			name:     "256-color foreground",
			input:    "\x1b[38;5;208morange\x1b[0m",
			wantText: "orange",
			wantFg:   true,
		},
		{
			name:     "standard 3-bit foreground and style",
			input:    "\x1b[1;31mred\x1b[0m",
			wantText: "red",
			wantFg:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NewAstring([]byte(tc.input))
			if string(got.Runes) != tc.wantText {
				t.Fatalf("Runes = %q, want %q", string(got.Runes), tc.wantText)
			}
			if len(got.Attrs) != len(got.Runes) {
				t.Fatalf("len(Attrs)=%d != len(Runes)=%d", len(got.Attrs), len(got.Runes))
			}
			if tc.wantFg && got.Attrs[0].Fg == 0 {
				t.Errorf("expected non-zero Fg attr for %q", tc.input)
			}
			if tc.wantBg && got.Attrs[0].Bg == 0 {
				t.Errorf("expected non-zero Bg attr for %q", tc.input)
			}
		})
	}
}
