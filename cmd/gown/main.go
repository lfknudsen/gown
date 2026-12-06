package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"

	flag "github.com/spf13/pflag"

	. "gown/pkg"
	"gown/pkg/util"
	"gown/pkg/web"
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
		if len(flag.Args()) == 0 {
			os.Exit(0)
		}
	}

	if flag.NArg() == 0 {
		PrintHelp()
		os.Exit(0)
	}

	if flag.Args()[0] == "queue" {
		if flag.NArg() == 2 && flag.Args()[1] == "download" {
			DownloadQueue()
		} else if flag.NArg() == 3 && flag.Args()[1] == "download" {
			num, err := strconv.ParseUint(flag.Args()[2], 10, 64)
			if err != nil {
				if *Verbose >= 1 {
					_, _ = fmt.Fprintf(os.Stderr,
						"Expected an integer argument, but got %s",
						flag.Args()[1])
				}
				os.Exit(1)
			}
			DownloadFirstN(num)
		} else if flag.NArg() == 2 && flag.Args()[1] == "list" {
			ListPrompt()
		} else if flag.NArg() == 2 && flag.Args()[1] == "retry" {
			successful := Retry()
			INFO(fmt.Sprintf("Re-added %d URLs to the queue.", successful))
			DownloadQueue()
			os.Exit(0)
		} else if flag.NArg() == 2 && flag.Args()[1] == "count" {
			count := Count()
			if *Verbose == 0 {
				fmt.Println(count)
			} else if count == 1 {
				fmt.Println("Queue contains \033[94m1\033[0m entry.")
			} else {
				fmt.Printf("Queue contains \033[94m%d\033[0m entries.", count)
			}
		} else if flag.NArg() == 2 && (flag.Args()[1] == "dedup" || flag.Args()[1] == "uniq") {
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
		} else {
			_, err := Queue(flag.Args()[1:]...)
			FATAL(err)
		}
		os.Exit(0)
	}

	if flag.NArg() >= 1 && (flag.Args()[0] == "interactive" || flag.Args()[0] == "repl") {
		Interactive()
		os.Exit(0)
	}

	if flag.NArg() >= 1 && flag.Args()[0] == "server" {
		wait := web.StartServer(*Port)
		<-wait
		os.Exit(0)
	}

	if flag.NArg() >= 1 && flag.Args()[0] == "client" {
		client := web.NewGownClient(*Port)
		for _, domain := range flag.Args()[1:] {
			client.RequestDownload(domain)
		}
		os.Exit(0)
	}

	if flag.NArg() >= 1 && flag.Args()[0] == "retry" {
		successful := Retry()
		INFO(fmt.Sprintf("Re-added %d URLs to the queue.", successful))
		DownloadQueue()
		os.Exit(0)
	}

	filenames, err := Queue(flag.Args()...)
	FATAL(err)
	if *Sequential {
		for i, filePath := range filenames {
			fmt.Printf("(%s) ", util.FormatFraction(i+1, flag.NArg()))
			err = DownloadQueueItem(filePath)
			ERROR(err)
		}
	} else {
		wait := sync.WaitGroup{}
		for _, filePath := range filenames {
			wait.Go(func() {
				err = DownloadQueueItem(filePath)
				ERROR(err)
			})
		}
		wait.Wait()
	}

	DEBUG("Done")
}
