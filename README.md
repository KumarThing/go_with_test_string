# Teasting strings in go

This repository contains a simple Go test suite designed to verify the behavior of a Hello function. The function is expected to return greeting messages based on the provided name and language (or other parameter), and defaults to "world" when an empty string is passed.


# Use of t *testing.T

All test functions in Go receive a pointer to testing.T.
This object (t) provides methods for reporting test failures, logging output, stopping tests, and marking test helpers.

# Use of t.Run

The test suite uses subtests through t.Run, allowing logical grouping of cases:
```
t.Run("saying hello to people", func(t *testing.T) { ... })
t.Run("empty string defaults to 'world'", func(t *testing.T) { ... })
```

This helps organize related test scenarios cleanly and provides more readable test output.