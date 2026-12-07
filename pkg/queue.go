package pkg

import (
	"crypto/md5"
	"errors"
	"fmt"
	netUrl "net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	. "gown/pkg/util"

	"github.com/hymkor/trash-go"
	"github.com/manifoldco/promptui"
)

func isUrl(potentialUrl string) bool {
	if !strings.HasPrefix(potentialUrl, "http://") && 
	!strings.HasPrefix(potentialUrl, "https://") {
		potentialUrl = "https://" + potentialUrl
	}
    u, err := netUrl.Parse(potentialUrl)
    return err == nil && u.Scheme != "" && u.Host != ""	
}
/* Queue adds the given new URL(s) to the queue. */
func Queue(urls ...string) ([]string, error) {
	// Sanity check all input URLs.
	nonsaneUrls := make([]string, 0, len(urls))
	for _, url := range urls {
		if !isUrl(url) {
			nonsaneUrls = append(nonsaneUrls, url)
		}
	}
	if len(nonsaneUrls) == 1 {
		return nil, fmt.Errorf("Not a URL: %s", nonsaneUrls[0])
	} else if len(nonsaneUrls) > 1 {
		fmtList := strings.Join(nonsaneUrls, ",\n\t")
		return nil, fmt.Errorf("Not valid URLs:\n\t%s", fmtList)
	}
	filenames := make([]string, 0, len(urls))
	for _, url := range urls {
		filename := filepath.Join(QueueDir, compileFilename(url))
		f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return filenames, err
		}
		_, err = f.WriteString(url + "\n")
		CloseFile(f)
		if err != nil {
			return filenames, err
		}
		filenames = append(filenames, filename)
		WARN(fmt.Sprintf("Added to queue: %s", url))
	}
	return filenames, nil
}

/*
compileFilename assembles a suitable filename for the given URL.

The output will have the form "<timestamp>-<hash of URL>.txt"
*/
func compileFilename(url string) string {
	hasher := md5.New()
	hasher.Write([]byte(url))
	hashOfURL := hasher.Sum(nil)
	filename := fmt.Sprintf("%s-%x", TimeStamp(), hashOfURL)
	return filename + ".txt"
}

/* GetFirst returns the URL of the first entry in the queue. */
func GetFirst() (string, error) {
	entries, err := os.ReadDir(QueueDir)
	if err != nil {
		return "", err
	}
	if len(entries) == 0 {
		return "", errors.New("queue is empty")
	}
	data, err := os.ReadFile(entries[0].Name())
	return string(data), err
}

// getQueueItem opens the file with the given filename (not path!) in the queue directory,
// and returns its contents as a string.
func getQueueItem(filename string) (string, error) {
	filename = filepath.Join(QueueDir, filename)
	data, err := os.ReadFile(filename)
	return string(data), err
}

/* DownloadQueue downloads each entry in the queue. */
func DownloadQueue() {
	entries, err := os.ReadDir(QueueDir)
	FATAL(err)
	if len(entries) == 0 {
		return
	}
	for err == nil && len(entries) > 0 {
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				ERROR(err)
				continue
			}
			if !info.Mode().IsRegular() {
				continue
			}
			filePath := filepath.Join(QueueDir, entry.Name())
			err = DownloadQueueItem(filePath)
			ERROR(err)
		}
		entries, err = os.ReadDir(QueueDir)
	}
}

/*
DownloadQueueItem downloads the queue entry with the given filename.
If successful, the queue entry will be removed from the queue.
Otherwise, it will be moved to the list of failed downloads.
*/
func DownloadQueueItem(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	url := strings.TrimSpace(string(data))
	err = DownloadFromQueue(url, nil)
	if err == nil {
		_ = trash.Throw(filePath)
	} else {
		dst := filepath.Base(filePath)
		dst = filepath.Join(FailedDir, dst)
		err = os.Rename(filePath, dst)
	}
	return err
}

/* DownloadFirstN downloads the first n queue entries. */
func DownloadFirstN(n uint64) {
	entries, err := os.ReadDir(QueueDir)
	FATAL(err)
	if len(entries) == 0 {
		return
	}
	chStatus := make(chan int)
	var i uint64 = 0
	var maximum = uint64(len(entries))
	if maximum > n {
		maximum = n
	}
	for ; i < maximum; i++ {
		fmt.Printf("%s: ", FormatFractionU(i+1, maximum))
		info, err := entries[i].Info()
		if err != nil {
			ERROR(err)
			continue
		}
		if !info.Mode().IsRegular() {
			continue
		}
		filePath := filepath.Join(QueueDir, entries[i].Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			ERROR(err)
			continue
		}
		url := strings.TrimSpace(string(data))
		err = DownloadFromQueue(url, chStatus)
		if err == nil {
			_ = trash.Throw(filePath)
		}
		ERROR(err)
	}
}

/*
ListQueue prints each URL in the queue to standard output.
*/
func ListQueue() {
	entries, err := os.ReadDir(QueueDir)
	FATAL(err)
	if len(entries) == 0 {
		fmt.Println("Queue is empty")
		return
	}
	for _, entry := range entries {
		data, err := getQueueItem(entry.Name())
		if err != nil {
			ERROR(err)
			continue
		}
		url := strings.TrimSpace(string(data))
		fmt.Println(url)
	}
}

