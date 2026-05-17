package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"llm-codegen-workflow/generator"
)

var binaryPath string

func TestMain(m *testing.M) {
	// Build the binary before running tests
	tmpDir, err := os.MkdirTemp("", "password-generator-test-*")
	if err != nil {
		panic("failed to create temp directory: " + err.Error())
	}
	defer os.RemoveAll(tmpDir)

	binaryPath = tmpDir + "/password-generator"
	cmd := exec.Command("go", "build", "-o", binaryPath, ".")
	cmd.Dir = "."
	if out, err := cmd.CombinedOutput(); err != nil {
		panic("failed to build binary: " + err.Error() + "\n" + string(out))
	}

	// Run tests
	code := m.Run()
	os.Exit(code)
}

func TestParseFlags_NoFlags(t *testing.T) {
	opts := parseFlags([]string{})

	if opts.Length != 16 {
		t.Errorf("expected Length=16, got %d", opts.Length)
	}

	// Default behavior: all character types should be enabled
	if !opts.IncludeUppercase {
		t.Error("expected IncludeUppercase=true (default)")
	}
	if !opts.IncludeLowercase {
		t.Error("expected IncludeLowercase=true (default)")
	}
	if !opts.IncludeNumbers {
		t.Error("expected IncludeNumbers=true (default)")
	}
	if !opts.IncludeSymbols {
		t.Error("expected IncludeSymbols=true (default)")
	}
}

func TestParseFlags_OnlyUppercase(t *testing.T) {
	opts := parseFlags([]string{"-u"})

	if opts.Length != 16 {
		t.Errorf("expected Length=16, got %d", opts.Length)
	}

	if !opts.IncludeUppercase {
		t.Error("expected IncludeUppercase=true")
	}
	if opts.IncludeLowercase {
		t.Error("expected IncludeLowercase=false")
	}
	if opts.IncludeNumbers {
		t.Error("expected IncludeNumbers=false")
	}
	if opts.IncludeSymbols {
		t.Error("expected IncludeSymbols=false")
	}
}

func TestParseFlags_LongForm(t *testing.T) {
	opts := parseFlags([]string{"--uppercase"})

	if !opts.IncludeUppercase {
		t.Error("expected IncludeUppercase=true")
	}
	if opts.IncludeLowercase {
		t.Error("expected IncludeLowercase=false")
	}
	if opts.IncludeNumbers {
		t.Error("expected IncludeNumbers=false")
	}
	if opts.IncludeSymbols {
		t.Error("expected IncludeSymbols=false")
	}
}

func TestParseFlags_CustomLength(t *testing.T) {
	opts := parseFlags([]string{"-L", "24"})

	if opts.Length != 24 {
		t.Errorf("expected Length=24, got %d", opts.Length)
	}
}

func TestParseFlags_CustomLengthLongForm(t *testing.T) {
	opts := parseFlags([]string{"--length", "32"})

	if opts.Length != 32 {
		t.Errorf("expected Length=32, got %d", opts.Length)
	}
}

func TestParseFlags_MultipleFlags(t *testing.T) {
	opts := parseFlags([]string{"-u", "-n", "-s"})

	if !opts.IncludeUppercase {
		t.Error("expected IncludeUppercase=true")
	}
	if opts.IncludeLowercase {
		t.Error("expected IncludeLowercase=false")
	}
	if !opts.IncludeNumbers {
		t.Error("expected IncludeNumbers=true")
	}
	if !opts.IncludeSymbols {
		t.Error("expected IncludeSymbols=true")
	}
}

func TestParseFlags_AllFlags(t *testing.T) {
	opts := parseFlags([]string{"-u", "-l", "-n", "-s"})

	if !opts.IncludeUppercase {
		t.Error("expected IncludeUppercase=true")
	}
	if !opts.IncludeLowercase {
		t.Error("expected IncludeLowercase=true")
	}
	if !opts.IncludeNumbers {
		t.Error("expected IncludeNumbers=true")
	}
	if !opts.IncludeSymbols {
		t.Error("expected IncludeSymbols=true")
	}
}

func TestParseFlags_ReturnsGeneratorOptions(t *testing.T) {
	// Verify the return type is generator.Options
	var _ generator.Options = parseFlags([]string{})
}

// Integration tests using os/exec

func TestCLIArgs_Default(t *testing.T) {
	cmd := exec.Command(binaryPath)
	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf("expected exit code 0, got error: %v\noutput: %s", err, output)
	}

	// Assert stdout length is 17 (16 chars + newline)
	if len(output) != 17 {
		t.Errorf("expected output length 17, got %d: %q", len(output), output)
	}
}

func TestCLIArgs_Length(t *testing.T) {
	cmd := exec.Command(binaryPath, "-L", "20")
	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf("expected exit code 0, got error: %v\noutput: %s", err, output)
	}

	// Assert stdout length is 21 (20 chars + newline)
	if len(output) != 21 {
		t.Errorf("expected output length 21, got %d: %q", len(output), output)
	}
}

func TestCLIArgs_OutOfBounds(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		length int
	}{
		{"TooShort", []string{"-L", "4"}, 4},
		{"TooLong", []string{"-L", "100"}, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binaryPath, tt.args...)
			output, err := cmd.CombinedOutput()

			if err == nil {
				t.Fatalf("expected exit code 1, got 0\noutput: %s", output)
			}

			// Assert stderr contains an error message (non-empty output)
			if len(output) == 0 {
				t.Errorf("expected stderr to contain error message, got empty output")
			}
		})
	}
}

func TestCLIArgs_Flags(t *testing.T) {
	cmd := exec.Command(binaryPath, "-u", "-s", "-L", "10")
	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf("expected exit code 0, got error: %v\noutput: %s", err, output)
	}

	// Assert stdout length is 11 (10 chars + newline)
	if len(output) != 11 {
		t.Errorf("expected output length 11, got %d: %q", len(output), output)
	}

	// Assert that only uppercase and symbols are present (excluding newline)
	password := strings.TrimSuffix(string(output), "\n")
	for _, ch := range password {
		isUppercase := ch >= 'A' && ch <= 'Z'
		isSymbol := strings.ContainsRune("!@#$%^&*_-", ch)
		if !isUppercase && !isSymbol {
			t.Errorf("unexpected character %q in password: %s", ch, password)
		}
	}
}
