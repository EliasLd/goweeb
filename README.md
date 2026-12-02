**English** | [Français](README_FR.md)

# goweeb

[![Latest Release](https://img.shields.io/github/v/release/EliasLd/goweeb)](https://github.com/EliasLd/goweeb/releases/latest)
[![CI](https://github.com/EliasLd/goweeb/actions/workflows/ci.yml/badge.svg)](https://github.com/EliasLd/goweeb/actions/workflows/ci.yml)
[![Container](https://github.com/EliasLd/goweeb/actions/workflows/container.yml/badge.svg)](https://github.com/EliasLd/goweeb/actions/workflows/container.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/EliasLd/goweeb)](https://github.com/EliasLd/goweeb)

**Download manga directly from your terminal.**

goweeb is a cross-platform manga downloader available as both an interactive **Terminal UI (TUI)** and a flexible **Command-Line Interface (CLI)**.

![goweeb TUI demo](./assets/demo.gif)

## Features

- Interactive TUI and script-friendly CLI.
- Multiple manga providers and languages.
- Flexible chapter selection such as `1-10`, `10-`, `-5`, or `1-10,20,30-40`.
- Multi-provider interactive search: query every provider at once, or filter by a single one.
- Integer and decimal chapter support.
- Automatic handling of unavailable chapters inside requested ranges.
- PDF output, CBZ archives (with ComicInfo.xml metadata), EPUB e-books or ebook-friendly image folders.
- `--continue` resumes where you left off, backed by a per-work manifest whose records are re-verified against the files on disk on every run.
- Work metadata: author, cover, description, tags and year attached to ComicInfo.xml and the manifest when the provider publishes them, with a provider → AniList cover fallback.
- Automatic HTTP retries for unstable connections and temporary server failures.
- Custom provider domains and compatible mirrors.
- Native binaries for Linux, macOS and Windows.
- OCI container image for `linux/amd64` and `linux/arm64`.

### Interactive search

Search for manga directly from the TUI and browse matching results as you type, with a fully keyboard-driven workflow from query to selection.

By default, the search queries **every provider at the same time** and their results are shown as they arrive, tagged with the provider they come from:

```text
1. Blue Lock [MangaDex (Multilingual)]
2. Blue Lock: Episode Nagi [Atsumoe (English)]
```

Results are sorted with the closest matches to the query first. `Ctrl+P` (or a click) opens the provider filter inside the search screen — searching all providers by default, or narrowing to a single one. Choosing a provider from the results automatically continues the workflow with it.

![goweeb interactive search demo](./assets/search-demo.gif)

## Quick start

### Native

Download the latest release for your operating system:

[**Download the latest version**](https://github.com/EliasLd/goweeb/releases/latest)

Then launch the interactive TUI:

```bash
./goweeb
```

Or use the CLI:

```bash
goweeb-cli --source weebcentral --range 1-10 "blue lock"
```

### Container

The official image contains both the **TUI** and **CLI**:

```text
ghcr.io/eliasld/goweeb:latest
```

Pull it with Podman:

```bash
podman pull ghcr.io/eliasld/goweeb:latest
```

Create a local download directory:

```bash
mkdir -p downloads
```

Launch the TUI:

```bash
podman run --rm -it \
  --userns=keep-id:uid=1000,gid=1000 \
  -v "$(pwd)/downloads:/home/goweeb/Documents:Z" \
  ghcr.io/eliasld/goweeb:latest
```

Or use the CLI:

```bash
podman run --rm -it \
  --userns=keep-id:uid=1000,gid=1000 \
  -v "$(pwd)/downloads:/home/goweeb/Documents:Z" \
  ghcr.io/eliasld/goweeb:latest \
  cli --source weebcentral --range 1-10 "blue lock"
```

> [!IMPORTANT]
> The official container writes downloads to `/home/goweeb/Documents`.
> Mount this directory to persist downloaded files on the host.

The image is OCI-compatible and can also be used with Docker. Depending on your host platform and container runtime, bind-mount ownership options may differ.

## Supported providers

| Provider | Language | Website |
| --- | --- | --- |
| WeebCentral | English | https://weebcentral.com |
| MangaDex | Multilingual | https://mangadex.org |
| MangaDot | English | https://mangadot.net |
| MangaBall | Multilingual | https://mangaball.com |
| Mangavyvy | English | https://mangavyvy.com |
| MangaTaro | English | https://mangataro.org |
| Toonkotsu | English | https://toonkotsu.com |
| MangaFreak | English | https://ww3.mangafreak.me |
| Atsumoe | English | https://atsu.moe |
| Anime-Sama | French | https://anime-sama.pw |

> [!NOTE]
> MangaDex entries hosted externally are currently ignored. goweeb only downloads chapters directly hosted by MangaDex.

> [!TIP]
> Support for additional providers can be added without changing the main download workflow.

## Installation

### Windows

1. Download the Windows archive from the [latest release](https://github.com/EliasLd/goweeb/releases/latest).
2. Extract it to a directory of your choice.
3. Open PowerShell or CMD in that directory.
4. Run the TUI or CLI executable.

### One-liner (Linux / macOS)

Download and install both binaries with a single command:

```bash
curl -fsSL https://raw.githubusercontent.com/EliasLd/goweeb/main/install.sh | sh
```

The script detects the platform, fetches the release (the latest one by default), verifies the archives against the published checksums, and installs `goweeb` (TUI) and `goweeb-cli` (CLI) into `~/.local/bin`:

- Pin a release: `GOWEEB_VERSION=v4.8.0 curl -fsSL ... | sh` (the leading `v` is optional).
- Choose another directory: `INSTALL_DIR=/opt/goweeb curl -fsSL ... | sh`.
- Re-running the script updates the binaries in place.

The script targets Linux and macOS only; on Windows, use the archives as shown above.

### Linux / macOS

Download the archive matching your operating system (`darwin` for macOS), then make the binary executable. The CLI archive carries the binary as `goweeb-cli`, and the TUI archive as `goweeb`:

```bash
chmod +x goweeb
```

Optionally move it somewhere available in your `PATH`:

```bash
sudo mv goweeb /usr/local/bin/
```

### Build from source

Clone the repository:

```bash
git clone https://github.com/EliasLd/goweeb.git
cd goweeb
```

Build the TUI:

```bash
go build -o goweeb-tui ./cmd/goweeb-tui
```

Build the CLI:

```bash
go build -o goweeb-cli ./cmd/goweeb-cli
```

## Terminal UI

The TUI is the easiest way to use goweeb interactively.

Launch it and follow the interface:

```bash
./goweeb
```

The workflow is straightforward:

1. Enter a manga title.
2. Configure the output options.
3. Search: all providers are queried at once, or use the provider filter inside the search screen.
4. Select the correct manga when multiple results are found.
5. Select a scan version or language when applicable.
6. Choose the chapters to download.
7. Follow the download progress directly from the TUI.

When only one manga or scan version is available, goweeb selects it automatically.

The running version stays in the terminal's bottom-left corner.

## Automatic updates

On startup, both UIs check the project's [GitHub releases](https://github.com/EliasLd/goweeb/releases/latest) for a newer version. The check takes at most a few seconds, never blocks the app when offline, and builds made from source (no release tag) skip it.

When one is available:

- The **TUI** opens a small box over the interface: `Yes` installs, `No` or `Esc` keeps the current version.
- The **CLI** prompts `Update now? [y/N]`; pressing Enter (empty answer) keeps the current version.

Accepting downloads the release archive, verifies it against the checksum the GitHub release API publishes for it, and replaces the running binary in place — `/usr/bin/goweeb` stays `/usr/bin/goweeb`, Windows included (a running `.exe` is renamed aside first, its leftover copy disappearing on the run after that). The replacement takes effect on the next start, and the binary directory must be writable: elevate or install to a location you can write when needed.

The v4.9.0 release renamed the CLI binary inside its archives from `goweeb` to `goweeb-cli`, so a CLI older than v4.9.0 cannot self-update into v4.9.0 or later and needs one manual download in between.

On the CLI, `--no-update-check` skips the check entirely, and `--version` prints the running version.

## Command-Line Interface

The CLI is useful for scripting, automation, or quickly downloading known chapters.

### Basic syntax

```bash
goweeb-cli --source <provider> [options] "manga-name"
```

`--source` is required in CLI mode.

Manga titles may be quoted or unquoted. Quotes are recommended for titles containing spaces.

When using an unquoted title, place it after all CLI options.

### Options

| Option | Shortcut | Description |
| --- | --- | --- |
| `--source <provider>` | — | Provider used to search for and download the manga. Required in CLI mode. |
| `--all` | `-a` | Download all available chapters. |
| `--range <selection>` | `-r` | Download specific chapters, ranges, or multiple ranges. |
| `--volume <selection>` | — | Download the volumes the provider lists instead of chapters, same syntax as `--range`. Only on providers carrying volume data. See [Volume downloads](#volume-downloads). |
| `--scan-dir <folder>` | `-d` | Output directory. Default: `scan` in the native CLI. |
| `--ebook-friendly` | — | Store chapter images in `Chapter XXX/` folders instead of generating PDFs. |
| `--cbz` | — | Save each chapter as a CBZ archive (pages numbered `001.jpg`, `002.jpg`, …) instead of generating PDFs. Cannot be combined with `--ebook-friendly` or `--epub`. |
| `--epub` | — | Save each chapter as an EPUB 3 e-book instead of generating PDFs. Cannot be combined with `--ebook-friendly` or `--cbz`. See [EPUB mode](#epub-mode). |
| `--layout <scheme>` | — | Naming scheme of downloaded files. `series` (default) groups files per work with reader-friendly names; `flat` keeps the original naming. See [Output layout](#output-layout). |
| `--continue` | `-c` | Skip chapters already downloaded in the output directory. See [Resuming downloads](#resuming-downloads). |
| `--no-external-covers` | — | Disable the external database fallback (AniList) when no provider carries a work cover. See [Work metadata](#work-metadata). |
| `--domain <url>` | `-u` | Override the selected provider's default domain. |
| `--version` | — | Show the running version and exit. |
| `--list-providers` | — | Print the supported providers and exit. |
| `--no-update-check` | — | Skip the version update check on startup. See [Automatic updates](#automatic-updates). |
| `--debug` | — | Enable verbose debug logging. |

Inside the official container, the output directory is fixed to:

```text
/home/goweeb/Documents
```

### Chapter ranges

Supported formats:

```text
10             # Chapter 10 only
1-10           # Chapters 1 through 10
10-            # Chapter 10 through the latest available chapter
-10            # Last 10 available chapters
1-10,20-30     # Multiple ranges
1,5,10         # Individual chapters
1-10,25,40-50  # Ranges and individual chapters combined
```

Decimal chapters are supported as well:

```text
6.5
1-6.5
6,6.5,7
```

Selections are matched against chapters actually available from the selected provider.

For example, if only chapters `1-50` and `70-100` exist, requesting:

```text
1-100
```

downloads the available chapters while automatically skipping `51-69`.

If neither `--all` nor `--range` is provided, goweeb asks you interactively which chapters to download.

## Volume downloads

Some providers know which volumes a work is actually split into — MangaDex and MangaBall are among them. Those volumes can be downloaded with `--volume`, which applies the same selection syntax as `--range` to volume numbers:

```text
1              # Volume 1 only
1-5            # Volumes 1 through 5
10-            # Volume 10 onwards
-3             # The last 3 available volumes
1,3,5          # Individual volumes
```

```bash
goweeb-cli --source mangadex --volume 1-5 --cbz "berserk"
```

With `--cbz`, each volume is downloaded as a single archive, `{Series} Vol. 01.cbz`: inside, every chapter keeps a zero-padded folder (mirroring the on-disk layout), with one series-wide `ComicInfo.xml` describing the volume.

With `--epub`, volumes are bundled the same way into one e-book per volume, `{Series} Vol. 01.epub`: one spine continuous across chapters, a table of contents listing every chapter, and the volume metadata inside the package document.

With PDF or `--ebook-friendly` output, chapters stay individual files or folders, grouped under a volume directory:

```text
scan/
└── Berserk/
    └── Vol. 01/
        ├── Berserk - c001.pdf
        └── ...
```

Notes:

- Volume data comes from the providers themselves: a work whose chapters carry no volume tags offers no volume mode, and chapters remain the way to download it.
- Untagged chapters (numbered specials, prologues) are never claimed by a volume; download those with the chapter mode.
- Without `--volume`, the interactive flow proposes volumes when the provider lists them; the TUI shows a "Download as volumes" checkbox on the same condition.
- `--volume` cannot be combined with `--all` or `--range`.

## Output layout

By default, goweeb groups every download of a work under a folder named after the series, with padded, reader-friendly filenames that sort in reading order. The scheme is parsed by libraries such as Komga and Kavita:

```text
scan/
└── One Piece/
    ├── One Piece - c001.cbz
    ├── One Piece - c006.5.cbz
    └── One Piece - c010.cbz
```

Series names containing characters illegal in paths (slashes, colons, …) are sanitized for folder and file names.

Use `--layout flat` to keep the historical flat naming instead:

```text
scan/
├── One Piece_1.cbz
├── One Piece_6.5.cbz
└── One Piece_10.cbz
```

The `series` layout applies to every output mode: CBZ, PDF and EPUB archives, and ebook-friendly chapters folders.

## Resuming downloads

`--continue` skips chapters already downloaded in the output directory:

```bash
goweeb-cli --source mangadex --all --continue "one piece"
```

It composes with the other selection options: `--all --continue` fetches only the missing chapters, and `--range 1-100 --continue` fetches only the missing chapters within that range. In volume mode, `--volume --continue` skips a volume bundle only when every chapter it carries is already on disk, and rebuilds a partially recorded bundle whole.

goweeb keeps a small JSON manifest per work inside its output folder:

```text
scan/
└── One Piece/
    ├── One Piece - c001.cbz
    ├── One Piece - c002.cbz
    └── One Piece.goweeb.json
```

The manifest records what was produced, in which format, from where — plus the work metadata when a lookup found some:

```json
{
  "version": 1,
  "series": "One Piece",
  "provider": "mangadex",
  "scanPath": "en",
  "workUrl": "https://mangadex.org/title/...",
  "kind": "chapter",
  "metadata": {
    "author": "Eiichiro Oda",
    "coverUrl": "https://uploads.mangadex.org/covers/.../cover.jpg",
    "coverSource": "mangadex",
    "description": "...",
    "tags": ["Action", "Adventure", "Comedy"],
    "originalLanguage": "ja",
    "year": 1997
  },
  "coverFile": "One Piece.cover.jpg",
  "chapters": [
    {
      "number": "6.5",
      "label": "Chapter 6.5",
      "url": "https://mangadex.org/chapter/...",
      "format": "cbz",
      "file": "One Piece - c006.5.cbz",
      "downloadedAt": "2026-11-07T12:00:00Z"
    }
  ]
}
```

In the flat layout, the manifest sits at the output root, keyed by the series name.

The files on disk stay the source of truth: each run re-checks the recorded chapters against the actual artifacts, so chapters deleted or damaged by hand — or truncated by an interrupted download — are simply downloaded again. A chapter that exists in one format still downloads in another format when requested.

Manifests are written on every download run (not only with `--continue`): the chapter records and the work metadata keep the folders self-describing for other tools, such as the coming web interface.

## Work metadata

goweeb describes the works it downloads — author, cover, description, tags, year — when the provider publishes them. The data enriches the CBZ `ComicInfo.xml` (Writer, Penciller, Genre, Description, Year, LanguageISO) and is cached in the manifest, so every downloaded folder stays self-describing.

Covers land next to the manifest:

```text
scan/
└── One Piece/
    ├── One Piece.cover.jpg
    ├── One Piece - c001.cbz
    └── One Piece.goweeb.json
```

When a provider offers little data, a work cover falls back through a ladder, in order:

1. the work's own provider (site data only),
2. the [AniList](https://anilist.co) database — `--no-external-covers` disables this layer,
3. a generated placeholder, rendered by consumers (the future web interface) instead of being written to disk.

The guardrail is deliberate: a cover (and any metadata) attaches only on an exact, unambiguous title match; titles matching several works get nothing — a wrong cover is worse than no cover.

Lookups never fail a download: any failure degrades to empty metadata, logged, and a later run can fill it in. Results are cached — a work with recorded metadata performs no metadata calls on re-runs.

## Examples

### Download all chapters

```bash
goweeb-cli --source mangadex --all "one piece"
```

### Download a chapter range

```bash
goweeb-cli --source weebcentral --range 100-120 "jujutsu kaisen"
```

### Download the latest chapters

Download the last 10 available chapters:

```bash
goweeb-cli --source animesama --range -10 "one piece"
```

### Combine options

```bash
goweeb-cli \
  --source weebcentral \
  --range 1-50 \
  --scan-dir scans \
  --ebook-friendly \
  "one piece"
```

### Use a custom provider domain

```bash
goweeb-cli \
  --source animesama \
  --domain https://example.com \
  --all \
  "one piece"
```

Custom domains are useful when a provider changes domain while remaining compatible with the existing scraper.

## Ebook-friendly mode

> [!WARNING]
> Ebook-friendly mode does not generate EPUB files.

Instead of creating one PDF per chapter, goweeb saves manga pages into separate chapter directories:

```text
scan/
└── One Piece/
    ├── Chapter 001/
    │   ├── 001.jpg
    │   ├── 002.jpg
    │   └── ...
    ├── Chapter 002/
    │   ├── 001.jpg
    │   └── ...
    └── ...
```

Example:

```bash
goweeb-cli \
  --source weebcentral \
  --all \
  --ebook-friendly \
  "one piece"
```

This structure can then be processed by tools such as [Kindle Comic Converter](https://github.com/ciromattia/kcc) for Kindle, Kobo and other e-readers: point KCC at the work's folder and it picks up each `Chapter NNN` folder as a chapter.

## CBZ mode

With `--cbz`, goweeb saves each selected chapter as a CBZ comic book archive, one file per chapter:

```text
scan/
└── One Piece/
    ├── One Piece - c001.cbz
    ├── One Piece - c002.cbz
    └── ...
```

Each archive contains a `ComicInfo.xml` metadata file (series title, chapter number and label, page count) plus the chapter pages at its root, numbered sequentially so readers keep the correct order:

```text
ComicInfo.xml
001.jpg
002.jpg
003.jpg
...
```

Comic libraries such as [Komga](https://komga.org), Kavita and Mihon read `ComicInfo.xml` to index downloaded chapters automatically.

CBZ files work with most comic readers and can be processed by tools such as [Kindle Comic Converter](https://github.com/ciromattia/kcc), which accepts CBZ as input directly.

Example:

```bash
goweeb-cli \
  --source weebcentral \
  --all \
  --cbz \
  "one piece"
```

## EPUB mode

With `--epub`, goweeb saves each selected chapter as an EPUB 3 e-book, one file per chapter:

```text
scan/
└── One Piece/
    ├── One Piece - c001.epub
    ├── One Piece - c002.epub
    └── ...
```

Each book is a fixed-layout EPUB: one page per spine entry, rendered full-bleed at the page's real dimensions, so e-readers page through it like a print book. The package document carries the work metadata (series, chapter title, author, description, tags, year) and the recorded series cover - or the first page when no cover was recorded - becomes the book cover.

Unlike CBZ, pages are not kept verbatim: WebP pages are transcoded to JPEG on purpose, because e-reader firmware (Kobo notably) renders WebP blank.

This is the format e-readers consume directly: [KOReader](https://koreader.rocks) on Kobo, Kindle or any device opens these files as-is, and the Kobo stock reader handles them too. In volume mode the chapters merge into one book per volume, with every chapter reachable through the table of contents.

Example:

```bash
goweeb-cli \
  --source weebcentral \
  --all \
  --epub \
  "one piece"
```

## Contributing

Contributions are very welcome.

goweeb's provider architecture is designed to make adding support for new manga websites relatively isolated from the rest of the application.

Contributions can include:

- New providers.
- Fixes for existing providers.
- TUI or CLI improvements.
- Tests and reliability improvements.
- Documentation.
- Bug reports and feature suggestions.

See [**CONTRIBUTING.md**](CONTRIBUTING.md) for development guidelines and instructions for adding a provider.

## Support the project

If goweeb is useful to you, consider leaving a ⭐ on the repository.

It helps the project become easier to discover and is always appreciated.

<a href="https://www.star-history.com/?repos=EliasLd%2Fgoweeb&type=date&legend=top-left">
  <picture>
    <source
      media="(prefers-color-scheme: dark)"
      srcset="https://api.star-history.com/chart?repos=EliasLd/goweeb&type=date&theme=dark&legend=top-left"
    />
    <source
      media="(prefers-color-scheme: light)"
      srcset="https://api.star-history.com/chart?repos=EliasLd/goweeb&type=date&legend=top-left"
    />
    <img
      alt="Star History Chart"
      src="https://api.star-history.com/chart?repos=EliasLd/goweeb&type=date&legend=top-left"
    />
  </picture>
</a>

## ⚠️ Disclaimer

goweeb is intended for personal use and educational purposes.

Whenever possible, please support manga authors and publishers by purchasing official releases or using legal distribution platforms.
