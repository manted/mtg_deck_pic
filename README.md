# MTG Deck Pic Generator

Create one picture of your whole Magic deck from a text decklist and photos or
scans of your own cards. You can use signed cards, different languages, or any
other versions from your collection.

Supported layouts: **60 cards + 15 sideboard**, **80 cards + 15 sideboard**, and
now **100-card Commander decks** (a 10×10 picture, with no sideboard).

## 1. Download the program

You do **not** need Git, Go, or any programming tools to use it. Download the
executable for your computer and put it in a new folder, for example `MTGDeckPic`:

| Computer | Download |
| --- | --- |
| Mac with an Apple Silicon chip (M1, M2, etc.) | [deck_pic_generator](deck_pic_generator?raw=true) |
| Mac with an Intel processor | [deck_pic_generator_intel](deck_pic_generator_intel?raw=true) |
| Windows PC with an Intel or AMD processor (x64) | [deck_pic_generator.exe](deck_pic_generator.exe?raw=true) |
| Windows PC with an ARM processor (ARM64) | [deck_pic_generator_arm64.exe](deck_pic_generator_arm64.exe?raw=true) |

If GitHub shows a file page instead of downloading, click **Download raw file**.
Keep the downloaded filename as shown in the table.

Alternatively, download the entire repository using **Code → Download ZIP**
and extract it. This includes the executables, example decklists, and example
card images, so you can try `grixis_delver` immediately.

![Where to download the repository](screenshots/download.png)

## 2. Add your card images and decklist

Inside the folder containing the executable, create two folders named exactly
`img` and `decklist`. If you downloaded the whole repository, they already exist.

```text
MTGDeckPic/
├── deck_pic_generator.exe     ← the executable you downloaded; the Mac name differs
├── img/
│   ├── Brainstorm.png         ← your individual card images
│   └── Ponder.jpg
└── decklist/
    └── my_deck.txt            ← your complete decklist
```

**Card images:** use `.png`, `.jpg`, or `.jpeg` files. Each filename must match
the card name in the decklist exactly, including capitalization. For example,
`Brainstorm.png` matches `Brainstorm`. If several extensions exist for the same
name, the program prefers `.png`, then `.jpg`, then `.jpeg`.

**Decklist:** use a plain-text editor such as Notepad on Windows or TextEdit on
Mac (choose **Format → Make Plain Text**). Save the file as `my_deck.txt` inside
`decklist`. Make sure the filename ends in `.txt`, not `.rtf` or `.txt.txt`.

Write one quantity and card name per line:

```text
4 Brainstorm
4 Ponder
1 Brazen Borrower
```

This is only a short example of the syntax; your complete list must have one of
the totals below. Counts must be positive integers. Blank lines and comment
lines starting with `//` or `#` are allowed. Spaces or tabs can separate the
count from the name; Windows line endings are supported.

| Deck | What to put in the file |
| --- | --- |
| 60 + 15 | All 60 main-deck cards first, followed by all 15 sideboard cards |
| 80 + 15 | All 80 main-deck cards first, followed by all 15 sideboard cards |
| Commander | All 100 cards, including your commander(s); no sideboard |

The total selects the layout automatically. Cards appear in the same order as
the file. You can use `// Sideboard` as a heading; a bare `Sideboard` line is not
supported. Set codes and collector numbers are not parsed.

## 3. Run it on your computer

### On Mac

1. Open the **Terminal** app (search for Terminal using Spotlight).
2. Type `cd` followed by a space, drag your `MTGDeckPic` folder from Finder into
   the Terminal window, then press Return. This tells Terminal which folder to
   use. You can also type the full path, for example:

   ```sh
   cd "/Users/yourname/Downloads/MTGDeckPic"
   ```

3. The first time you download the executable, allow it to run with:

   ```sh
   chmod +x ./deck_pic_generator
   ```

4. Generate the picture:

   ```sh
   ./deck_pic_generator -deck my_deck
   ```

On an **Intel Mac**, use `deck_pic_generator_intel` instead in both commands:

```sh
chmod +x ./deck_pic_generator_intel
./deck_pic_generator_intel -deck my_deck
```

Replace `my_deck` with your decklist's filename **without** `.txt`. If the name
contains spaces, put it in quotes: `-deck "My Commander Deck"`.

### On Windows

To choose any decklist and see messages from the program:

1. Open your `MTGDeckPic` folder in **File Explorer**.
2. Click the address bar at the top, type `cmd`, and press Enter. This opens
   **Command Prompt** already in the correct folder.
3. Run:

   ```bat
   deck_pic_generator.exe -deck my_deck
   ```

