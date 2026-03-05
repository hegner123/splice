package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file %s: %v", path, err)
	}
	return path
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read test file %s: %v", path, err)
	}
	return string(data)
}

func TestSpliceAppend(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "line4\nline5\n")
	target := writeTestFile(t, dir, "target.txt", "line1\nline2\nline3\n")

	config := Config{Source: source, Target: target, Mode: "append"}
	result, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	got := readTestFile(t, target)
	want := "line1\nline2\nline3\nline4\nline5\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if result.LinesAdded != 2 {
		t.Errorf("LinesAdded = %d, want 2", result.LinesAdded)
	}
}

func TestSpliceAppendNoTrailingNewline(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "line4\nline5")
	target := writeTestFile(t, dir, "target.txt", "line1\nline2\nline3")

	config := Config{Source: source, Target: target, Mode: "append"}
	result, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	got := readTestFile(t, target)
	want := "line1\nline2\nline3\nline4\nline5"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if result.LinesAdded != 2 {
		t.Errorf("LinesAdded = %d, want 2", result.LinesAdded)
	}
}

func TestSplicePrepend(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "line0\n")
	target := writeTestFile(t, dir, "target.txt", "line1\nline2\nline3\n")

	config := Config{Source: source, Target: target, Mode: "prepend"}
	result, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	got := readTestFile(t, target)
	want := "line0\nline1\nline2\nline3\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if result.LinesAdded != 1 {
		t.Errorf("LinesAdded = %d, want 1", result.LinesAdded)
	}
}

func TestSpliceReplace(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "new content\nhere\n")
	target := writeTestFile(t, dir, "target.txt", "old stuff\nto be replaced\n")

	config := Config{Source: source, Target: target, Mode: "replace"}
	result, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	got := readTestFile(t, target)
	want := "new content\nhere\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if result.LinesAdded != 2 {
		t.Errorf("LinesAdded = %d, want 2", result.LinesAdded)
	}
}

func TestSpliceInsert(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "inserted1\ninserted2\n")
	target := writeTestFile(t, dir, "target.txt", "line1\nline2\nline3\nline4\n")

	config := Config{Source: source, Target: target, Mode: "insert", Line: 2}
	result, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	got := readTestFile(t, target)
	want := "line1\nline2\ninserted1\ninserted2\nline3\nline4\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if result.LinesAdded != 2 {
		t.Errorf("LinesAdded = %d, want 2", result.LinesAdded)
	}

	if result.Line != 2 {
		t.Errorf("Line = %d, want 2", result.Line)
	}
}

func TestSpliceInsertAtStart(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "header\n")
	target := writeTestFile(t, dir, "target.txt", "line1\nline2\n")

	config := Config{Source: source, Target: target, Mode: "insert", Line: 0}

	// line 0 is invalid, should error
	err := validateConfig(config)
	if err == nil {
		t.Fatal("expected error for line=0 in insert mode")
	}
}

func TestSpliceInsertAtEnd(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "footer\n")
	target := writeTestFile(t, dir, "target.txt", "line1\nline2\n")

	config := Config{Source: source, Target: target, Mode: "insert", Line: 2}
	result, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	got := readTestFile(t, target)
	want := "line1\nline2\nfooter\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if result.LinesAdded != 1 {
		t.Errorf("LinesAdded = %d, want 1", result.LinesAdded)
	}
}

