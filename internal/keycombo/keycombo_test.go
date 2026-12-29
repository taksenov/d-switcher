package keycombo

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		spec string
		want Combo
	}{
		{
			spec: "ctrl+alt+backslash",
			want: Combo{Key: 42, Control: true, Option: true, hasKey: true},
		},
		{
			spec: "control+option+\\",
			want: Combo{Key: 42, Control: true, Option: true, hasKey: true},
		},
		{
			spec: "  Ctrl + Alt + BackSlash  ",
			want: Combo{Key: 42, Control: true, Option: true, hasKey: true},
		},
		{
			spec: "cmd+shift+d",
			want: Combo{Key: 2, Command: true, Shift: true, hasKey: true},
		},
		{
			spec: "ctrl+alt+`",
			want: Combo{Key: 50, Control: true, Option: true, hasKey: true},
		},
		{
			spec: "ctrl++",
			want: Combo{Key: 24, Control: true, Shift: true, hasKey: true},
		},
		{
			spec: "f13",
			want: Combo{Key: 105, hasKey: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.spec, func(t *testing.T) {
			got, err := Parse(tt.spec)
			if err != nil {
				t.Fatalf("Parse(%q) returned error: %v", tt.spec, err)
			}
			if got != tt.want {
				t.Fatalf("Parse(%q) = %+v, want %+v", tt.spec, got, tt.want)
			}
			if !got.Valid() {
				t.Fatalf("Parse(%q) returned an invalid combo", tt.spec)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	for _, spec := range []string{"", "   ", "ctrl+", "ctrl+nosuchkey", "ctrl+alt+a+b", "ctrl+alt"} {
		if got, err := Parse(spec); err == nil {
			t.Errorf("Parse(%q) = %+v, want an error", spec, got)
		}
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		spec string
		want string
	}{
		{"ctrl+alt+backslash", "ctrl+option+backslash"},
		{"control+option+\\", "ctrl+option+backslash"},
		{"cmd+shift+d", "cmd+shift+d"},
		{"ALT+CTRL+`", "ctrl+option+backtick"},
	}

	for _, tt := range tests {
		combo, err := Parse(tt.spec)
		if err != nil {
			t.Fatalf("Parse(%q) returned error: %v", tt.spec, err)
		}
		if got := combo.String(); got != tt.want {
			t.Errorf("Parse(%q).String() = %q, want %q", tt.spec, got, tt.want)
		}
	}
}
