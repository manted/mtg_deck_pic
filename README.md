# MTG Deck Pic Generator

Create one picture of your whole Magic deck from a text decklist and photos or
scans of your own cards. You can use signed cards, different languages, or any
other versions from your collection.

Supported layouts: **60 cards + 15 sideboard**, **80 cards + 15 sideboard**, and
now **100-card Commander decks** (a 10×10 picture, with no sideboard).

You do not need programming experience. There are three steps:
**download the program → add your card images and a decklist → run it to make a picture**.
The program does not have a separate app window; the instructions below show
exactly what to click and type. You do not need to understand the commands.

## 1. Download the program

You do **not** need Git, Go, or any programming tools to use it. Download the
executable for your computer and put it in a new folder, for example `MTGDeckPic`:

| Computer | Download |
| --- | --- |
| Mac with an Apple Silicon chip (M1, M2, etc.) | [deck_pic_generator](deck_pic_generator?raw=true) |
| Mac with an Intel processor | [deck_pic_generator_intel](deck_pic_generator_intel?raw=true) |
| Windows PC with an Intel or AMD processor (x64) | [deck_pic_generator.exe](deck_pic_generator.exe?raw=true) |
| Windows PC with an ARM processor (ARM64) | [deck_pic_generator_arm64.exe](deck_pic_generator_arm64.exe?raw=true) |

**Not sure which download to choose?**

