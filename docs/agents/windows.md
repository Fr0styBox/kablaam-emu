# Windows notes

Quirks of the author's Windows machine that every session can hit, Core or Tooling.

## Line endings

- **gofmt fails on a file with no visible change**: the file has CRLF on disk. `.gitattributes` normalizes only what git stores, while `gofmt -l` reads the working tree. `scripts/check.sh` names such files. Fix with `gofmt -w <file>`, or re-save the file as LF. `.editorconfig` and `.vscode/settings.json` make the editor write LF.
- **Scripted edits to Go and Markdown files**, whether a one-spot change or a rename across files, follow four conditions. Python opens files with `encoding="utf-8", newline=""`, since text mode otherwise writes CRLF and cp1252. Every anchor is asserted to match exactly once (`assert s.count(old) == 1`) before it is replaced, which catches duplicated lines and a match in the wrong section. The script never reflows comment text. After it, run `gofmt -l` on the touched Go files (`gofmt -w` after a `sed -i`, which leaves CRLF behind) and read `git diff` before committing. `scripts/check.sh` fails on invalid UTF-8 in tracked Go and Markdown files.

## Shell

- **Run `scripts/check.sh` from the Bash tool.** PowerShell has no `bash` on its PATH.
- **Single-quote PowerShell arguments that contain `$`**, such as a tick prefix `'STA $4014'`: double quotes interpolate `$4014` as a variable.
- **Run `git commit`, `cmd/tick` and `scripts/check.sh` unpiped, with their output showing.** A pipe into `tail`, `head` or `grep` returns that command's exit status, so `tick ... | tail -1 && git commit` commits after a failed tick, and `>/dev/null` hides a hook failure. For short output use `scripts/check.sh -q`.
- **A `cd` can carry over to the next command.** Use absolute paths, `git -C <path>`, or a subshell `( cd <path> && ... )`.
- **Keep one command's output under about 25 KB**, or it may come back cut off. Check a file with `wc -c` first. Search with `git grep -- '*.md' '*.go'`: a plain `grep -r` also reads the worktrees and the 1 MB pages in `docs/atlas`.
- **Avast blocks scratch PowerShell scripts that call Windows APIs** (`Add-Type` with P/Invoke), and shows the author an alarm. Test such things from Go, or leave them to the author as a smoke test.
- **Python has no Pillow.** Inspect images with a small Go program (`image/png`).
- **Process substitution `<(...)` fails as a file argument** (`git diff --no-index <(git show ...)` gives `Could not access '/proc/...'`). Write a temp file in the scratchpad instead.
- **Git Bash `curl` fails TLS verification**, because Avast intercepts TLS with its own certificate. From Git Bash call `/c/Windows/System32/curl.exe` by its full path (plain `curl.exe` there is still Git's), or use `curl.exe` from PowerShell, `gh api`, or Go (as `cmd/fetchtestdata` does).

## Go

- **Defender false positive.** If `go test` fails with "the file contains a virus or potentially unwanted software", Windows Defender has blocked the test binary in `%TEMP%\go-build*`. Build the binary elsewhere and run it from the package directory, because tests load data by paths relative to it: `go test -c -o <scratch>/cpu.test.exe ./nes/cpu`, then `cd nes/cpu` and run `<scratch>/cpu.test.exe -test.short`. Do this per package; it doesn't apply to `./...`.
- **`go: unlinkat ...\<pkg>.test.exe: The process cannot access the file`** after the results is a harmless cleanup race; the results above it stand.
- **`-race` is unavailable** (cgo is disabled). CI runs it on `frontend/audio` and `frontend/rombrowser`; add any other package with goroutines of its own to that step in `.github/workflows/ci.yml`.
- **`writing PNG: ... Access is denied`** on a second harness run: a Go binary (`go test`, `go run`) can create a file under `Documents`, but not overwrite, rename over or delete one that already exists, while Bash and PowerShell can. This looks like Defender's Controlled Folder Access. The error still prints the frame hash. To get a fresh PNG, delete the old one from the Bash tool first: `rm -r testdata/out`.
