# Contributing

Keep version 1 focused on Dota 2 AppID 570 and reversible steam.inf renames.
Reproduce problems in a temporary directory. Never run tests against a personal
Steam library. Inject a fake core.Runtime for process control.

Run `gofmt` on edited Go files, `go test ./...`, `go vet ./...` and `make build`.
Describe the platform and distinguish simulated from live observations. Submit
changes in a branch of the private repository. Redact usernames and paths.

## Adding a language

1. Copy internal/i18n/locales/en.json to a UTF-8 JSON file named after the new
   language tag. Translate every value. Preserve keys, file names and Steam.
2. Register the tag in i18n.Codes. Check Detect for variants of the same language.
3. Run `go test ./internal/i18n` and try `unstuck status --lang TAG`.
4. Verify glyph coverage, confirmation text and wrapping in the GUI. Include
   licenses for added fonts. Update both READMEs.
