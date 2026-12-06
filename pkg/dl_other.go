package pkg

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

const PluginFilename = "plugins.toml"

var PluginFilePath = filepath.Join(DataDir, PluginFilename)

var PluginDownloader, _ = loadPlugins()

type CustomHandler struct {
	SupportedUrls []string `toml:"urls"`
	Regex         []string `toml:"regex"`
	Exec          string   `toml:"exec"`
	Arguments     []string `toml:"arguments"`
	UrlPrefix     string   `toml:"url_prefix"`
	Dir           string   `toml:"dir"`
	Extractor     string   `toml:"extractor"`
}

type Plugins struct {
	Plugins map[string]CustomHandler `toml:"plugins"`
}

func newPlugins() Plugins {
	return Plugins{
		Plugins: map[string]CustomHandler{
			"instagram": {
				SupportedUrls: []string{"instagram.com/p/"},
				Exec:          "instaloader",
				UrlPrefix:     "-",
				Dir:           "instagram",
				Extractor:     "instagram.com/p/([^/]+)",
			},
		},
	}
}

func loadPlugins() (Plugins, error) {
	_ = os.MkdirAll(DataDir, 0644)
	content, err := os.ReadFile(PluginFilePath)
	if err != nil {
		plugins := newPlugins()
		buffer, err2 := toml.Marshal(plugins.Plugins)
		if err2 == nil {
			os.WriteFile(PluginFilePath, buffer, 0644)
		} else {
			ERROR(err2)
		}
		return plugins, err
	}
	handlers := Plugins{}
	err = toml.Unmarshal(content, &handlers)
	return handlers, err
}

var rxPrefixedUrl = regexp.MustCompile(`(?:https?://)?(?:ww.[.])?(.+)`)

// findHandler looks for a handler which supports the given URL, returning the Plugins.Plugins map key.
//
// If no fitting handler was found, returns the empty string.
func (pl *Plugins) findHandler(url string) (handlerKey string) {
	// Remove the leading 'http...' stuff from the URL since this is optional.
	match := rxPrefixedUrl.FindStringSubmatch(url)
	if len(match) <= 1 {
		return ""
	}
	withoutPrefix := match[1]
	for handlerKey, plugin := range pl.Plugins {
		for _, supportedUrl := range plugin.SupportedUrls {
			if supportedUrl != "" && strings.HasPrefix(withoutPrefix, supportedUrl) {
				return handlerKey
			}
		}
		for _, regex := range plugin.Regex {
			rx, err := regexp.Compile(regex)
			ERROR(err)
			if err == nil {
				if regex != "" && rx.MatchString(withoutPrefix) {
					return handlerKey
				}
			}
		}
	}
	return ""
}

func (pl *Plugins) matches(url string) bool {
	return pl.findHandler(url) != ""
}

// downloadWith attempts to download the given url using the given handler.
func (pl *Plugins) downloadWith(url string, handlerKey string) error {
	if handlerKey == "" {
		return errors.New("custom download handler key cannot be empty")
	}
	handler, found := pl.Plugins[handlerKey]
	if !found {
		return fmt.Errorf("no such handler as '%s'", handlerKey)
	}
	cmd := exec.Command(handler.Exec)
	dir := filepath.Join(OutputDir, handler.Dir)
	_ = os.MkdirAll(dir, 0644)
	cmd.Dir = dir
	cmd.Args = append(cmd.Args, handler.Arguments...)
	if handler.Extractor != "" {
		rx, err := regexp.Compile(handler.Extractor)
		if err != nil {
			return err
		}
		match := rx.FindStringSubmatch(url)
		if len(match) < 2 {
			return fmt.Errorf("The extractor regexp '%s' could not find a submatch when applied to '%s'.",
				handler.Extractor, url)
		}
		url = match[1]
	}
	cmd.Args = append(cmd.Args, handler.UrlPrefix+url)
	return cmd.Run()
}

/*
download attemps to download the given url using a custom plugin download handler.
This function combines both the matching and downloading functionality that is otherwise done in
separate steps in the built-in downloaders. This is for the sake of performance.

If a handler accepting the url was found, `matches` will return true.
If an error occurred, `err` will return true.

Thus, if the download successfully finished, this function returns (true, nil).

If you wish to separate them, use findHandler and downloadWith.
*/
func (pl *Plugins) download(url string) (matches bool, err error) {
	handlerKey := pl.findHandler(url)
	if handlerKey == "" {
		return false, nil
	}
	return true, pl.downloadWith(url, handlerKey)
}
