package generator

import (
	"crypto/rand"
	"errors"
	"math/big"
)

// Character pools with visually ambiguous characters excluded.
const (
	lowercase = "abcdefghijkmnopqrstuvwxyz"
	uppercase = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	numbers   = "23456789"
	symbols   = "!@#$%^&*_-"
)

// Options configures password generation parameters.
type Options struct {
	Length           int
	IncludeUppercase bool
	IncludeLowercase bool
	IncludeNumbers   bool
	IncludeSymbols   bool
}

// SecureInt returns a cryptographically secure random integer in the range [0, max).
// It uses crypto/rand.Int which is safe for security-sensitive operations.
func SecureInt(max int) (int, error) {
	if max <= 0 {
		return 0, nil
	}

	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}

	return int(n.Int64()), nil
}

// Shuffle shuffles a slice of runes in-place using the Fisher-Yates algorithm.
// It uses SecureInt for cryptographically secure random index selection.
func Shuffle(slice []rune) error {
	n := len(slice)
	if n <= 1 {
		return nil
	}

	for i := n - 1; i > 0; i-- {
		j, err := SecureInt(i + 1)
		if err != nil {
			return err
		}
		slice[i], slice[j] = slice[j], slice[i]
	}

	return nil
}

// GeneratePassword generates a password based on the provided options.
// It validates that the length is between 6 and 64 inclusive.
// For each enabled character type, it guarantees at least one character from that pool.
func GeneratePassword(opts Options) (string, error) {
	// Validate length bounds
	if opts.Length < 6 || opts.Length > 64 {
		return "", errors.New("password length must be between 6 and 64 inclusive")
	}

	password := make([]rune, 0, opts.Length)
	var masterPool string

	// Guarantee rule: select exactly one character from each enabled pool
	if opts.IncludeLowercase {
		idx, err := SecureInt(len(lowercase))
		if err != nil {
			return "", err
		}
		password = append(password, rune(lowercase[idx]))
		masterPool += lowercase
	}

	if opts.IncludeUppercase {
		idx, err := SecureInt(len(uppercase))
		if err != nil {
			return "", err
		}
		password = append(password, rune(uppercase[idx]))
		masterPool += uppercase
	}

	if opts.IncludeNumbers {
		idx, err := SecureInt(len(numbers))
		if err != nil {
			return "", err
		}
		password = append(password, rune(numbers[idx]))
		masterPool += numbers
	}

	if opts.IncludeSymbols {
		idx, err := SecureInt(len(symbols))
		if err != nil {
			return "", err
		}
		password = append(password, rune(symbols[idx]))
		masterPool += symbols
	}

	// Check if at least one character type was selected
	if masterPool == "" {
		return "", errors.New("at least one character type must be selected")
	}

	// Fill remaining length with random characters from masterPool
	remaining := opts.Length - len(password)
	for i := 0; i < remaining; i++ {
		idx, err := SecureInt(len(masterPool))
		if err != nil {
			return "", err
		}
		password = append(password, rune(masterPool[idx]))
	}

	// Shuffle to ensure guaranteed characters aren't always at the beginning
	if err := Shuffle(password); err != nil {
		return "", err
	}

	return string(password), nil
}
