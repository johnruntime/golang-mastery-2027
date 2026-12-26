# Contributing

Corrections, clearer explanations and new lessons are welcome. Open an issue before large changes.

## Lessons

- Follow the 14 headings used in existing lessons.
- Put the program in `main.go`. Its source and output are copied into the README, between the `<!-- code -->` and `<!-- output -->` markers, so never edit those blocks by hand.
- Add an exercise under `exercises/` and a solution under `solutions/` with identical tests.
- Output must be the same on every run.

## Before a pull request

```bash
gofmt -l .
go vet ./...
python3 tools/lessons.py
go test ./01-go-fundamentals/... ./02-advanced-go/... ./03-backend-development/... ./06-testing-and-quality/... ./09-real-world-projects/... ./solutions/...
```

`exercises/` tests are meant to fail until a learner completes them. Do not commit completed stubs.

By contributing you agree that your work is released under the MIT License.
