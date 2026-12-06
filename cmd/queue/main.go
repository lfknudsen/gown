package main

import (
	"fmt"
	"os"
	"strconv"

	flag "github.com/spf13/pflag"

	. "gown/pkg"
)

func main() {
	logFile := InitialiseLogging()
	defer CloseLogFile(logFile)
	ParseFlags()
	SetupDirs()

	if *GenerateLists {
		GenerateGalleryList()
		GenerateVideoList()
		WARN("Finished generating lists of supported domains.")
		if flag.NArg() == 0 {
			os.Exit(0)
		}
	}

	if flag.NArg() == 0 {
		PrintHelp()
		os.Exit(0)
	}

	if flag.NArg() == 1 && flag.Args()[0] == "download" {
		DownloadQueue()
		os.Exit(0)
	}

	if flag.NArg() == 2 && flag.Args()[0] == "download" {
		num, err := strconv.ParseUint(flag.Args()[1], 10, 64)
		if err != nil {
			if *Verbose >= 1 {
				_, _ = fmt.Fprintf(os.Stderr,
					"Expected an integer argument, but got %s",
					flag.Args()[1])
			}
			os.Exit(1)
		}
		DownloadFirstN(num)
		os.Exit(0)
	}

	if flag.NArg() == 1 && flag.Args()[0] == "list" {
		ListPrompt()
		os.Exit(0)
	}

	if flag.NArg() == 1 && flag.Args()[0] == "retry" {
		successful := Retry()
		INFO(fmt.Sprintf("Re-added %d URLs to the queue.", successful))
		DownloadQueue()
		os.Exit(0)
	}

	if flag.NArg() == 1 && (flag.Args()[0] == "dedup" || flag.Args()[0] == "uniq") {
		removed := Dedup()
		var message string
		switch removed {
		case 0:
			message = "No duplicates found."
		case 1:
			message = "Removed 1 duplicate from the queue."
		default:
			message = fmt.Sprintf("Removed %d duplicates from the queue.", removed)
		}
		INFO(message)
		os.Exit(0)
	}

	if flag.NArg() == 1 && flag.Args()[0] == "count" {
		count := Count()
		if *Verbose == 0 {
			fmt.Println(count)
		} else if count == 1 {
			fmt.Println("Queue contains \033[94m1\033[0m entry.")
		} else {
			fmt.Printf("Queue contains \033[94m%d\033[0m entries.", count)
		}
		os.Exit(0)
	}

	_, err := Queue(flag.Args()...)
	FATAL(err)

	DEBUG("Done")
}
