package pkg

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	. "gown/pkg/util"

	mapset "github.com/deckarep/golang-set/v3"
)

var supportedVideoURLsFile = filepath.Join(DataDir, "yt-dlp_sites.txt")
var siteSpecificArgsFile = filepath.Join(DataDir, "yt-dlp_args.csv")

const subDirVideos = "yt-dlp"

func DownloadVideo(url string, outputDir string) error {
	outputDir = filepath.Join(outputDir, subDirVideos)
	args := []string{
		//"--write-subs", "--write-auto-subs", "--sub-langs", "en.*",
		//"--sleep-subtitles", "5",
		//"--embed-subs",
		"--embed-thumbnail",
		"--embed-metadata", "--embed-chapters",
		"--write-description",
		"--windows-filenames",
		"--remote-components", "ejs:github",
		"-P", outputDir,
	}

	file, err := os.Open(siteSpecificArgsFile)
	if err == nil {
		reader := csv.NewReader(file)
		records, err := reader.ReadAll()
		if err == nil {
			base := strings.ToLower(UrlStem(UrlRoot(url)))
			for _, r := range records {
				if r[0] == base {
					args = append(args, r[1:]...)
				}
			}
		}
	}

	cmd := exec.Command("yt-dlp")
	cmd.Args = append(cmd.Args, args...)
	cmd.Args = append(cmd.Args, url)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

var rxStem = regexp.MustCompile(`(?:https?//:)?(?:ww[^.]\.)?([^/ :]+)`)

// GenerateVideoList reads the table of supported websites and saves it as a
// list that can be quickly parsed by matchesVideo.
func GenerateVideoList() {
	cmd := exec.Command("yt-dlp", "--list-extractors")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	PANIC(err)

	set := mapset.NewSet[string]()
	scanner := bufio.NewScanner(&out)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		text := scanner.Text()
		matches := rxStem.FindStringSubmatch(text)
		if len(matches) != 2 {
			fmt.Printf("Could not parse domain %s", text)
			continue
		}
		set.Add(strings.ToLower(matches[1]))
	}

	InitialiseDirectories(DataDir)
	f, err := os.OpenFile(supportedVideoURLsFile, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)
	defer CloseFile(f)
	wr := bufio.NewWriter(f)
	for entry := range set.Iter() {
		_, err = wr.WriteString(entry + "\n")
		PANIC(err)
	}
	_ = wr.Flush()
}

func MatchesVideo(url string) bool {
	f, err := os.Open(supportedVideoURLsFile)
	if err != nil {
		fmt.Println("Could not open '" + supportedVideoURLsFile + "'.")
		GenerateVideoList()
		f, err = os.Open(supportedVideoURLsFile)
		if err != nil {
			ERROR("could not create '" + supportedVideoURLsFile + "'.")
			return false
		}
	}
	defer CloseFile(f)
	scanner := bufio.NewScanner(f)
	url = strings.ToLower(UrlStem(UrlRoot(url)))
	for scanner.Scan() {
		if scanner.Text() == url {
			return true
		}
	}
	if scanner.Err() != nil {
		WARN(scanner.Err().Error())
	}
	return false
}
