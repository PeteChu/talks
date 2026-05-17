# Password Generator CLI - Implementation Checklist

## Project Setup
- [x] Initialize Go module (`go mod init <module-name>`).
- [x] Create directory structure (`/generator` package and root `main.go`).

## Step 1: Secure Random Utilities
- [x] Create `generator/generator.go`.
- [x] Implement `SecureInt(max int) (int, error)` using `crypto/rand` and `math/big`. Do NOT use `math/rand`.
- [x] Implement `Shuffle(slice []rune) error` using the Fisher-Yates shuffle algorithm and `SecureInt`.
- [x] Create `generator/generator_test.go`.
- [x] Write unit test for `SecureInt` to ensure it stays within bounds [0, max-1] and handles errors gracefully.
- [x] Write unit test for `Shuffle` to ensure it successfully changes the order of a known slice over multiple iterations.

## Step 2: Character Sets & Core Generator Setup
- [x] In `generator/generator.go`, define unexported string constants for character pools:
  - [x] Lowercase: `abcdefghijkmnopqrstuvwxyz` (excludes `l`).
  - [x] Uppercase: `ABCDEFGHJKLMNPQRSTUVWXYZ` (excludes `I`, `O`).
  - [x] Numbers: `23456789` (excludes `1`, `0`).
  - [x] Symbols: `!@#$%^&*_-`.
- [x] Define `Options` struct with fields: `Length` (int), `IncludeUppercase`, `IncludeLowercase`, `IncludeNumbers`, `IncludeSymbols` (all bools).
- [x] Create skeleton for `GeneratePassword(opts Options) (string, error)`.
- [x] Implement length validation in `GeneratePassword` (must be between 6 and 64 inclusive). Return error if out of bounds.
- [x] Implement the "Guarantee Rule": For each `true` boolean flag, select exactly one random character from its pool and add to the `password` rune slice.
- [x] Build the `masterPool` string by appending the full constant string of each selected pool.
- [x] Handle edge case: Return an error if `masterPool` is empty (no flags selected/invalid state).
- [x] Write unit tests in `generator_test.go` verifying the `Options` length validation bounds (e.g., test 5, 6, 64, 65).

## Step 3: Generator Completion & Shuffle
- [x] Complete `GeneratePassword` logic: Calculate remaining length needed (`opts.Length - len(password)`).
- [x] Loop for the remaining length, selecting random characters from the combined `masterPool` using `SecureInt`, and append to the `password` slice.
- [x] Call `Shuffle` on the `password` slice so the guaranteed characters from Step 2 aren't always at the beginning.
- [x] Return the final `password` slice as a string.
- [x] Write rigorous unit test `TestCharacterGuarantee`: Generate 1000 passwords with specific flags (e.g., `-u -n`) and verify *every* output contains at least one uppercase and one number.
- [x] Write rigorous unit test `TestAmbiguityExclusion`: Generate 1000 passwords with all pools active and verify `l`, `1`, `I`, `O`, `0` NEVER appear.
- [x] Write rigorous unit test `TestLength`: Verify requesting lengths of 6, 16, and 64 return strings of exactly those lengths.

## Step 4: CLI Flag Parsing & Validation
- [x] Create `main.go`.
- [x] Set up standard `flag` package variables mapping short and long flags to the same pointers:
  - [x] `-L` / `--length` (default 16).
  - [x] `-u` / `--uppercase` (default false).
  - [x] `-l` / `--lowercase` (default false).
  - [x] `-n` / `--numbers` (default false).
  - [x] `-s` / `--symbols` (default false).
- [x] Write `parseFlags() generator.Options` function.
- [x] Implement "Default Behavior" logic in `parseFlags`: If all boolean flags are `false` after parsing, forcefully set them all to `true` in the returned `Options` struct.
- [x] Create `main_test.go`.
- [x] Write unit test for `parseFlags` logic (abstract parsing to accept string slices for testability) to verify default behavior vs explicit subset selection.

## Step 5: Wiring & Integration Testing
- [ ] Wire `main()` function: Call `parseFlags()` and pass the resulting `Options` to `generator.GeneratePassword()`.
- [ ] Implement error handling in `main()`: Print generation/validation errors to `os.Stderr` and exit with `os.Exit(1)`.
- [ ] Implement success output in `main()`: Print the generated password to `os.Stdout` with a trailing newline (`fmt.Println`).
- [ ] In `main_test.go`, set up a `TestMain` or test helper to compile the binary using `go build` to a temporary location.
- [ ] Write integration test `TestCLIArgs_Default`: Run binary with no args -> assert exit code 0, stdout length 17 (16 + newline).
- [ ] Write integration test `TestCLIArgs_Length`: Run with `-L 20` -> assert exit code 0, stdout length 21.
- [ ] Write integration test `TestCLIArgs_OutOfBounds`: Run with `-L 4` and `-L 100` -> assert exit code 1, output is to `stderr`.
- [ ] Write integration test `TestCLIArgs_Flags`: Run with `-u -s -L 10` -> assert exit code 0, stdout length 11, only contains uppercase and symbols.
- [ ] Ensure compiled test binaries are cleaned up after tests complete.
