### LLM Prompts

You can feed these prompts one by one into a code-generation LLM to build the project iteratively.

#### Prompt 1: Secure Random Utilities

```text
You are building a Go command-line password generator strictly using the standard library.

Step 1: Create a package named `generator` (in a folder named `generator`).
We need a secure foundation using `crypto/rand`. Do NOT use `math/rand`.

1. Write a function `SecureInt(max int) (int, error)` that uses `crypto/rand` and `crypto/rand.Int` with `math/big` to return a safe random integer between 0 and max-1.
2. Write a function `Shuffle(slice []rune) error` that shuffles a slice of runes in-place. Use the Fisher-Yates shuffle algorithm, utilizing your `SecureInt` function for the random index selection.
3. Write standard Go unit tests (`generator_test.go`) to verify:
   - `SecureInt` stays within bounds and does not error on valid inputs.
   - `Shuffle` changes the order of a known slice (test over multiple iterations to ensure it shifts elements).

Do not implement the actual password generation yet. Focus only on these utility functions and their tests.
```

#### Prompt 2: Character Sets & Generator Options

```text
Building on the `generator` package from the previous step, we will now set up the password generation configuration.

1. Define the following unexported string constants for our character pools. Note the deliberate exclusion of visually ambiguous characters:
   - Lowercase: "abcdefghijkmnopqrstuvwxyz"
   - Uppercase: "ABCDEFGHJKLMNPQRSTUVWXYZ"
   - Numbers: "23456789"
   - Symbols: "!@#$%^&*_-"

2. Create a struct named `Options` with the following fields:
   - Length (int)
   - IncludeUppercase (bool)
   - IncludeLowercase (bool)
   - IncludeNumbers (bool)
   - IncludeSymbols (bool)

3. Write the skeleton of a function `GeneratePassword(opts Options) (string, error)`.
   - First, validate that `opts.Length` is between 6 and 64 inclusive. Return an error if not.
   - Create a slice of runes called `password`.
   - Create a string variable `masterPool`.
   - For every boolean flag in `Options` that is true, select exactly ONE random character from its corresponding constant pool using `SecureInt`, append it to `password`, and append the entire constant pool to `masterPool`.
   - If `masterPool` is empty (no flags were selected), return an error.

4. Write unit tests in `generator_test.go` to test the `Options` length validation bounds (e.g., testing 5, 6, 64, 65).

Do not fill the rest of the password length or shuffle yet. Stop after satisfying the "Guarantee Rule" (1 character per selected pool).
```

#### Prompt 3: Generator Completion & Rigorous Testing

```text
Now we will complete the `GeneratePassword` function in the `generator` package and write rigorous unit tests.

1. Update `GeneratePassword`: After adding the "guaranteed" characters to the `password` slice, calculate the remaining length (`opts.Length - len(password)`).
2. Loop for the remaining length. In each iteration, pick a random character from the `masterPool` (using `SecureInt`) and append it to `password`.
3. Call your `Shuffle` function on the `password` slice so the guaranteed characters aren't always at the beginning.
4. Return the string representation of the `password` slice.

5. Write the following rigorous unit tests in `generator_test.go`:
   - `TestCharacterGuarantee`: Generate 1000 passwords with `IncludeUppercase` and `IncludeNumbers` set to true. Assert using `strings.ContainsAny` that *every* password contains at least one uppercase letter and one number.
   - `TestAmbiguityExclusion`: Generate 1000 passwords with all options set to true. Assert that the characters `l, 1, I, O, 0` NEVER appear in any of them.
   - `TestLength`: Test that requesting lengths of 6, 16, and 64 return strings of exactly those lengths.
```

#### Prompt 4: CLI Flag Parsing

```text
We are now moving to the `main` package to handle the CLI interface. Do not wire it to the `generator` package just yet; focus purely on flag parsing and state management.

1. Create `main.go`.
2. Use the standard `flag` package. You need to support both short and long flags mapped to the same variables. Define variables for:
   - Length (int, default 16, short `-L`, long `--length`)
   - Uppercase (bool, default false, short `-u`, long `--uppercase`)
   - Lowercase (bool, default false, short `-l`, long `--lowercase`)
   - Numbers (bool, default false, short `-n`, long `--numbers`)
   - Symbols (bool, default false, short `-s`, long `--symbols`)
   *Hint: Use `flag.IntVar` and `flag.BoolVar` pointing to the same pointer for short/long pairs.*

3. Write a function `parseFlags() generator.Options` (assume the `Options` struct from the previous steps).
   - Call `flag.Parse()`.
   - Implement the "Default Behavior" rule: If `Uppercase`, `Lowercase`, `Numbers`, and `Symbols` are ALL false after parsing, forcefully set them all to true in the returned `Options` struct to achieve the default "mix of all" behavior.
   - Do NOT handle the out-of-bounds length error here. We will handle that during the generation step.

4. Write a unit test `main_test.go` that tests `parseFlags` logic (you may need to reset `os.Args` or abstract the parsing function to accept a string slice for testability). Ensure that providing no boolean flags defaults them all to true, but providing just `-u` leaves the rest false.
```

#### Prompt 5: Wiring & Integration Testing

```text
Let's wire everything together and write our integration tests to complete the application.

1. In `main.go`, complete the `main()` function:
   - Call your flag parsing function to get the `Options`.
   - Call `generator.GeneratePassword(opts)`.
   - If `GeneratePassword` returns an error (e.g., Length out of bounds, or randomness failure), print the error to `os.Stderr` and call `os.Exit(1)`.
   - If successful, print the resulting password to `os.Stdout` using `fmt.Println` (which adds the required trailing newline).

2. In `main_test.go`, write integration tests using `os/exec` to compile and run the binary.
   - Setup a `TestMain` or helper function to compile the binary using `go build` to a temporary location before the tests run.
   - `TestCLIArgs_Default`: Run the binary with no args. Assert exit code 0 and stdout length is 17 (16 chars + newline).
   - `TestCLIArgs_Length`: Run with `-L 20`. Assert exit code 0 and stdout length is 21.
   - `TestCLIArgs_OutOfBounds`: Run with `-L 4`. Assert exit code 1 and that stderr contains an error message. Run with `-L 100` and assert the same.
   - `TestCLIArgs_Flags`: Run with `-u -s -L 10`. Assert exit code 0, stdout length 11, and that only uppercase and symbols are present.

Clean up any temporary compiled binaries after the tests complete.
```
