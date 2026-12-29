# MTG Deck Pic Generator

Turn a text decklist and photos or scans of your own cards into one JPEG of the
whole deck. The program uses your local images first; it can optionally download
missing images from Scryfall.

## Run a compiled copy (no Go installation needed)

Get the executable for your operating system and processor from the person who
built it (see the build instructions below). No source code or bundled card
images are needed. This is a command-line program, not a graphical app.

Put the executable in a folder of your choice, then create `img/` and `decklist/`
inside that folder. Add your own card images and a text decklist as described
below. The result should look like:

```text
my-decks/
├── deck_pic_generator-darwin-arm64     # or the matching Windows .exe / Intel binary
├── img/
│   └── Brainstorm.png                 # your card images
└── decklist/
    └── my_deck.txt                    # your complete decklist
```

Open Terminal on macOS or PowerShell on Windows and change to that folder:

```sh
# macOS Terminal
cd "/path/to/my-decks"
mkdir -p img decklist
# Add your images and decklist, then run:
chmod +x deck_pic_generator-darwin-arm64
./deck_pic_generator-darwin-arm64 -deck my_deck
```

```powershell
# Windows PowerShell
cd "C:\Users\YourName\my-decks"
New-Item -ItemType Directory -Force img, decklist
# Add your images and decklist, then run:
.\deck_pic_generator-windows-amd64.exe -deck my_deck
```

Use the filename for the binary you downloaded (Intel Macs use `darwin-amd64`,
Windows ARM PCs use `windows-arm64`). You may also rename it to
`deck_pic_generator` or `deck_pic_generator.exe` for shorter commands.

This reads `decklist/my_deck.txt` and writes `decklist/my_deck.jpg`, replacing
any existing image at that path. Omitting `-deck` uses `grixis_delver`, the example
list included in the source repository. To use a folder elsewhere, add
`-dir "/path/to/my cards"` (or a Windows path); that folder must contain both
`decklist/` and `img/`. Paths are otherwise relative to your current directory.

Add `-d` to download missing images, for example:

```sh
./deck_pic_generator-darwin-arm64 -deck my_commander_deck -d
```

On Windows, use your `.exe` filename with the `.\` prefix.
Downloads are saved in `img/`. Existing images are used without a network call;
failed downloads leave a warning and blank slots, and can be retried next run.

## Prepare your cards and decklist

1. Put card images in `img/`, named exactly as in the list, for example
   `Brainstorm.png`. Extensions supported: `.png`, `.jpg`, `.jpeg`, in that order
   of preference. Match capitalization for portability across filesystems.
2. Create `decklist/DECKNAME.txt` using one quantity and card name per line:

   ```text
   // Creatures
   4 Delver of Secrets
   4 Dragon's Rage Channeler
   3 Murktide Regent
   ```

   This snippet is only a syntax example; the complete list must have one of the
   supported totals below. Counts must be positive integers. Spaces or tabs may
   separate the count and name. Blank lines and whole-line `//` or `#` comments
   are ignored. Windows CRLF line endings and a UTF-8 BOM are supported.
3. Run the program with `-deck DECKNAME` (without `.txt`).

| Deck | List order | Output |
| --- | --- | --- |
| 60 + 15 | 60 main, then 15 sideboard | 12 × 5 main; centered sideboard rows of 7 and 8 |
| 80 + 15 | 80 main, then 15 sideboard | 16 × 5 main; centered sideboard rows of 7 and 8 |
| Commander, 100 total | All 100 including commander(s), no sideboard | 10 × 10, 1600 × 2240 pixels |

The layout is selected from the total (75, 95, or 100); input order is preserved.
For Commander, put the commander first if you want it in the top-left slot. For
two commanders, include both within the same total of 100. This tool makes
pictures; it does not validate Commander legality, singleton rules, or color
identity. Section labels such as `Commander` or `Sideboard` must be comments
(for example `// Sideboard`). Set codes and collector numbers are not parsed.

Missing or unreadable images produce one warning per card name and leave their
slots blank. The optional `img/background.jpg` is scaled to the canvas width
and aligned to its bottom edge; without it, blank areas in the JPEG are black.
Replace that file to customize the background.

The same image is used for all copies of a name. For different versions, use
aliases such as `Island_1` and `Island_2` in both the list and filenames. Split
card names containing `/` and other characters forbidden in Windows filenames
need a portable alias such as `Fire Ice`, with a manually supplied local image.
Aliases are not necessarily valid names for Scryfall downloads.

## Build the executable for your own machine

Install a current supported [Go release](https://go.dev/dl/). The code's minimum
language version is Go 1.18. Clone this repository or download and extract its
source ZIP, then run from the repository root:

```sh
# macOS / Linux
go build -o deck_pic_generator .
./deck_pic_generator -deck grixis_delver
```

```powershell
# Windows PowerShell
go build -o deck_pic_generator.exe .
.\deck_pic_generator.exe -deck grixis_delver
```

The final `.` builds the whole package. Building only `main.go` omits required
source files. The result is a native executable (a `.exe` on Windows); the person
running it needs the data folders, but does not need Go or the source code.

For development, `go run . -deck grixis_delver` runs directly from source, and
`go test ./...` runs the offline test suite. `make build` and `make test` are
optional shortcuts if Make is installed.

## Build standalone executables for Mac and Windows users

Run this same command from the repository root on macOS, Windows, or Linux:

```sh
go run ./cmd/build
```

It cross-compiles the whole application with `CGO_ENABLED=0` and writes:

| Executable in `dist/` | Recipient |
| --- | --- |
| `deck_pic_generator-darwin-arm64` | Apple Silicon Mac |
| `deck_pic_generator-darwin-amd64` | Intel Mac |
| `deck_pic_generator-windows-amd64.exe` | Windows x64 PC (Intel / AMD) |
| `deck_pic_generator-windows-arm64.exe` | Windows ARM64 PC |

Share only the matching executable. The recipient creates `img/` and `decklist/`,
adds their own images and decklists, and follows the run instructions above.
`make dist` is an optional shortcut for the same build command. Build outputs
are ignored by Git; the old checked-in executables have been removed because
they do not include the current features.

To build a single target, use shell-appropriate environment syntax:

```sh
# macOS Terminal / Linux shell
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o dist/mac-arm64/deck_pic_generator .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o dist/mac-intel/deck_pic_generator .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o dist/windows-x64/deck_pic_generator.exe .
```

```powershell
# Windows PowerShell: example cross-build for Apple Silicon
$env:CGO_ENABLED = "0"
$env:GOOS = "darwin"
$env:GOARCH = "arm64"
go build -o dist/mac-arm64/deck_pic_generator .
# Clear these overrides before building/running for your own machine again.
Remove-Item Env:CGO_ENABLED, Env:GOOS, Env:GOARCH
```

The [Go target documentation](https://go.dev/doc/install/source#environment)
describes OS/architecture selection; PowerShell uses
[`$env:` assignments](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_environment_variables).
Separate targets produce separate executables, not a universal Mac binary.
These executables are unsigned command-line programs, not signed/notarized macOS
apps or Windows installers. OS requirements depend on the Go release used to
build them; cross-compilation alone does not verify execution on another OS.