Replace `my_deck` with your decklist's filename **without** `.txt`. Use quotes
for spaces, for example `-deck "My Commander Deck"`. On Windows ARM64, use
`deck_pic_generator_arm64.exe` instead of `deck_pic_generator.exe`.

If you prefer **PowerShell**, open it in that same folder and use the `.\` prefix:

```powershell
.\deck_pic_generator.exe -deck my_deck
```

If you already use **Git Bash**, open it in that folder and run:

```sh
./deck_pic_generator.exe -deck my_deck
```

**Can I double-click the Windows executable?** Yes. Double-clicking supplies no
arguments, so it always reads `decklist/grixis_delver.txt` and writes
`decklist/grixis_delver.jpg`. It does not ask you to choose a filename. To use
that method for your own deck, save your complete list as `grixis_delver.txt`
and put its card images in `img/`. The console window may close after running;
look for the resulting JPEG in `decklist/`. If it does not appear, use Command
Prompt as above so you can read the error message.

### Where is the finished picture?

It appears beside the text file: `decklist/my_deck.jpg`. Open it with your usual
photo viewer. Running the same deck again **replaces** the existing JPEG.

Omitting `-deck` uses `grixis_delver`. The commands above assume you are inside
the folder containing `img/` and `decklist/`. You can optionally use
`-dir "path/to/another/folder"` to select a different data folder.

## Commander decks: 100 cards

Put all **100 cards, including the commander**, in one text file. With two
commanders, both count toward that same total of 100. Put the commander(s)
first if you want them in the top-left positions. Run it the same way as any
other deck, for example `-deck my_commander_deck`.

The result is a **10×10 grid, 1600×2240 pixels**, with no sideboard rows. The
program creates pictures; it does not check deck legality, singleton rules,
or color identity.

The repository includes [commander_demo.txt](decklist/commander_demo.txt) and
its [generated picture](decklist/commander_demo.jpg). This sample uses 100 cards
from the included images, with intentional repeats to demonstrate the layout;
it is not a legal Commander deck. If you downloaded the whole repository, try
`-deck commander_demo`.

## Optional: download missing card images

Add `-d` to your usual command, for example:

```sh
# Mac
./deck_pic_generator -deck my_deck -d
```

```bat
REM Windows Command Prompt
deck_pic_generator.exe -deck my_deck -d
```

This needs an internet connection. Missing images are downloaded from Scryfall
and saved in `img/`; your existing images are used first. Missing or unreadable
images produce a warning and leave blank slots. A failed download can be retried
on the next run. A corrupt local image must be replaced or removed manually.

## Customize the picture

- **Background:** optionally put `background.jpg` in `img/`. It is scaled to the
  picture width and aligned with the bottom. Without it, empty areas are black.
- **Different versions of one card:** use names such as `Island_1` and `Island_2`
  in both the image filenames and the decklist. Otherwise, all copies use the
  same image.
- **Split cards and special characters:** filenames containing `/`, `:`, or
  other characters forbidden on Windows need an alias. For example, use
  `Fire Ice` and supply `Fire Ice.png` yourself. Aliases may not match Scryfall,
  so automatic downloading may not work for them.

## For developers: build from source

Regular users can use the checked-in executables above. This section is for
people who want to change the code or rebuild the program.

Install [Go](https://go.dev/dl/) and run commands from the repository root.
`.go-version` records **Go 1.24.5**, the compiler used for the bundled
executables. `go.mod` declares a minimum source-language version of Go 1.18.

Build an executable for **your current machine**:

```sh
# Mac / Linux
go build -o deck_pic_generator .
```

```powershell
# Windows
go build -o deck_pic_generator.exe .
```

The final `.` includes **all application Go files**, including `deck.go`,
`render.go`, and `image_resolver.go`. Building only `main.go` is insufficient.

The new `cmd/build` helper builds **all four target platforms**, regardless of
which machine you run it on:

```sh
go run ./cmd/build
```

This writes platform-named executables into `dist/` (ignored by Git). To refresh
the four **checked-in executables** in the repository root instead, run:

```sh
go run ./cmd/build -update-bundled
```

Rebuild those files when changing the application so people downloading the
repository receive the current behavior. The helper sets the target OS/CPU and
`CGO_ENABLED=0` for each build, without requiring different shell syntax on
Windows and Mac. Mac architectures produce separate executables.

Other development commands:

```sh
go run . -deck grixis_delver
go test ./...
```

With Make installed, `make build`, `make test`, `make dist`, and `make bundled`
are shortcuts. The executables are unsigned command-line programs; an OS may
show a security prompt. Cross-compilation verifies a build, not execution on
another OS.
