# MiniSearchDB steering: Go style

- Go 1.21; run gofmt.
- Keep functions small and testable; prefer table-driven tests.
- Return errors instead of panicking; wrap with context.
- Avoid global state; pass configuration explicitly.
- Keep package boundaries aligned with pkg/* structure.