func TestSpliceInsertBeyondEnd(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "extra\n")
	target := writeTestFile(t, dir, "target.txt", "line1\nline2\n")

	config := Config{Source: source, Target: target, Mode: "insert", Line: 99}
	_, err := splice(config)
	if err == nil {
		t.Fatal("expected error for line beyond file length")
	}
	if !strings.Contains(err.Error(), "exceeds file length") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSpliceInsertLine1(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "inserted\n")
	target := writeTestFile(t, dir, "target.txt", "line1\nline2\nline3\n")

	config := Config{Source: source, Target: target, Mode: "insert", Line: 1}
	_, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	got := readTestFile(t, target)
	want := "line1\ninserted\nline2\nline3\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr string
	}{
		{
			name:    "missing source",
			config:  Config{Target: "/tmp/t", Mode: "append"},
			wantErr: "--source is required",
		},
		{
			name:    "missing target",
			config:  Config{Source: "/tmp/s", Mode: "append"},
			wantErr: "--target is required",
		},
		{
			name:    "missing mode",
			config:  Config{Source: "/tmp/s", Target: "/tmp/t"},
			wantErr: "--mode is required",
		},
		{
			name:    "invalid mode",
			config:  Config{Source: "/tmp/s", Target: "/tmp/t", Mode: "merge"},
			wantErr: "invalid mode",
		},
		{
			name:    "insert without line",
			config:  Config{Source: "/tmp/s", Target: "/tmp/t", Mode: "insert", Line: 0},
			wantErr: "--line is required",
		},
		{
			name:   "valid append",
			config: Config{Source: "/tmp/s", Target: "/tmp/t", Mode: "append"},
		},
		{
			name:   "valid insert",
			config: Config{Source: "/tmp/s", Target: "/tmp/t", Mode: "insert", Line: 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfig(tt.config)
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error %q does not contain %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestSpliceReplaceCreatesTarget(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "fresh content\n")
	target := filepath.Join(dir, "new_target.txt")

	config := Config{Source: source, Target: target, Mode: "replace"}
	_, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	got := readTestFile(t, target)
	want := "fresh content\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSpliceMissingSource(t *testing.T) {
	dir := t.TempDir()
	target := writeTestFile(t, dir, "target.txt", "content\n")

	config := Config{Source: filepath.Join(dir, "nonexistent.txt"), Target: target, Mode: "append"}
	_, err := splice(config)
	if err == nil {
		t.Fatal("expected error for missing source file")
	}
}

func TestCountLines(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"", 0},
		{"a\n", 1},
		{"a", 1},
		{"a\nb\n", 2},
		{"a\nb", 2},
		{"a\nb\nc\n", 3},
	}

	for _, tt := range tests {
		got := countLines(tt.input)
		if got != tt.want {
			t.Errorf("countLines(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestResultJSON(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "data\n")
	target := writeTestFile(t, dir, "target.txt", "existing\n")

	config := Config{Source: source, Target: target, Mode: "append"}
	result, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("json marshal failed: %v", err)
	}

	var decoded Result
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json unmarshal failed: %v", err)
	}

	if decoded.Mode != "append" {
		t.Errorf("Mode = %q, want %q", decoded.Mode, "append")
	}
	if decoded.LinesAdded != 1 {
		t.Errorf("LinesAdded = %d, want 1", decoded.LinesAdded)
	}
}

func TestSplicePreservesPermissions(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "new\n")
	target := writeTestFile(t, dir, "target.txt", "old\n")

	if err := os.Chmod(target, 0755); err != nil {
		t.Fatalf("chmod failed: %v", err)
	}

	config := Config{Source: source, Target: target, Mode: "replace"}
	_, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat failed: %v", err)
	}

	if info.Mode() != 0755 {
		t.Errorf("permissions = %v, want %v", info.Mode(), os.FileMode(0755))
	}
}

func TestSpliceEmptySource(t *testing.T) {
	dir := t.TempDir()
	source := writeTestFile(t, dir, "source.txt", "")
	target := writeTestFile(t, dir, "target.txt", "line1\nline2\n")

	config := Config{Source: source, Target: target, Mode: "append"}
	result, err := splice(config)
	if err != nil {
		t.Fatalf("splice failed: %v", err)
	}

	got := readTestFile(t, target)
	want := "line1\nline2\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if result.LinesAdded != 0 {
		t.Errorf("LinesAdded = %d, want 0", result.LinesAdded)
	}
}
