package pkg

import (
	"errors"
	"regexp"
	"strings"
)

const VERSION = "0.5.1"

var ChStatus = make(chan int, 1)

func FmtUrl(url string) string {
	url = strings.TrimSpace(url)
	url = strings.TrimSuffix(url, "/")
	url = regexp.MustCompile("http://").ReplaceAllString(url, "https://")
	return url
}

// enums for URL download handlers.
const (
	Unknown = iota
	FileDownloader
	GalleryDownloader
	VideoDownloader
	MediafireDownloader
	MegaDownloader
	InstagramDownloader
	GoogleDriveDownloader
	Custom
)

var DownloadHandlers = map[string]int{
	"file":      FileDownloader,
	"gallery":   GalleryDownloader,
	"video":     VideoDownloader,
	"mediafire": MediafireDownloader,
	"instagram": InstagramDownloader,
	"gdrive":    GoogleDriveDownloader,
	"custom":    Custom,
}

// handlerStringToEnum translates a user-input string to the "enum" used
// internally.
func handlerStringToEnum(handler string) int {
	handler = strings.ToLower(handler)
	return DownloadHandlers[handler]
}

// downloadUsingDownloader circumvents the traditional delegation function
// download and instead calls the relevant handler directly.
func downloadUsingDownloader(handler int, url string, chStatus chan int) error {
	var err error
	switch handler {
	case GalleryDownloader:
		err = DownloadGallery(url, OutputDir)
	case VideoDownloader:
		err = DownloadVideo(url, OutputDir)
	case MediafireDownloader:
		err = DownloadMediafire(url, OutputDir, chStatus)
	case MegaDownloader:
		err = DownloadMega(url)
	case InstagramDownloader:
		err = DownloadInstagram(url)
	case GoogleDriveDownloader:
		err = DownloadGoogle(url, OutputDir)
	case FileDownloader:
		err = DownloadFile(url, OutputDir)
	case Custom:
		var found bool
		found, err = DownloadUserSpecified(url)
		// Since the user specifically wanted to use the custom handler, we treat the URL not
		// matching as an error.
		if !found && err == nil {
			err = errors.New("no custom handler matched with URL '" + url + "'")
		}
	default:
		err = errors.New("unrecognised handler")
	}
	if err == nil {
		WARN("Finished downloading " + url)
	}
	return err
}

// download delegates the download process to specific programmes based on the URL.
// The status channel is currently unused; nil is acceptable.
func download(url string, chStatus chan int) error {
	WARN("Downloading " + url)
	var err error = nil

	found, err := DownloadUserSpecified(url)
	if !found {
		if strings.Contains(url, "mediafire.com") {
			err = DownloadMediafire(url, OutputDir, chStatus)
		} else if rxGit.MatchString(url) {
			err = DownloadGit(url)
		} else if MatchesGallery(url) {
			err = DownloadGallery(url, OutputDir)
			// Some domains are matched by both because they can contain either images or videos.
			if err != nil && MatchesVideo(url) {
				err = DownloadVideo(url, OutputDir)
			}
		} else if MatchesVideo(url) {
			err = DownloadVideo(url, OutputDir)
		} else if MatchesMegaURL(url) {
			err = DownloadMega(url)
		} else if strings.Contains(url, "instagram.com") {
			err = DownloadInstagram(url)
		} else if MatchesGoogleDrive(url) {
			err = DownloadGoogle(url, OutputDir)
		} else {
			// Fallback
			err = DownloadFile(url, OutputDir)
		}
	}
	if err == nil {
		WARN("Finished downloading " + url)
	}
	return err
}

// Download starts the download process, and adds the URL to the queue
// if the download could not complete for any reason.
func Download(url string, chStatus chan int) error {
	var err error = nil
	if *Using != "" {
		handler := handlerStringToEnum(*Using)
		err = downloadUsingDownloader(handler, url, chStatus)
	} else {
		err = download(url, chStatus)
	}

	if err != nil {
		ERROR("Unsupported URL:\n\t" + url + "\n")
		// If nothing else worked, add the URL to a queue file.
		_, err = Queue(url)
	}
	return err
}

// DownloadFromQueue starts the download process, but does not add the URL
// to the queue on failure (the intention being that it got the link from the
// queue in the first place).
func DownloadFromQueue(url string, chStatus chan int) error {
	return download(url, chStatus)
}
