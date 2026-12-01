package pkg

import (
	"fmt"
	"os"
	"strconv"

	flag "github.com/spf13/pflag"
)

var Help = flag.BoolP("help", "h", false,
	"Print this message and exit.")

var Overwrite = flag.BoolP("overwrite", "o", false,
	"Overwrite existing files rather than choosing a unique name for the new one.")

var GenerateLists = flag.BoolP("generate-lists", "g", false,
	"Generate/regenerate the lists of supported websites for gallery and video downloads.")

var Verbose = flag.IntP("verbose", "v", 1, "Set verbosity level. Higher = more messages. 0-3")

var Sequential = flag.BoolP("sequential", "s", true,
		"If set, downloads are performed sequentially.")
var Concurrent = flag.BoolP("concurrent", "c", false,
		"If set, downloads are performed concurrently. Overrides --sequential.")

var Retries = flag.IntP("retries", "r", 5, "Number of times to retry gallery download. -1 = infinite.")
var RetriesStr = strconv.Itoa(*Retries)

var Port = flag.IntP("port", "p", 8080, "The port to connect or listen to.")

var PrintTitle = flag.BoolP("title", "t", false, "When listing the queue, print each link's HTML title.")

var Using = flag.StringP("using", "u", "",
	"Use the download handler specified rather than delegating based on URL.\n"+
	"Accepted are: 'gallery', 'video', 'mediafire', 'mega', 'instagram', 'gdrive', 'file'.")

func PrintHelp() {
	fmt.Printf("Gown v%s\n\nUsage: %s [OPTIONS] <URL(s)...>\n\nOptions:\n", VERSION, os.Args[0])
	flag.PrintDefaults()
}

func ParseFlags() {
	flag.Usage = PrintHelp
	flag.Parse()
	if *Retries < -1 {
		*Retries = -1
	}
	RetriesStr = strconv.Itoa(*Retries)
	if *Help {
		PrintHelp()
		os.Exit(0)
	}

	*Sequential = !*Concurrent

	if *Port <= 0 {
		_, _ = fmt.Fprintln(os.Stderr, "Port must be a positive integer.")
		os.Exit(1)
	}

	if *Using != "" {
		if _, found := DownloadHandlers[*Using]; !found {
			_, _ = fmt.Fprintf(os.Stderr, "Handler '%s' unrecognised.", *Using)
			os.Exit(1)
		}
	}
}
