package hostevent

import (
	"testing"
	"time"
)

func TestTextMatch(t *testing.T) {
	api := NewTextAPI()

	tests := []struct {
		text    string
		pattern string
		expect  bool
	}{
		{"hello world", "hello*", true},
		{"hello world", "*world", true},
		{"hello world", "hello?world", true},
		{"hello world", "hello", false},
		{"test123", "test???", true},
		{"abc", "*", true},
	}

	for _, tt := range tests {
		result := api.Match(tt.text, tt.pattern)
		if result != tt.expect {
			t.Errorf("Match(%q, %q) = %v, expected %v", tt.text, tt.pattern, result, tt.expect)
		}
	}
}

func TestTextMatchRegex(t *testing.T) {
	api := NewTextAPI()

	matched, err := api.MatchRegex("hello123", `\d+`)
	if err != nil {
		t.Fatalf("MatchRegex error: %v", err)
	}
	if !matched {
		t.Error("Expected match")
	}

	matched, err = api.MatchRegex("hello", `\d+`)
	if err != nil {
		t.Fatalf("MatchRegex error: %v", err)
	}
	if matched {
		t.Error("Expected no match")
	}
}

func TestTextFindAll(t *testing.T) {
	api := NewTextAPI()

	results := api.FindAll("abc123def456", `\d+`)
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}
}

func TestTextReplace(t *testing.T) {
	api := NewTextAPI()

	result := api.Replace("hello world", "world", "go")
	if result != "hello go" {
		t.Errorf("Expected 'hello go', got '%s'", result)
	}
}

func TestTextFormatDate(t *testing.T) {
	api := NewTextAPI()

	tm := time.Date(2026, 12, 10, 14, 30, 45, 0, time.UTC)

	tests := []struct {
		format string
		expect string
	}{
		{"YYYY-MM-DD", "2026-12-10"},
		{"YYYY/MM/DD", "2026/12/10"},
		{"HH:mm:ss", "14:30:45"},
		{"YYYY-MM-DD HH:mm:ss", "2026-12-10 14:30:45"},
	}

	for _, tt := range tests {
		result := api.FormatDate(tm, tt.format)
		if result != tt.expect {
			t.Errorf("FormatDate(%q) = %q, expected %q", tt.format, result, tt.expect)
		}
	}
}

func TestTextFormatNumber(t *testing.T) {
	api := NewTextAPI()

	tests := []struct {
		num    float64
		format string
		expect string
	}{
		{1234.5, ",.2f", "1,234.50"},
		{0.1234, "%", "12.34%"},
		{1000000, ",.0f", "1,000,000"},
	}

	for _, tt := range tests {
		result := api.FormatNumber(tt.num, tt.format)
		if result != tt.expect {
			t.Errorf("FormatNumber(%v, %q) = %q, expected %q", tt.num, tt.format, result, tt.expect)
		}
	}
}

func TestTextTruncate(t *testing.T) {
	api := NewTextAPI()

	result := api.Truncate("hello world", 8, "...")
	if result != "hello..." {
		t.Errorf("Expected 'hello...', got '%s'", result)
	}

	result = api.Truncate("short", 10, "...")
	if result != "short" {
		t.Errorf("Expected 'short', got '%s'", result)
	}
}

func TestTextWordCount(t *testing.T) {
	api := NewTextAPI()

	tests := []struct {
		text   string
		expect int
	}{
		{"hello world", 10},
		{"你好世界", 4},
		{"  spaces  ", 6},
		{"", 0},
	}

	for _, tt := range tests {
		result := api.WordCount(tt.text)
		if result != tt.expect {
			t.Errorf("WordCount(%q) = %d, expected %d", tt.text, result, tt.expect)
		}
	}
}

func TestTextLineCount(t *testing.T) {
	api := NewTextAPI()

	tests := []struct {
		text   string
		expect int
	}{
		{"hello\nworld", 2},
		{"one", 1},
		{"a\nb\nc", 3},
		{"", 0},
	}

	for _, tt := range tests {
		result := api.LineCount(tt.text)
		if result != tt.expect {
			t.Errorf("LineCount(%q) = %d, expected %d", tt.text, result, tt.expect)
		}
	}
}

func TestTextCaseConversion(t *testing.T) {
	api := NewTextAPI()

	// 驼峰
	result := api.ToCamelCase("hello_world")
	if result != "helloWorld" {
		t.Errorf("ToCamelCase('hello_world') = %q, expected 'helloWorld'", result)
	}

	// 蛇形
	result = api.ToSnakeCase("helloWorld")
	if result != "hello_world" {
		t.Errorf("ToSnakeCase('helloWorld') = %q, expected 'hello_world'", result)
	}

	// 短横线
	result = api.ToKebabCase("helloWorld")
	if result != "hello-world" {
		t.Errorf("ToKebabCase('helloWorld') = %q, expected 'hello-world'", result)
	}
}
