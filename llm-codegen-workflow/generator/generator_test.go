package generator

import (
	"fmt"
	"strings"
	"testing"
)

func TestSecureInt(t *testing.T) {
	t.Run("valid range", func(t *testing.T) {
		max := 100
		for i := 0; i < 1000; i++ {
			val, err := SecureInt(max)
			if err != nil {
				t.Fatalf("SecureInt(%d) returned error: %v", max, err)
			}
			if val < 0 || val >= max {
				t.Errorf("SecureInt(%d) = %d, expected value in range [0, %d)", max, val, max)
			}
		}
	})

	t.Run("max equals 1", func(t *testing.T) {
		val, err := SecureInt(1)
		if err != nil {
			t.Fatalf("SecureInt(1) returned error: %v", err)
		}
		if val != 0 {
			t.Errorf("SecureInt(1) = %d, expected 0", val)
		}
	})

	t.Run("max equals 0", func(t *testing.T) {
		val, err := SecureInt(0)
		if err != nil {
			t.Fatalf("SecureInt(0) returned error: %v", err)
		}
		if val != 0 {
			t.Errorf("SecureInt(0) = %d, expected 0", val)
		}
	})

	t.Run("negative max", func(t *testing.T) {
		val, err := SecureInt(-5)
		if err != nil {
			t.Fatalf("SecureInt(-5) returned error: %v", err)
		}
		if val != 0 {
			t.Errorf("SecureInt(-5) = %d, expected 0", val)
		}
	})

	t.Run("large max", func(t *testing.T) {
		max := 1000000
		for i := 0; i < 100; i++ {
			val, err := SecureInt(max)
			if err != nil {
				t.Fatalf("SecureInt(%d) returned error: %v", max, err)
			}
			if val < 0 || val >= max {
				t.Errorf("SecureInt(%d) = %d, expected value in range [0, %d)", max, val, max)
			}
		}
	})
}

func TestShuffle(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		slice := []rune{}
		err := Shuffle(slice)
		if err != nil {
			t.Fatalf("Shuffle([]) returned error: %v", err)
		}
	})

	t.Run("single element", func(t *testing.T) {
		slice := []rune{'a'}
		err := Shuffle(slice)
		if err != nil {
			t.Fatalf("Shuffle([a]) returned error: %v", err)
		}
		if slice[0] != 'a' {
			t.Errorf("Shuffle modified single element slice")
		}
	})

	t.Run("multiple elements change order", func(t *testing.T) {
		original := []rune{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'}
		changed := false

		for i := 0; i < 50; i++ {
			slice := make([]rune, len(original))
			copy(slice, original)

			err := Shuffle(slice)
			if err != nil {
				t.Fatalf("Shuffle iteration %d returned error: %v", i, err)
			}

			for j, v := range slice {
				if v != original[j] {
					changed = true
					break
				}
			}
			if changed {
				break
			}
		}

		if !changed {
			t.Error("Shuffle did not change the order of elements after 50 iterations")
		}
	})

	t.Run("preserves elements", func(t *testing.T) {
		original := []rune{'a', 'b', 'c', 'd', 'e'}
		slice := make([]rune, len(original))
		copy(slice, original)

		err := Shuffle(slice)
		if err != nil {
			t.Fatalf("Shuffle returned error: %v", err)
		}

		if len(slice) != len(original) {
			t.Errorf("Shuffle changed slice length: got %d, want %d", len(slice), len(original))
		}

		originalCount := make(map[rune]int)
		shuffledCount := make(map[rune]int)
		for _, v := range original {
			originalCount[v]++
		}
		for _, v := range slice {
			shuffledCount[v]++
		}

		for k, v := range originalCount {
			if shuffledCount[k] != v {
				t.Errorf("Element %q count mismatch: got %d, want %d", k, shuffledCount[k], v)
			}
		}
	})
}

