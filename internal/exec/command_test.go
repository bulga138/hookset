package exec

import (
	"reflect"
	"strings"
	"testing"
)

func TestBuildCommand(t *testing.T) {
	matched := []string{"a.txt", "b b.txt"}

	tests := []struct {
		name       string
		command    []string
		wantFinal  []string
		wantAppend bool
	}{
		{
			name:       "no token appends files",
			command:    []string{"eslint", "--fix"},
			wantFinal:  []string{"eslint", "--fix"},
			wantAppend: true,
		},
		{
			name:       "shell wrapper keeps single sh -c",
			command:    []string{"sh", "-c", "echo ran: {staged_files} > log.txt"},
			wantFinal:  []string{"sh", "-c", "echo ran: 'a.txt' 'b b.txt' > log.txt"},
			wantAppend: false,
		},
		{
			name:       "shell wrapper with trailing args keeps them",
			command:    []string{"sh", "-c", "lint {staged_files} \"$@\"", "--", "msg.txt"},
			wantFinal:  []string{"sh", "-c", "lint 'a.txt' 'b b.txt' \"$@\"", "--", "msg.txt"},
			wantAppend: false,
		},
		{
			name:       "bare command with token runs through one shell",
			command:    []string{"eslint", "{staged_files}"},
			wantFinal:  []string{"sh", "-c", "eslint 'a.txt' 'b b.txt'"},
			wantAppend: false,
		},
		{
			name:       "escaped braces are not tokens",
			command:    []string{"sh", "-c", "echo {{staged_files}}"},
			wantFinal:  []string{"sh", "-c", "echo {{staged_files}}"},
			wantAppend: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, appendFiles := buildCommand(tt.command, matched, "pre-commit", "main")
			if !reflect.DeepEqual(normalizeShell(got), tt.wantFinal) {
				t.Errorf("buildCommand() = %q, want %q", got, tt.wantFinal)
			}
			if appendFiles != tt.wantAppend {
				t.Errorf("appendFiles = %v, want %v", appendFiles, tt.wantAppend)
			}
		})
	}
}

// normalizeShell hides the absolute sh.exe path used on Windows when sh is
// not on PATH.
func normalizeShell(argv []string) []string {
	if len(argv) == 0 || !strings.HasSuffix(argv[0], "sh.exe") {
		return argv
	}
	out := append([]string(nil), argv...)
	out[0] = "sh"
	return out
}
