# go-reloaded

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![Reboot01](https://img.shields.io/badge/Reboot01-Go%20track-111111)

A text-editing and auto-correction tool written in Go. It reads a text file, applies a set of rules written inside the text, and writes the fixed text to a new file.

## Usage

```bash
go run . sample.txt result.txt
```

Both files must end in `.txt`. The input must be ASCII and at most 1,000,000 characters.

## Rules

| Rule | Input | Output |
|---|---|---|
| `(hex)` turns the word before it from hexadecimal into decimal | `1E (hex) files` | `30 files` |
| `(bin)` turns the word before it from binary into decimal | `It has 10 (bin) years` | `It has 2 years` |
| `(up)` makes the word before it UPPERCASE | `go (up) now` | `GO now` |
| `(low)` makes the word before it lowercase | `SHOUTING (low)` | `shouting` |
| `(cap)` capitalizes the word before it | `bridge (cap)` | `Bridge` |
| `(up, 2)`, `(low, 3)`, `(cap, 6)` apply to that many words before | `so exciting (up, 2)` | `SO EXCITING` |
| Punctuation `. , ! ? : ;` sticks to the word before it | `there ,and then` | `there, and then` |
| Groups like `...` and `!?` stay together | `Wait ...` | `Wait...` |
| `' '` quotes wrap the words inside with no spaces | `' awesome '` | `'awesome'` |
| `a` becomes `an` before a vowel or `h` | `a amazing rock` | `an amazing rock` |

## How it works

The text is split into words, then passed through four steps in order:

1. **Markers** (`transform.go`): `(hex)`, `(bin)`, `(up)`, `(low)`, `(cap)` and their counted forms
2. **Punctuation** (`rules.go`)
3. **Quotes** (`rules.go`)
4. **Articles** (`rules.go`): `a` to `an`

The words are then joined back together and written to the output file.

## Project structure

```
go-reloaded/
├── main.go        checks the arguments and the input, reads and writes the files
├── transform.go   runs the steps and handles the markers
├── rules.go       punctuation, quotes and articles
├── helpers.go     ASCII check, capitalize and number conversion
├── sample.txt     example input
└── result.txt     example output
```

## Author

**Naser Alrayes**, built at [Reboot01](https://reboot01.com) in Bahrain, part of the 01 Edu curriculum.
