# wcgo-cli

`wcgo` is a small command-line tool for finding the words that appear most often in a text file. It normalizes case, ignores punctuation, and prints a ranked list so quick audits of notes, logs, or drafts do not need a full search stack.

## Behavior

- Reads one file and counts normalized words.
- Lowercases words and treats letters and digits as word characters.
- Keeps an apostrophe only when it sits between two letters, so `don't` stays together.
- Splits on spaces, punctuation, and line breaks.
- Prints highest counts first and breaks ties alphabetically.
- Defaults to the top 10 words.

## Usage

Build and run:

```sh
go build -o wcgo .
./wcgo notes.txt --top 5
```

Example output:

```text
     12  the
      9  audit
      7  log
```

The `--top` flag accepts a positive integer and can appear before or after the file path.

## Edge cases

- Missing file paths exit with status 2 and print usage.
- Unreadable files exit with status 1.
- A file with no words prints `no words found`.
- `--top 0`, negative values, and non-numeric values are rejected.
- Unknown flags are rejected instead of being ignored.

## Limitations

Counting is intentionally simple. It does not stem words, remove stop words, or understand hyphenated compounds. Files are read fully into memory, which is fine for notes and small logs but not for very large inputs.

## Tests

```sh
go test ./...
```
