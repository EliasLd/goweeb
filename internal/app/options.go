package app

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/EliasLd/goweeb/internal/source"
	"github.com/EliasLd/goweeb/internal/version"
)

type RangeMode int

const (
	RangeNone RangeMode = iota
	RangeNormal
	RangeOpenEnded
	RangeLastN
)

func isValidProvider(name string) bool {
	return source.IsSupported(name)
}

func supportedProvidersList() string {
	providers := source.AvailableProviders()

	names := make([]string, 0, len(providers))

	for _, provider := range providers {
		names = append(names, provider.ID)
	}

	sort.Strings(names)

	return strings.Join(names, ", ")
}

// providersListing renders the managed providers, one aligned
// "ID  Label" row each, for the --list-providers option.
func providersListing() string {
	lines := make([]string, 0, len(source.AvailableProviders())+1)
	lines = append(lines, "Available providers:")

	for _, provider := range source.AvailableProviders() {
		lines = append(
			lines,
			fmt.Sprintf("%-12s  %s", provider.ID, provider.Label),
		)
	}

	return strings.Join(lines, "\n") + "\n"
}

// Holds parsed CLI arguments.
type Options struct {
	Slug      string
	Selection RangeSelection

	// VolumeSelection carries an explicit volume selection (volume
	// mode); chapter and volume selections never combine.
	VolumeSelection RangeSelection

	Continue bool

	// NoExternalCovers turns the external database layer of the
	// work-description ladder off.
	NoExternalCovers bool

	ScanDir       string
	CustomDomain  string
	Debug         bool
	EbookFriendly bool
	CBZ           bool
	EPUB          bool
	Source        string
	Layout        Layout

	// NoUpdateCheck skips the startup version check: interactive
	// runs prompt anyway, this is for scripts and offline use.
	NoUpdateCheck bool

	MangaURL string
	ScanPath string
}

func configureUsage() {
	defaultScanDir := DefaultCLIScanDir()
	flag.Usage = func() {
		out := flag.CommandLine.Output()

		fmt.Fprintln(out, "goweeb - Fast and lightweight manga downloader")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, `  goweeb [options] "<manga title>"`)
		fmt.Fprintln(out)

		fmt.Fprintln(out, "Required:")
		fmt.Fprintln(out, "  --source <provider>")
		fmt.Fprintln(out, "      Source provider")
		fmt.Fprintf(
			out,
			"      Supported: %s\n",
			supportedProvidersList(),
		)
		fmt.Fprintln(out)

		fmt.Fprintln(out, "Chapter selection:")
		fmt.Fprintln(out, "  --all")
		fmt.Fprintln(out, "  -a")
		fmt.Fprintln(out, "      Download all available chapters")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "  --range <selection>")
		fmt.Fprintln(out, "  -r <selection>")
		fmt.Fprintln(out, "      Select chapters to download")
		fmt.Fprintln(out, "      Examples:")
		fmt.Fprintln(out, "        10              chapter 10")
		fmt.Fprintln(out, "        1-10            chapters 1 through 10")
		fmt.Fprintln(out, "        10-             chapter 10 onwards")
		fmt.Fprintln(out, "        -10             last 10 available chapters")
		fmt.Fprintln(out, "        1-10,20-30      multiple ranges")
		fmt.Fprintln(out, "        1,5,10          multiple individual chapters")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "Volume selection:")
		fmt.Fprintln(out, "  --volume <selection>")
		fmt.Fprintln(out, "      Select volumes to download instead of chapters,")
		fmt.Fprintln(out, "      on the providers that list them")
		fmt.Fprintln(out, "      Same syntax as --range, applied to volume numbers")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "  --continue")
		fmt.Fprintln(out, "  -c")
		fmt.Fprintln(out, "      Skip chapters already downloaded in the output directory")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "  --no-external-covers")
		fmt.Fprintln(out, "      Disable the external database fallback for work covers")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "Output:")
		fmt.Fprintln(out, "  --scan-dir <directory>")
		fmt.Fprintln(out, "  -d <directory>")
		fmt.Fprintf(
			out,
			"      Output directory (default: %s)\n",
			defaultScanDir,
		)
		fmt.Fprintln(out)

		fmt.Fprintln(out, "  --ebook-friendly")
		fmt.Fprintln(out, "      Save chapters as image folders instead of PDF files")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "  --cbz")
		fmt.Fprintln(out, "      Save chapters as CBZ archives instead of PDF files")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "  --epub")
		fmt.Fprintln(out, "      Save chapters as EPUB e-books instead of PDF files")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "  --layout <scheme>")
		fmt.Fprintln(out, "      Naming scheme of downloaded files")
		fmt.Fprintln(out, "      series (default): {output}/{Series}/{Series} - c{number}")
		fmt.Fprintln(out, "      flat:             {output}/{Series}_{number}")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "Provider options:")
		fmt.Fprintln(out, "  --domain <domain>")
		fmt.Fprintln(out, "  -u <domain>")
		fmt.Fprintln(out, "      Override the provider's default domain")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "Other:")
		fmt.Fprintln(out, "  --version")
		fmt.Fprintln(out, "      Show the running version and exit")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "  --list-providers")
		fmt.Fprintln(out, "      Show the managed providers and exit")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "  --no-update-check")
		fmt.Fprintln(out, "      Skip the version update check")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "  --debug")
		fmt.Fprintln(out, "      Enable verbose debug logging")
		fmt.Fprintln(out)

		fmt.Fprintln(out, "  --help")
		fmt.Fprintln(out, "  -h")
		fmt.Fprintln(out, "      Show this help message")
	}
}

