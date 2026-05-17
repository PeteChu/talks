package main

import (
	"flag"
	"fmt"
	"os"

	"llm-codegen-workflow/generator"
)

// parseFlags parses command-line flags and returns generator.Options.
// It handles both short and long flags mapped to the same variables.
// If no character type flags are provided, all types are enabled by default.
func parseFlags(args []string) generator.Options {
	var (
		length    int
		uppercase bool
		lowercase bool
		numbers   bool
		symbols   bool
	)

	fs := flag.NewFlagSet("password-generator", flag.ContinueOnError)
	fs.IntVar(&length, "length", 16, "password length")
	fs.IntVar(&length, "L", 16, "password length (shorthand)")
	fs.BoolVar(&uppercase, "uppercase", false, "include uppercase letters")
	fs.BoolVar(&uppercase, "u", false, "include uppercase letters (shorthand)")
	fs.BoolVar(&lowercase, "lowercase", false, "include lowercase letters")
	fs.BoolVar(&lowercase, "l", false, "include lowercase letters (shorthand)")
	fs.BoolVar(&numbers, "numbers", false, "include numbers")
	fs.BoolVar(&numbers, "n", false, "include numbers (shorthand)")
	fs.BoolVar(&symbols, "symbols", false, "include symbols")
	fs.BoolVar(&symbols, "s", false, "include symbols (shorthand)")

	// Parse the provided arguments
	_ = fs.Parse(args)

	opts := generator.Options{
		Length:           length,
		IncludeUppercase: uppercase,
		IncludeLowercase: lowercase,
		IncludeNumbers:   numbers,
		IncludeSymbols:   symbols,
	}

	// Default behavior: if no character type is selected, enable all
	if !opts.IncludeUppercase && !opts.IncludeLowercase && !opts.IncludeNumbers && !opts.IncludeSymbols {
		opts.IncludeUppercase = true
		opts.IncludeLowercase = true
		opts.IncludeNumbers = true
		opts.IncludeSymbols = true
	}

	return opts
}

func main() {
	opts := parseFlags(os.Args[1:])

	password, err := generator.GeneratePassword(opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(password)
}
