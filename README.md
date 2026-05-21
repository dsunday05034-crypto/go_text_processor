```markdown
# Text Auto-Formatter & Semantic Parser

A robust, stream-oriented text processing utility written in Go. The application dynamically scans text streams to clean typography spacing, automatically normalize English indefinite articles (`a` vs `an`), and evaluate inline runtime macro tokens (such as base conversions and lookback scoping adjustments).

## 🚀 Key Architectural Features

- **Memory-Efficient Streaming:** Employs buffered `io.Reader` and `io.Writer` streams to process immense payloads line-by-line while safeguarding computational overhead.
- **Dynamic Macro Tokens:** Evaluates inline text expressions like `(up)`, `(low)`, and `(cap)` along with numeric lookback configurations (e.g., `(up, 3)`).
- **Radix Transformations:** Automatically handles radix parsing to translate raw hexadecimal `(hex)` and binary `(bin)` string values inline into decimal notation.
- **Grammatical Auto-Correction:** Evaluates word prefixes to switch invalid indefinite articles while safely accounting for exceptions such as mute silent-h words (e.g., `hour`, `honor`).
- **Regex Typographical Formatting:** Cleans non-standard spacing variants surrounding punctuation sets and encapsulates literal quote spans cleanly.

---

## 📂 Project Architecture

The codebase is strictly modularized by domain responsibility following standard software engineering design patterns:

```text
go_text_processor/
├── examples/
│   ├── input.txt         # Raw source sample containing format macros
│   └── expected.txt      # The baseline target file for verification
├── main.go               # Application entry point & stream environment management
├── processor.go          # Line-by-line orchestration pipeline
├── macro.go              # Command parser, capitalization, and radix conversions
├── grammar.go            # English language syntax corrections and dictionaries
├── format.go             # Regular expression typography definitions and engines
├── processor_test.go     # Table-driven automated unit tests
├── .gitignore            # Repository layout rule inclusions
├── LICENSE               # MIT Legal terms and distribution permissions
└── README.md             # Documentation storefront

```

---

## 🛠️ Macro Reference Engine

| Command Tag | Function Scope Description | Code Sample Input | Target Transformed Output |
| --- | --- | --- | --- |
| `(up)` | Converts preceding token to UPPERCASE | `hello (up)` | `HELLO` |
| `(low)` | Converts preceding token to lowercase | `DATABASE (low)` | `database` |
| `(cap)` | Formats preceding token to Title Case | `golang (cap)` | `Golang` |
| `(hex)` | Transforms a hexadecimal value to Base-10 | `1F (hex)` | `31` |
| `(bin)` | Transforms a binary value to Base-10 | `1111 (bin)` | `15` |
| `(up, n)` | Upper-cases previous `n` tokens in place | `go long way (up, 2)` | `go LONG WAY` |
| `(cap, n)` | Capitalizes previous `n` tokens in place | `the open source (cap, 2)` | `the Open Source` |

---

## 📦 Installation & System Build

Verify that you have [Go installed on your machine](https://go.dev/doc/install) (v1.18+ recommended).

1. Clone this repository to your environment:

```bash
   git clone https://github.com/dsunday05034-crypto/go_text_processor.git
   cd go_text_processor

```

2. Compile your binary executable target:

```bash
   go build -o text-formatter .

```

---

## 💻 Execution & Usage Rules

The compiled binary operates natively across file pathways, explicit terminal data streams, and standard output channels.

### Method A: File Management Mode

Provide explicit source and destination file paths as command arguments:

```bash
./text-formatter examples/input.txt examples/output.txt

```

### Method B: Stream & Pipe Mode

Omit arguments to run the engine in streaming pipeline mode via standard input (`stdin`) and standard output (`stdout`).

**1. Process a file and output straight to the Terminal screen:**

```bash
./text-formatter < examples/input.txt

```

**2. Process a file and save to a new file:**

```bash
cat examples/input.txt | ./text-formatter > examples/output.txt

```

**3. Inline Terminal Testing:**

```bash
echo "it (cap) was the best of times (up)" | ./text-formatter
# Output: It was the best of TIMES

```

**4. Interactive Live Mode:**
Run the binary without any arguments to type strings directly into the console. Press `Enter` to process a line dynamically, and press `Ctrl + D` to cleanly exit:

```bash
./text-formatter

```

### Verification with Provided Samples

To check the system's processing capabilities against comprehensive edge cases, run the engine on the standard input payload and run a diff against the baseline gold standard file:

```bash
./text-formatter examples/input.txt examples/output.txt
diff examples/output.txt examples/expected.txt

```

*If the `diff` utility executes cleanly with no console returns, your application is parsing transformations with 100% accurate alignment.*

---

## 🧪 Verification & Testing

The validation layers are run against a matrix of edge cases using standard table-driven test configurations. Execute the complete test suite by calling:

```bash
go test -v ./...

```

---

## ✍️ Author

**Sunday Daniel E.**

* GitHub: [@dsunday05034-crypto](https://github.com/dsunday05034-crypto)

---

## 📄 License

Distributed under the MIT License. See `LICENSE` for more information.

```

```