func TestGeneratePassword_LengthValidation(t *testing.T) {
	t.Run("length 5 returns error", func(t *testing.T) {
		opts := Options{
			Length:           5,
			IncludeLowercase: true,
		}
		_, err := GeneratePassword(opts)
		if err == nil {
			t.Error("GeneratePassword with length 5 should return error")
		}
	})

	t.Run("length 6 is valid", func(t *testing.T) {
		opts := Options{
			Length:           6,
			IncludeLowercase: true,
		}
		password, err := GeneratePassword(opts)
		if err != nil {
			t.Errorf("GeneratePassword with length 6 returned error: %v", err)
		}
		if len(password) != 6 {
			t.Errorf("Expected password length 6, got %d", len(password))
		}
	})

	t.Run("length 64 is valid", func(t *testing.T) {
		opts := Options{
			Length:           64,
			IncludeLowercase: true,
		}
		password, err := GeneratePassword(opts)
		if err != nil {
			t.Errorf("GeneratePassword with length 64 returned error: %v", err)
		}
		if len(password) != 64 {
			t.Errorf("Expected password length 64, got %d", len(password))
		}
	})

	t.Run("length 65 returns error", func(t *testing.T) {
		opts := Options{
			Length:           65,
			IncludeLowercase: true,
		}
		_, err := GeneratePassword(opts)
		if err == nil {
			t.Error("GeneratePassword with length 65 should return error")
		}
	})
}

func TestGeneratePassword_NoCharacterTypes(t *testing.T) {
	opts := Options{
		Length:           10,
		IncludeLowercase: false,
		IncludeUppercase: false,
		IncludeNumbers:   false,
		IncludeSymbols:   false,
	}
	_, err := GeneratePassword(opts)
	if err == nil {
		t.Error("GeneratePassword with no character types selected should return error")
	}
}

func TestGeneratePassword_GuaranteeRule(t *testing.T) {
	t.Run("all types selected", func(t *testing.T) {
		opts := Options{
			Length:           12,
			IncludeLowercase: true,
			IncludeUppercase: true,
			IncludeNumbers:   true,
			IncludeSymbols:   true,
		}
		password, err := GeneratePassword(opts)
		if err != nil {
			t.Fatalf("GeneratePassword returned error: %v", err)
		}
		if len(password) != 12 {
			t.Errorf("Expected password length 12, got %d", len(password))
		}
	})

	t.Run("only lowercase", func(t *testing.T) {
		opts := Options{
			Length:           10,
			IncludeLowercase: true,
		}
		password, err := GeneratePassword(opts)
		if err != nil {
			t.Fatalf("GeneratePassword returned error: %v", err)
		}
		if len(password) != 10 {
			t.Errorf("Expected password length 10, got %d", len(password))
		}
	})
}

func TestCharacterGuarantee(t *testing.T) {
	opts := Options{
		Length:           12,
		IncludeLowercase: true,
		IncludeUppercase: true,
		IncludeNumbers:   true,
		IncludeSymbols:   false,
	}

	const uppercaseSet = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	const numberSet = "23456789"

	for i := 0; i < 1000; i++ {
		password, err := GeneratePassword(opts)
		if err != nil {
			t.Fatalf("GeneratePassword iteration %d returned error: %v", i, err)
		}

		if !strings.ContainsAny(password, uppercaseSet) {
			t.Errorf("Password %d (%q) does not contain any uppercase letter", i, password)
		}
		if !strings.ContainsAny(password, numberSet) {
			t.Errorf("Password %d (%q) does not contain any number", i, password)
		}
	}
}

func TestAmbiguityExclusion(t *testing.T) {
	opts := Options{
		Length:           16,
		IncludeLowercase: true,
		IncludeUppercase: true,
		IncludeNumbers:   true,
		IncludeSymbols:   true,
	}

	// Characters that should NEVER appear
	ambiguous := "l1I0O"

	for i := 0; i < 1000; i++ {
		password, err := GeneratePassword(opts)
		if err != nil {
			t.Fatalf("GeneratePassword iteration %d returned error: %v", i, err)
		}

		for _, char := range ambiguous {
			if strings.ContainsRune(password, char) {
				t.Errorf("Password %d (%q) contains ambiguous character %q", i, password, char)
			}
		}
	}
}

func TestLength(t *testing.T) {
	testCases := []int{6, 16, 64}

	for _, length := range testCases {
		t.Run(fmt.Sprintf("length_%d", length), func(t *testing.T) {
			opts := Options{
				Length:           length,
				IncludeLowercase: true,
				IncludeUppercase: true,
				IncludeNumbers:   true,
				IncludeSymbols:   true,
			}

			password, err := GeneratePassword(opts)
			if err != nil {
				t.Fatalf("GeneratePassword returned error: %v", err)
			}

			if len(password) != length {
				t.Errorf("Expected password length %d, got %d", length, len(password))
			}
		})
	}
}
