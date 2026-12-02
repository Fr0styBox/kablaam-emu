# Windows notes

Quirks of the author's Windows machine that every session can hit, Core or Tooling.

## Line endings

- **gofmt fails on a file with no visible change**: the file has CRLF on disk. `.gitattributes` normalizes only what git stores, while `gofmt -l` reads the working tree. `scripts/check.sh` names such files. Fix with `gofmt -w <file>`, or re-save the file as LF. `.editorconfig` and `.vscode/settings.json` make the editor write LF.
- **Edit Go files with the Edit and Write tools.** Python in text mode writes CRLF, and escapes like `\n` get mangled across the bash heredoc and Python string layers.

## Shell

- **Don't pipe `git commit` through `tail` or `head`.** A pre-commit hook failure scrolls away and the pipe hides the exit code. Run it unpiped, or check `git log -1` afterwards.
- **Process substitution `<(...)` fails as a file argument** (`git diff --no-index <(git show ...)` gives `Could not access '/proc/...'`). Write a temp file in the scratchpad instead.
- **Git Bash `curl` fails TLS verification**, because Avast intercepts TLS with its own certificate. Use `curl.exe`, PowerShell, `gh api`, or Go (as `cmd/fetchtestdata` does).

## Go

- **Defender false positive.** If `go test` fails with "the file contains a virus or potentially unwanted software", Windows Defender has blocked the test binary in `%TEMP%\go-build*`. Build the binary elsewhere and run it from the package directory, because tests load data by paths relative to it: `go test -c -o <scratch>/cpu.test.exe ./nes/cpu`, then `cd nes/cpu` and run `<scratch>/cpu.test.exe -test.short`. Do this per package; it doesn't apply to `./...`.
- **`go: unlinkat ...\<pkg>.test.exe: The process cannot access the file`** after the results is a harmless cleanup race; the results above it stand.
- **`-race` is unavailable** (cgo is disabled).
