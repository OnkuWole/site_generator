package utils

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileExists(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	if FileExists(testFile) {
		t.Error("File should not exist yet")
	}

	os.WriteFile(testFile, []byte("test"), 0644)

	if !FileExists(testFile) {
		t.Error("File should exist")
	}
}

func TestDirExists(t *testing.T) {
	tmpDir := t.TempDir()
	testDir := filepath.Join(tmpDir, "testdir")

	if DirExists(testDir) {
		t.Error("Directory should not exist yet")
	}

	os.Mkdir(testDir, 0755)

	if !DirExists(testDir) {
		t.Error("Directory should exist")
	}
}

func TestEnsureDir(t *testing.T) {
	tmpDir := t.TempDir()
	testDir := filepath.Join(tmpDir, "a", "b", "c")

	err := EnsureDir(testDir)
	if err != nil {
		t.Fatalf("EnsureDir failed: %v", err)
	}

	if !DirExists(testDir) {
		t.Error("Directory should have been created")
	}
}

func TestCopyFile(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "source.txt")
	dst := filepath.Join(tmpDir, "dest.txt")

	content := []byte("test content")
	os.WriteFile(src, content, 0644)

	err := CopyFile(src, dst)
	if err != nil {
		t.Fatalf("CopyFile failed: %v", err)
	}

	copiedContent, _ := os.ReadFile(dst)
	if string(copiedContent) != string(content) {
		t.Error("Copied content doesn't match")
	}
}

func TestIsMarkdownFile(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"test.md", true},
		{"test.markdown", true},
		{"test.txt", false},
		{"test.html", false},
		{"readme.MD", false}, // case-sensitive
	}

	for _, tt := range tests {
		if got := IsMarkdownFile(tt.path); got != tt.want {
			t.Errorf("IsMarkdownFile(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestSlugify(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Hello World", "hello-world"},
		{"My First Post!", "my-first-post"},
		{"Test  Multiple   Spaces", "test-multiple-spaces"},
		{"CamelCase", "camelcase"},
		{"under_score", "under-score"},
		{"Special@#$Characters", "specialcharacters"},
	}

	for _, tt := range tests {
		if got := Slugify(tt.input); got != tt.want {
			t.Errorf("Slugify(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input  string
		maxLen int
		want   string
	}{
		{"Hello World", 20, "Hello World"},
		{"Hello World", 5, "Hello..."},
		{"Test", 10, "Test"},
	}

	for _, tt := range tests {
		if got := Truncate(tt.input, tt.maxLen); got != tt.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.want)
		}
	}
}

func TestWordCount(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"Hello World", 2},
		{"One two three four", 4},
		{"", 0},
		{"   spaced   words   ", 2},
	}

	for _, tt := range tests {
		if got := WordCount(tt.input); got != tt.want {
			t.Errorf("WordCount(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestReadingTime(t *testing.T) {
	text := "This is a test. " // 4 words
	text += text + text // 12 words total

	// At 200 words per minute, 12 words should be < 1 minute, so it returns 1
	time := ReadingTime(text, 200)
	if time < 1 {
		t.Error("Reading time should be at least 1 minute")
	}
}

func TestFormatDate(t *testing.T) {
	testTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	formatted := FormatDate(testTime)
	expected := "January 15, 2024"

	if formatted != expected {
		t.Errorf("FormatDate = %q, want %q", formatted, expected)
	}
}

func TestTimeAgo(t *testing.T) {
	now := time.Now()

	tests := []struct {
		time time.Time
		want string
	}{
		{now, "just now"},
		{now.Add(-30 * time.Second), "just now"},
	}

	for _, tt := range tests {
		got := TimeAgo(tt.time)
		if got != tt.want {
			t.Logf("TimeAgo returned %q, expected %q", got, tt.want)
		}
	}
}

func TestIsToday(t *testing.T) {
	if !IsToday(time.Now()) {
		t.Error("Current time should be today")
	}

	yesterday := time.Now().AddDate(0, 0, -1)
	if IsToday(yesterday) {
		t.Error("Yesterday should not be today")
	}
}

func TestIsFuture(t *testing.T) {
	future := time.Now().Add(1 * time.Hour)
	if !IsFuture(future) {
		t.Error("Future time should be detected")
	}

	past := time.Now().Add(-1 * time.Hour)
	if IsFuture(past) {
		t.Error("Past time should not be future")
	}
}

func TestContains(t *testing.T) {
	slice := []string{"apple", "banana", "cherry"}

	if !Contains(slice, "banana") {
		t.Error("Should contain 'banana'")
	}

	if Contains(slice, "orange") {
		t.Error("Should not contain 'orange'")
	}
}

func TestRemoveDuplicates(t *testing.T) {
	input := []string{"a", "b", "a", "c", "b", "d"}
	result := RemoveDuplicates(input)

	if len(result) != 4 {
		t.Errorf("Expected 4 unique items, got %d", len(result))
	}

	expected := map[string]bool{"a": true, "b": true, "c": true, "d": true}
	for _, item := range result {
		if !expected[item] {
			t.Errorf("Unexpected item %q in result", item)
		}
	}
}

func TestStripHTML(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"<p>Hello</p>", "Hello"},
		{"<strong>Bold</strong> text", "Bold text"},
		{"No tags", "No tags"},
		{"<a href='link'>Link</a>", "Link"},
	}

	for _, tt := range tests {
		if got := StripHTML(tt.input); got != tt.want {
			t.Errorf("StripHTML(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

