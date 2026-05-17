# Product Specification: Password Generator CLI

## 1. Overview

A lightweight, fast, and secure command-line tool written in Go that generates strong, random passwords. It defaults to highly secure settings but offers granular control over password length and character composition via inclusion flags.

## 2. Technical Stack & Architecture

- **Language:** Go (Golang)
- **Dependencies:** strictly **Zero Dependencies**. Use only the Go Standard Library.
- **CLI Parsing:** Use the standard `flag` package. Bind short and long flags to the same variable references.
- **Randomness:** Use `crypto/rand` for cryptographically secure random number generation. **Do not** use `math/rand`.

## 3. Functional Requirements

- **Single Output:** Generates exactly one password per command execution.
- **Standard Output:** Prints the raw password directly to `stdout` with a trailing newline (ideal for piping to `pbcopy`, `xclip`, or files).
- **Length Constraints:** Strict minimum of 6 characters and a maximum of 64 characters.
- **Default Behavior:** If executed with no flags, it generates a 16-character password containing a mix of uppercase, lowercase, numbers, and symbols.
- **Inclusion Logic:** If _any_ character type flag (`-u`, `-l`, `-n`, `-s`) is provided, the default "all types" behavior is overridden. The generator will _only_ use the specifically requested character sets.
- **Guarantee Rule:** The output _must_ contain at least one character from every requested (or default) character set.

## 4. CLI Design & Interface

The CLI will accept the following flags. Both short and long versions should map to the same internal state.

| Short | Long          | Type    | Default   | Description                              |
| :---- | :------------ | :------ | :-------- | :--------------------------------------- |
| `-L`  | `--length`    | Integer | `16`      | Length of the generated password (6-64). |
| `-u`  | `--uppercase` | Boolean | `false`\* | Include uppercase letters.               |
| `-l`  | `--lowercase` | Boolean | `false`\* | Include lowercase letters.               |
| `-n`  | `--numbers`   | Boolean | `false`\* | Include numbers.                         |
| `-s`  | `--symbols`   | Boolean | `false`\* | Include safe symbols.                    |

_\*Note on Defaults:_ Internally, if all boolean flags are `false` after parsing, the application must set them all to `true` to achieve the default "mix of all" behavior.

## 5. Data Handling & Character Sets

To maximize readability and avoid user confusion, visually ambiguous characters (e.g., `l`, `1`, `I`, `O`, `0`) are excluded from the generation pools.

The strict character sets to be used are:

- **Lowercase:** `abcdefghijkmnopqrstuvwxyz` _(excludes 'l')_
- **Uppercase:** `ABCDEFGHJKLMNPQRSTUVWXYZ` _(excludes 'I', 'O')_
- **Numbers:** `23456789` _(excludes '1', '0')_
- **Symbols:** `!@#$%^&*_-` _(safe subset, avoids quotes and HTML-breaking chars)_

### Generation Algorithm

To satisfy the "Guarantee Rule" and ensure randomness:

1. Identify the selected character pools.
2. Select exactly one random character from _each_ selected pool and add it to an array. (e.g., if uppercase and numbers are selected, pick 1 uppercase and 1 number).
3. Combine all selected pools into one master string/slice.
4. For the remaining length of the password (`Total Length - Number of selected pools`), randomly select characters from the combined master pool and add them to the array.
5. **Shuffle** the resulting array securely using `crypto/rand` to ensure the "guaranteed" characters aren't always at the beginning of the string.
6. Join the array into a string and print it.

## 6. Error Handling Strategy

- **Length out of bounds:** If the user specifies `-L 5` or `-L 65`, print an error message to `stderr` (e.g., `Error: Length must be between 6 and 64 inclusive.`) and exit with a non-zero status code (`os.Exit(1)`).
- **Invalid Flag Usage:** Standard `flag` package parse errors (e.g., passing a string to the length integer flag) should trigger the default `flag.Usage()` output and exit with status code `1`.
- **Randomness Failure:** If `crypto/rand` fails to read bytes (highly unlikely but possible on compromised OS), log a fatal error to `stderr` and exit. Do not fallback to insecure generation.

## 7. Testing Plan

A robust test suite using Go's standard `testing` package is required.

### Unit Tests

- **TestCharacterGuarantee:** Generate 1000 passwords with specific flag combinations (e.g., `-u -n`) and assert via Regex or strings.ContainsAny that _every_ generated password contains at least one uppercase and one number.
- **TestAmbiguityExclusion:** Generate 1000 passwords utilizing all pools. Assert that characters `l`, `1`, `I`, `O`, `0` never appear.
- **TestLength:** Test the bounds of the generator function. Ensure asking for 6 returns 6, asking for 64 returns 64.
- **TestShuffle:** Mock or observe the generation to ensure the guaranteed characters from Step 2 of the algorithm do not always appear at indexes 0, 1, 2, etc.

### Integration Tests

- **TestCLIArgs:** Run the compiled binary using `os/exec` with various arguments.
  - No args -> Expect 16 char string, exit code 0.
  - `-L 20` -> Expect 20 char string, exit code 0.
  - `-L 4` -> Expect `stderr` output, exit code 1.
  - `-L 100` -> Expect `stderr` output, exit code 1.
  - `-u -s -L 10` -> Expect 10 char string, only uppercase and symbols, exit code 0.