func ParseFlags() Options {
	configureUsage()

	var (
		all           bool
		sourceName    string
		rangeStr      string
		volumeStr     string
		scanDir       string
		ebookFriendly bool
		cbz           bool
		epub          bool
		customDomain  string
		debug         bool
		showVersion   bool

		listProviders bool

		noUpdateCheck bool
		layoutStr     string
		cont          bool

		noExternalCovers bool
	)

	// Chapter selection.
	flag.BoolVar(
		&all,
		"all",
		false,
		"Download all available chapters",
	)
	flag.BoolVar(
		&all,
		"a",
		false,
		"Shorthand for --all",
	)

	flag.StringVar(
		&rangeStr,
		"range",
		"",
		"Chapter selection",
	)
	flag.StringVar(
		&rangeStr,
		"r",
		"",
		"Shorthand for --range",
	)

	flag.StringVar(
		&volumeStr,
		"volume",
		"",
		"Volume selection, on the providers that list volumes",
	)

	flag.BoolVar(
		&cont,
		"continue",
		false,
		"Skip chapters already downloaded in the output directory",
	)
	flag.BoolVar(
		&cont,
		"c",
		false,
		"Shorthand for --continue",
	)

	flag.BoolVar(
		&noExternalCovers,
		"no-external-covers",
		false,
		"Disable the external database fallback for work covers",
	)

	// Provider.
	flag.StringVar(
		&sourceName,
		"source",
		"",
		"Source provider",
	)

	flag.StringVar(
		&customDomain,
		"domain",
		"",
		"Override the provider's default domain",
	)
	flag.StringVar(
		&customDomain,
		"u",
		"",
		"Shorthand for --domain",
	)

	// Output.
	defaultScanDir := DefaultCLIScanDir()

	flag.StringVar(
		&scanDir,
		"scan-dir",
		defaultScanDir,
		"Directory to save generated files",
	)

	flag.StringVar(
		&scanDir,
		"d",
		defaultScanDir,
		"Shorthand for --scan-dir",
	)

	flag.BoolVar(
		&ebookFriendly,
		"ebook-friendly",
		false,
		"Save chapters as image folders instead of PDF files",
	)

	flag.BoolVar(
		&cbz,
		"cbz",
		false,
		"Save chapters as CBZ archives instead of PDF files",
	)

	flag.BoolVar(
		&epub,
		"epub",
		false,
		"Save chapters as EPUB e-books instead of PDF files",
	)

	flag.StringVar(
		&layoutStr,
		"layout",
		string(DefaultLayout),
		"Naming scheme of downloaded files ("+LayoutChoices()+")",
	)

	// Misc.
	flag.BoolVar(
		&debug,
		"debug",
		false,
		"Enable verbose debug logging",
	)

	flag.BoolVar(
		&showVersion,
		"version",
		false,
		"Show the running version and exit",
	)

	flag.BoolVar(
		&listProviders,
		"list-providers",
		false,
		"Show the managed providers and exit",
	)

	flag.BoolVar(
		&noUpdateCheck,
		"no-update-check",
		false,
		"Skip the version update check on startup",
	)

	flag.Parse()

	if showVersion {
		fmt.Printf("goweeb %s\n", version.String())
		os.Exit(0)
	}

	if listProviders {
		fmt.Print(providersListing())
		os.Exit(0)
	}

	args := flag.Args()

	if len(args) < 1 {
		fmt.Fprintln(
			os.Stderr,
			"Missing manga title.",
		)
		fmt.Fprintln(os.Stderr)

		flag.Usage()
		os.Exit(2)
	}

	// Allows both:
	//
	//   goweeb ... "one piece"
	//
	// and:
	//
	//   goweeb ... one piece
	//
	// as long as the positional arguments come after the flags.
	slug := strings.TrimSpace(
		strings.Join(args, " "),
	)

	sourceName = strings.ToLower(
		strings.TrimSpace(sourceName),
	)

	if sourceName == "" {
		fmt.Fprintln(
			os.Stderr,
			"Missing required option: --source",
		)

		fmt.Fprintf(
			os.Stderr,
			"Supported providers: %s\n",
			supportedProvidersList(),
		)

		os.Exit(2)
	}

	if !isValidProvider(sourceName) {
		fmt.Fprintf(
			os.Stderr,
			"Unsupported source provider: %q\n",
			sourceName,
		)

		fmt.Fprintf(
			os.Stderr,
			"Supported providers: %s\n",
			supportedProvidersList(),
		)

		os.Exit(2)
	}

	rangeStr = strings.TrimSpace(rangeStr)

	if all && rangeStr != "" {
		fmt.Fprintln(
			os.Stderr,
			"--all and --range cannot be used together",
		)

		os.Exit(2)
	}

	if volumeStr != "" && (all || rangeStr != "") {
		fmt.Fprintln(
			os.Stderr,
			"--volume cannot be used together with --all or --range",
		)

		os.Exit(2)
	}

	if ebookFriendly && cbz {
		fmt.Fprintln(
			os.Stderr,
			"--ebook-friendly and --cbz cannot be used together",
		)

		os.Exit(2)
	}

	if ebookFriendly && epub {
		fmt.Fprintln(
			os.Stderr,
			"--ebook-friendly and --epub cannot be used together",
		)

		os.Exit(2)
	}

	if cbz && epub {
		fmt.Fprintln(
			os.Stderr,
			"--cbz and --epub cannot be used together",
		)

		os.Exit(2)
	}

	layout, err := ParseLayout(layoutStr)
	if err != nil {
		fmt.Fprintln(
			os.Stderr,
			err,
		)

		os.Exit(2)
	}

	var selection RangeSelection

	if all {
		selection.All = true
	} else if rangeStr != "" {
		parsedSelection, err := ParseRangeExpression(
			rangeStr,
		)
		if err != nil {
			fmt.Fprintf(
				os.Stderr,
				"Invalid chapter selection: %v\n",
				err,
			)

			os.Exit(2)
		}

		selection = parsedSelection
	}

	var volumeSelection RangeSelection

	if volumeStr != "" {
		parsedVolumes, err := ParseRangeExpression(
			volumeStr,
		)
		if err != nil {
			fmt.Fprintf(
				os.Stderr,
				"Invalid volume selection: %v\n",
				err,
			)

			os.Exit(2)
		}

		volumeSelection = parsedVolumes
	}

	customDomain = strings.TrimSpace(
		customDomain,
	)

	if customDomain != "" {
		customDomain = strings.TrimSuffix(
			customDomain,
			"/",
		)

		if !strings.HasPrefix(customDomain, "http://") &&
			!strings.HasPrefix(customDomain, "https://") {
			customDomain = "https://" + customDomain
		}
	}

	if _, err := os.Stat(scanDir); os.IsNotExist(err) {
		const defaultDirPerm = 0755

		if err := os.MkdirAll(
			scanDir,
			defaultDirPerm,
		); err != nil {
			log.Fatalf(
				"Failed to create scan-dir (%s): %v",
				scanDir,
				err,
			)
		}
	}

	return Options{
		Slug:             slug,
		Selection:        selection,
		VolumeSelection:  volumeSelection,
		Continue:         cont,
		NoExternalCovers: noExternalCovers,
		Source:           sourceName,
		ScanDir:          ResolveOutputDir(scanDir),
		CustomDomain:     customDomain,
		Debug:            debug,
		EbookFriendly:    ebookFriendly,
		CBZ:              cbz,
		EPUB:             epub,
		Layout:           layout,
		NoUpdateCheck:    noUpdateCheck,
	}
}