- **Mac:** click the Apple menu ** → About This Mac**. If you see **Chip** and an
  Apple chip name, choose the first download. If you see **Processor** and
  **Intel**, choose the second. [Apple's illustrated guide](https://support.apple.com/en-us/116943).
- **Windows:** open **Start → Settings → System → About**. Under **Device
  specifications**, find **System type**. Choose `deck_pic_generator.exe` for
  **x64-based processor**, or `deck_pic_generator_arm64.exe` for **ARM-based
  processor**. These downloads require 64-bit Windows.
  [Microsoft's guide](https://support.microsoft.com/en-us/windows/experience/compatibility/32-bit-and-64-bit-windows-frequently-asked-questions).

Each download works on compatible computers of that type; it is not tied to the
computer used to build it. You do not need to generate your own copy just because
you have a different model of Mac or PC.

If GitHub shows a file page instead of downloading, click **Download raw file**.
Keep the downloaded filename as shown in the table.

Alternatively, download the entire repository using **Code → Download ZIP**
and extract it. This `images` branch now keeps the full card collection in the
separate [mtg_card_pics repository](https://github.com/manted/mtg_card_pics).
It includes executables and decklists; add your own images or use the optional
library below before generating a picture.

![Where to download the repository](screenshots/download.png)

## 2. Add your card images and decklist

Inside the folder containing the executable, create two folders named exactly
`img` and `decklist`. Create either folder if it is missing.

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

If macOS blocks it because the developer cannot be verified, this download is
not signed or notarized by Apple. If you trust your download from this
repository, use Apple's per-app instructions under **System Settings → Privacy
& Security → Open Anyway**, then run the command again. See
[Apple's illustrated instructions](https://support.apple.com/en-us/102445).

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

<details>
<summary>Already use PowerShell or Git Bash? Click here for those commands.</summary>

If you prefer **PowerShell**, open it in that same folder and use the `.\` prefix:

```powershell
.\deck_pic_generator.exe -deck my_deck
```

If you already use **Git Bash**, open it in that folder and run:

```sh
./deck_pic_generator.exe -deck my_deck
```

</details>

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

## If something does not work

| What you see | What to do |
| --- | --- |
| No picture after double-clicking on Windows | Run it from Command Prompt using step 3 so the message stays visible. |
| A message that the decklist cannot be opened | Check that `my_deck.txt` is inside `decklist`, and that you used `-deck my_deck`. Check for a hidden extra `.txt` extension. |
| A message about the number of cards | Add the quantities in the text file. The total must be exactly 75, 95, or 100. |
| Blank spaces in the picture | Check the warning for the card name, then check its image filename and file format in `img/`. |
| `Permission denied` on Mac | Run the `chmod +x` command in the Mac instructions, using the name of your downloaded file. |
| The command or program cannot be found | Make sure Terminal or Command Prompt is open in your `MTGDeckPic` folder, and use the exact downloaded filename. |

If you still need help, [open an issue](https://github.com/manted/mtg_deck_pic/issues)
and include your computer type, the command you used, and the full error message.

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
from the image library, with intentional repeats to demonstrate the layout;
it is not a legal Commander deck. After setting up the library below, try
`-deck commander_demo`.

## Optional: use my separate card collection

My full collection now lives in
[mtg_card_pics](https://github.com/manted/mtg_card_pics). This `images` branch no
longer tracks pictures under `img/`. Existing users can keep their own ordinary
`img/` folder and continue using the generator unchanged.

On my Mac, `img` is a local symlink to `../mtg_card_pics/img`, so adding or
updating a picture in that library makes it available immediately. Local Git
sparse-checkout settings keep that link intact when changing branches, including
branches which still track example pictures. No manual sync command is needed.
See the image library README for setup, backup, and undo instructions.

The command and output location remain the same:

```sh
./deck_pic_generator -deck bant_beans
```

This reads `decklist/bant_beans.txt` and writes `decklist/bant_beans.jpg`. New
pictures downloaded with `-d` also go into the linked library. Commit and push
photo changes from `mtg_card_pics` to back them up. The migration does not rewrite
this repository's existing history; historical image versions remain there.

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

## Optional: build the program yourself

**You can skip this entire section if you downloaded the program above.**
Building means turning the source code into a runnable program. It requires
installing **Go** and downloading the source code. Running an already-built
program does not require Go. A different brand or model of computer alone is
not a reason to rebuild.

<details>
<summary>I want to build it myself — show the steps</summary>

1. Install [Go from its official website](https://go.dev/dl/). Select a download
   for your operating system and processor (the same information you checked
   in step 1 above). On Mac, open the `.pkg` installer; on Windows, use the
   `.msi` installer where available. Follow the [official installation
   instructions](https://go.dev/doc/install). Go must support your OS version.
2. Close and reopen Terminal on Mac or Command Prompt on Windows after
   installation. Type `go version` and press Return/Enter. It should print a
   Go version. If it says the command cannot be found, finish the Go installation
   before continuing.
3. On this repository's main page, click **Code → Download ZIP** and extract the
   downloaded file. Building needs this source-code folder; downloading only
   the executable is not enough. You do not need Git, Docker, or Make.
4. Open Terminal or Command Prompt **inside the extracted folder that contains
   `go.mod`**, using the same folder-opening steps from the run instructions
   above. Keep all the source files together.
5. Copy the command for your computer below and press Return/Enter. The first
   build needs internet access so Go can download the project's library.

On Mac:

```sh
go build -o deck_pic_generator .
```

On Windows (Command Prompt or PowerShell):

```powershell
go build -o deck_pic_generator.exe .
```

When the command finishes successfully, it normally prints nothing. The new
program is in that same folder and replaces the file with the same name. It
uses the platform of your installed Go toolchain. Run your new build with
`./deck_pic_generator -deck my_deck` on Mac, or
`deck_pic_generator.exe -deck my_deck` in Windows Command Prompt. Even on an
Intel Mac, this particular build command names the output `deck_pic_generator`.
Your `img/` and `decklist/` folders work exactly as described above.

`.go-version` records **Go 1.24.5**, the compiler used for the included
executables; this file does not install Go for you. `go.mod` declares a minimum
source-language version of Go 1.18.

The final `.` includes **all application Go files**, including `deck.go`,
`render.go`, and `image_resolver.go`. Building only `main.go` is insufficient.

### For maintainers: build the four downloads

The `cmd/build` helper builds **all four target platforms**, regardless of
which machine you run it on:

```sh
go run ./cmd/build
```

This creates a `dist` folder with the four programs below. Choose the matching
program for your computer; share the others with users of those computer types.
Place the selected program alongside your `img/` and `decklist/` folders.

| Computer | File inside `dist/` |
| --- | --- |
| Apple Silicon Mac | `deck_pic_generator-darwin-arm64` |
| Intel Mac | `deck_pic_generator-darwin-amd64` |
| Windows x64 | `deck_pic_generator-windows-amd64.exe` |
| Windows ARM64 | `deck_pic_generator-windows-arm64.exe` |

The `dist/` folder is ignored by Git. To refresh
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

</details>
