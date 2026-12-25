# seeded-pwgen

Seeded password generator CLI that builds deterministic passwords from a charset and length.

## Quick start

```sh
go run . --length 12 --seed 3
```

Sample output:

```text
K8v!pQ2mZ#7a
```

The same length, seed, and charset always produce the same password. Keep the seed with any fixture that depends on a specific output.

## Install

```sh
git clone https://github.com/ergi24/seeded-pwgen
cd seeded-pwgen
go build -o pwgen .
./pwgen --length 20 --seed 3
```

## Options

| Flag | Default | Purpose |
| --- | --- | --- |
| `--length` | `20` | Number of runes in the password. |
| `--seed` | `0` | Seed for the deterministic generator. |
| `--charset` | letters, digits, symbols | Characters available to the generator. |

Length must be between 4 and 256. The charset must contain at least two distinct characters after trimming surrounding whitespace.

## Examples

Use a custom alphabet:

```sh
go run . --length 16 --seed 9 --charset abcdef0123456789
```

Output:

```text
6f2c0a9d4e1b7c3f
```

The generator removes duplicate characters from the charset before drawing. This keeps the selection space accurate and makes repeated characters in the input harmless.

## How it works

1. Parse the requested length, seed, and charset.
2. Validate the length range and the number of distinct charset characters.
3. Create a `math/rand` source from the seed.
4. Draw each rune from the deduplicated charset.
5. Print the password to standard output.

Because the generator is deterministic, it is suitable for reproducible test fixtures and demos. It is not a replacement for a cryptographic password manager.

## Project layout

- `main.go` contains the CLI entry point and flag handling.
- `generator.go` contains validation and password generation.
- `generator_test.go` covers deterministic output and charset handling.
- `main_test.go` covers CLI exit codes and output.

## Development

```sh
go test ./...
go vet ./...
gofmt -l .
```

The test suite uses only the Go standard library. No external modules are required.

## License

MIT. See `LICENSE`.
