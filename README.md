# Go Text Processor

A small Go command-line program that reads a text file, applies formatting and conversion tags, and writes the processed text to an output file.

## Features

### Case transformations

Each tag transforms the word or words immediately before it:

| Tag | Behavior |
| --- | --- |
| `(up)` | Uppercase the previous word |
| `(low)` | Lowercase the previous word |
| `(cap)` | Capitalize the previous word |
| `(up, n)` | Uppercase the previous `n` words |
| `(low, n)` | Lowercase the previous `n` words |
| `(cap, n)` | Capitalize the previous `n` words |

### Number conversions

- `(hex)` converts the preceding hexadecimal number to decimal.
- `(bin)` converts the preceding binary number to decimal.

### Text formatting

- Removes spaces immediately before common punctuation marks: `, . ! ? : ;`.
- Normalizes spacing after commas.
- Removes whitespace inside single-quoted spans.
- Changes `a` to `an` when the next word begins with a vowel or `h`.

## Requirements

- Go 1.22.2 or newer.

## Clone and run

```bash
git clone https://github.com/Onoja217/go-reloaded.git
cd go-reloaded
go run . input.txt output.txt
```

The command accepts exactly two arguments: the input file path and the output file path.

## Example

Create an input file:

```text
Ready, set, go (up) !
1E (hex) files
101 (bin) files
```

Run the processor:

```bash
go run . sample.txt result.txt
cat result.txt
```

Expected output:

```text
Ready, set, GO!
30 files
5 files
```

## Tests and static checks

Run the package tests and static analysis from the repository root:

```bash
go test ./...
go vet ./...
```

## Project structure

```text
.
├── main.go
├── go.mod
├── processor/
│   ├── processor.go
│   └── processor_test.go
├── sample.txt
└── result.txt
```

## Author

Onoja Monday Ojonugba
