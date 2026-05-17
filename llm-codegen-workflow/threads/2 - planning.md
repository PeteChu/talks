
## User

Draft a detailed, step-by-step blueprint for building this project. Then, once you have a solid plan, break it down into small, iterative chunks that build on each other. Look at these chunks and then go another round to break it into small steps. Review the results and make sure that the steps are small enough to be implemented safely with strong testing, but big enough to move the project forward. Iterate until you feel that the steps are right sized for this project.

From here you should have the foundation to provide a series of prompts for a code-generation LLM that will implement each step in a test-driven manner. Prioritize best practices, incremental progress, and early testing, ensuring no big jumps in complexity at any stage. Make sure that each prompt builds on the previous prompts, and ends with wiring things together. There should be no hanging or orphaned code that isn't integrated into a previous step.

Make sure and separate each prompt section. Use markdown. Each prompt should be tagged as text using code tags. The goal is to output prompts, but context, etc is important as well.

Here is the specification:
[@spec.md](file:///Users/phuengton.chu.adm/personal/knowledge-sharing/llm-codegen-workflow/spec.md)

## Assistant

Here is the detailed blueprint, chunking process, and the final series of prompts to guide a code-generation LLM in building the Password Generator CLI.

### Blueprint & Iterative Breakdown

**Initial Plan:**
1. Set up the project and define character sets.
2. Implement secure random selection and shuffling.
3. Implement the core password generation algorithm.
4. Implement CLI flag parsing and validation.
5. Wire the CLI to the generation logic.
6. Write integration tests.

**First Pass Breakdown (Chunking):**
- *Chunk 1:* Create a utility package for `crypto/rand` wrappers (random int, random choice from string, shuffle string) and unit test it.
- *Chunk 2:* Define the character pool constants and the `GeneratorOptions` struct. Write the `GeneratePassword` function that fulfills the character guarantees, fills the rest, and shuffles. Add unit tests for guarantees, length bounds, and exclusions.
- *Chunk 3:* Create the `main` package, parse standard flags (short and long), validate the constraints (length 6-64), and wire it to `GeneratePassword`.
- *Chunk 4:* Add `os/exec` integration tests to test the compiled binary with various arguments.

**Second Pass Breakdown (Refining for LLM / TDD safety):**
To ensure no large jumps in complexity, we will break this down into 5 heavily constrained steps. 
- **Step 1: Secure Random Utilities.** Just focus on safely extracting random numbers and shuffling slices using `crypto/rand` and `math/big`.
- **Step 2: Character Sets & Core Generator Setup.** Define the stripped-down character sets. Create the generator function that builds the character pool based on boolean flags and handles the "Guarantee Rule" (1 char from each selected pool).
- **Step 3: Generator Completion & Shuffle.** Finish the generator by filling the remaining requested length, applying the shuffle from Step 1, and writing the rigorous unit tests (Ambiguity, Guarantee, Length).
- **Step 4: CLI Flag Parsing & Validation.** Set up `main.go`. Use the standard `flag` package to map short/long flags to the same variables. Add the logic to default all booleans to `true` if none are provided. Add length validation (6-64).
- **Step 5: Wiring & Integration Testing.** Connect `main` to the generator. Print to `stdout`. Write the `os/exec` integration tests to verify standard output, exit codes, and error messages.

---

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

## User (checkpoint)

Can you make a `todo.md` that I can use as a checklist? Be thorough.

**Tool Call: todo.md**
Status: Completed

Diff: todo.md
```
# Password Generator CLI - Implementation Checklist

## Project Setup
- [ ] Initialize Go module (`go mod init <module-name>`).
- [ ] Create directory structure (`/generator` package and root `main.go`).

## Step 1: Secure Random Utilities
- [ ] Create `generator/generator.go`.
- [ ] Implement `SecureInt(max int) (int, error)` using `crypto/rand` and `math/big`. Do NOT use `math/rand`.
- [ ] Implement `Shuffle(slice []rune) error` using the Fisher-Yates shuffle algorithm and `SecureInt`.
- [ ] Create `generator/generator_test.go`.
- [ ] Write unit test for `SecureInt` to ensure it stays within bounds [0, max-1] and handles errors gracefully.
- [ ] Write unit test for `Shuffle` to ensure it successfully changes the order of a known slice over multiple iterations.

## Step 2: Character Sets & Core Generator Setup
- [ ] In `generator/generator.go`, define unexported string constants for character pools:
  - [ ] Lowercase: `abcdefghijkmnopqrstuvwxyz` (excludes `l`).
  - [ ] Uppercase: `ABCDEFGHJKLMNPQRSTUVWXYZ` (excludes `I`, `O`).
  - [ ] Numbers: `23456789` (excludes `1`, `0`).
  - [ ] Symbols: `!@#$%^&*_-`.
- [ ] Define `Options` struct with fields: `Length` (int), `IncludeUppercase`, `IncludeLowercase`, `IncludeNumbers`, `IncludeSymbols` (all bools).
- [ ] Create skeleton for `GeneratePassword(opts Options) (string, error)`.
- [ ] Implement length validation in `GeneratePassword` (must be between 6 and 64 inclusive). Return error if out of bounds.
- [ ] Implement the "Guarantee Rule": For each `true` boolean flag, select exactly one random character from its pool and add to the `password` rune slice.
- [ ] Build the `masterPool` string by appending the full constant string of each selected pool.
- [ ] Handle edge case: Return an error if `masterPool` is empty (no flags selected/invalid state).
- [ ] Write unit tests in `generator_test.go` verifying the `Options` length validation bounds (e.g., test 5, 6, 64, 65).

## Step 3: Generator Completion & Shuffle
- [ ] Complete `GeneratePassword` logic: Calculate remaining length needed (`opts.Length - len(password)`).
- [ ] Loop for the remaining length, selecting random characters from the combined `masterPool` using `SecureInt`, and append to the `password` slice.
- [ ] Call `Shuffle` on the `password` slice so the guaranteed characters from Step 2 aren't always at the beginning.
- [ ] Return the final `password` slice as a string.
- [ ] Write rigorous unit test `TestCharacterGuarantee`: Generate 1000 passwords with specific flags (e.g., `-u -n`) and verify *every* output contains at least one uppercase and one number.
- [ ] Write rigorous unit test `TestAmbiguityExclusion`: Generate 1000 passwords with all pools active and verify `l`, `1`, `I`, `O`, `0` NEVER appear.
- [ ] Write rigorous unit test `TestLength`: Verify requesting lengths of 6, 16, and 64 return strings of exactly those lengths.

## Step 4: CLI Flag Parsing & Validation
- [ ] Create `main.go`.
- [ ] Set up standard `flag` package variables mapping short and long flags to the same pointers:
  - [ ] `-L` / `--length` (default 16).
  - [ ] `-u` / `--uppercase` (default false).
  - [ ] `-l` / `--lowercase` (default false).
  - [ ] `-n` / `--numbers` (default false).
  - [ ] `-s` / `--symbols` (default false).
- [ ] Write `parseFlags() generator.Options` function.
- [ ] Implement "Default Behavior" logic in `parseFlags`: If all boolean flags are `false` after parsing, forcefully set them all to `true` in the returned `Options` struct.
- [ ] Create `main_test.go`.
- [ ] Write unit test for `parseFlags` logic (abstract parsing to accept string slices for testability) to verify default behavior vs explicit subset selection.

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
```


## Assistant

I have created a thorough `todo.md` checklist in the root of your project directory based on the iterative steps we discussed. 

This checklist breaks down every requirement from the `spec.md` into actionable tasks—from setting up the secure randomness utilities to the final wiring and integration testing of the CLI binary. 

You can review it here:
```/Users/phuengton.chu.adm/personal/knowledge-sharing/llm-codegen-workflow/todo.md#L1-60
# Password Generator CLI - Implementation Checklist

## Project Setup
- [ ] Initialize Go module (`go mod init <module-name>`).
- [ ] Create directory structure (`/generator` package and root `main.go`).

## Step 1: Secure Random Utilities
- [ ] Create `generator/generator.go`.
- [ ] Implement `SecureInt(max int) (int, error)` using `crypto/rand` and `math/big`. Do NOT use `math/rand`.
- [ ] Implement `Shuffle(slice []rune) error` using the Fisher-Yates shuffle algorithm and `SecureInt`.
- [ ] Create `generator/generator_test.go`.
- [ ] Write unit test for `SecureInt` to ensure it stays within bounds [0, max-1] and handles errors gracefully.
- [ ] Write unit test for `Shuffle` to ensure it successfully changes the order of a known slice over multiple iterations.

## Step 2: Character Sets & Core Generator Setup
- [ ] In `generator/generator.go`, define unexported string constants for character pools:
  - [ ] Lowercase: `abcdefghijkmnopqrstuvwxyz` (excludes `l`).
  - [ ] Uppercase: `ABCDEFGHJKLMNPQRSTUVWXYZ` (excludes `I`, `O`).
  - [ ] Numbers: `23456789` (excludes `1`, `0`).
  - [ ] Symbols: `!@#$%^&*_-`.
- [ ] Define `Options` struct with fields: `Length` (int), `IncludeUppercase`, `IncludeLowercase`, `IncludeNumbers`, `IncludeSymbols` (all bools).
- [ ] Create skeleton for `GeneratePassword(opts Options) (string, error)`.
- [ ] Implement length validation in `GeneratePassword` (must be between 6 and 64 inclusive). Return error if out of bounds.
- [ ] Implement the "Guarantee Rule": For each `true` boolean flag, select exactly one random character from its pool and add to the `password` rune slice.
- [ ] Build the `masterPool` string by appending the full constant string of each selected pool.
- [ ] Handle edge case: Return an error if `masterPool` is empty (no flags selected/invalid state).
- [ ] Write unit tests in `generator_test.go` verifying the `Options` length validation bounds (e.g., test 5, 6, 64, 65).

## Step 3: Generator Completion & Shuffle
- [ ] Complete `GeneratePassword` logic: Calculate remaining length needed (`opts.Length - len(password)`).
- [ ] Loop for the remaining length, selecting random characters from the combined `masterPool` using `SecureInt`, and append to the `password` slice.
- [ ] Call `Shuffle` on the `password` slice so the guaranteed characters from Step 2 aren't always at the beginning.
- [ ] Return the final `password` slice as a string.
- [ ] Write rigorous unit test `TestCharacterGuarantee`: Generate 1000 passwords with specific flags (e.g., `-u -n`) and verify *every* output contains at least one uppercase and one number.
- [ ] Write rigorous unit test `TestAmbiguityExclusion`: Generate 1000 passwords with all pools active and verify `l`, `1`, `I`, `O`, `0` NEVER appear.
- [ ] Write rigorous unit test `TestLength`: Verify requesting lengths of 6, 16, and 64 return strings of exactly those lengths.

## Step 4: CLI Flag Parsing & Validation
- [ ] Create `main.go`.
- [ ] Set up standard `flag` package variables mapping short and long flags to the same pointers:
  - [ ] `-L` / `--length` (default 16).
  - [ ] `-u` / `--uppercase` (default false).
  - [ ] `-l` / `--lowercase` (default false).
  - [ ] `-n` / `--numbers` (default false).
  - [ ] `-s` / `--symbols` (default false).
- [ ] Write `parseFlags() generator.Options` function.
- [ ] Implement "Default Behavior" logic in `parseFlags`: If all boolean flags are `false` after parsing, forcefully set them all to `true` in the returned `Options` struct.
- [ ] Create `main_test.go`.
- [ ] Write unit test for `parseFlags` logic (abstract parsing to accept string slices for testability) to verify default behavior vs explicit subset selection.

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
```