/*
ListPrompt opens an interactive list of the queue. The user can download or
delete individual entries.

Each entry will be shown as "<URL>   <Page title>"
*/
func ListPrompt() {
	var err error
	entries, err := os.ReadDir(QueueDir)
	FATAL(err)
	if len(entries) == 0 {
		fmt.Println("Queue is empty.")
		return
	}
	elements := make([]string, 0, len(entries))
	maxLength := 0
	// Build array of the URLs contained within the queue files.
	for _, entry := range entries {
		data, err := getQueueItem(entry.Name())
		if err != nil {
			// Couldn't find/read a file with the given name.
			ERROR(err)
			continue
		}
		url := strings.TrimSpace(string(data))
		if maxLength < len(url) {
			maxLength = len(url)
		}
		elements = append(elements, url)
	}
	if *PrintTitle {
		// Padding
		maxLength += 3
		// Concatenate each URL with its page title
		for i := range elements {
			// If the URL contains a filename, it possibly won't have an HTML page,
			// but also, you'll already be able to tell what the URL points to.
			title := ""
			if strings.ContainsRune(elements[i], '.') {
				title = path.Base(elements[i])
			} else {
				title, err = query(elements[i], "title")
				if err != nil {
					continue
				}
			}
			elements[i] = elements[i] + strings.Repeat(" ", maxLength-len(elements[i])) + title
		}
	}

	promptAction := promptui.Select{
		Label:     "Select action",
		Items:     []string{"Download", "Delete", "Cancel"},
		IsVimMode: false,
	}

	var entryIndex int = 0
	var actionIndex int = -1
	scrollPosition := 0
	for {
		if len(elements) == 0 {
			fmt.Println("Queue is empty.")
			return
		}
		promptList := promptui.Select{
			Label:     "Select queue element",
			Items:     elements,
			IsVimMode: false,
			Size:      10,
		}
		entryIndex, _, err = promptList.RunCursorAt(entryIndex, scrollPosition)
		if err != nil {
			return
		}
		scrollPosition = promptList.ScrollPosition()
		actionIndex, _, err = promptAction.Run()
		if actionIndex >= 0 {
			switch actionIndex {
			case 0:
				err = DownloadFromQueue(elements[entryIndex], ChStatus)
				if err == nil {
					elements = slices.Delete(elements, entryIndex, entryIndex+1)
					_ = trash.Throw(filepath.Join(QueueDir, entries[entryIndex].Name()))
					if entryIndex >= len(elements) {
						entryIndex = len(elements) - 1
					}
				}
			case 1:
				elements = slices.Delete(elements, entryIndex, entryIndex+1)
				_ = trash.Throw(filepath.Join(QueueDir, entries[entryIndex].Name()))
				if entryIndex >= len(elements) {
					entryIndex = len(elements) - 1
				}
			}
		}
		if err != nil {
			break
		}
	}
}

/*
Retry re-adds all previously-failed downloads to the queue.

Returns the number of URLs successfully re-added.
*/
func Retry() int {
	files, err := os.ReadDir(FailedDir)
	FATAL(err)
	successful := 0
	for _, entry := range files {
		from := filepath.Join(FailedDir, entry.Name())
		to := filepath.Join(QueueDir, entry.Name())
		err = os.Rename(from, to)
		WARN(err)
		if err == nil {
			successful++
		}
	}
	return successful
}

// Dedup removes duplicate URLs from the queue.
func Dedup() (removed int) {
	type Entry struct {
		URL      string
		filename string
	}

	entries, err := os.ReadDir(FailedDir)
	FATAL(err)
	URLs := make([]Entry, 0, len(entries))
	removed = 0
	for i := range entries {
		filename := filepath.Join(FailedDir, entries[i].Name())
		content, err := os.ReadFile(filename)
		if err != nil {
			WARN(err)
		} else {
			URL := string(content)
			found := slices.ContainsFunc(URLs, func(e Entry) bool { return e.URL == URL })
			if found {
				err = trash.Throw(filename)
				if err != nil {
					removed++
				}
			} else {
				URLs = append(URLs, Entry{URL: URL, filename: filename})
			}
		}
	}
	return removed
}

// Count returns the number of queue entries.
func Count() int {
	entries, err := os.ReadDir(QueueDir)
	FATAL(err)
	return len(entries)
}

// FailedCount returns the number of failed downloads.
func FailedCount() int {
	entries, err := os.ReadDir(FailedDir)
	FATAL(err)
	return len(entries)
}

func UniqueFailedCount() int {
	entries, err := os.ReadDir(FailedDir)
	FATAL(err)
	failed := make([]string, len(entries))
	for i := range entries {
		content, err := os.ReadFile(filepath.Join(FailedDir, entries[i].Name()))
		WARN(err)
		if err == nil {
			failed[i] = string(content)
		}
	}
	slices.Sort(failed)
	failed = slices.Compact(failed)
	return len(failed)
}
