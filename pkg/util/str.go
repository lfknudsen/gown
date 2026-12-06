package util

import (
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// UrlStem returns the base URL name without its extension.
// Unlike standard-library functions, the extension is here determined by the *first*
// period rather than the last.
func UrlStem(s string) string {
	base := path.Base(s)
	extIdx := strings.IndexRune(base, '.')
	if extIdx == -1 {
		return base
	}
	return base[:extIdx]
}

// FileStem returns the base name without its extension
func FileStem(s string) string {
	dot := strings.LastIndexByte(s, '.')
	if dot == -1 {
		dot = len(s)
	}
	return s[strings.LastIndexByte(s, filepath.Separator)+1 : dot]
}

// Ext returns the extension of the given filename. This functions differently from `filepath.Ext`,
// in that this function considers the extension to begin at the first `.` rather than the last.
// If the input string does not contain an extension, this returns the empty string.
func Ext(s string) string {
	dot := strings.IndexRune(s, '.')
	if dot == -1 {
		return ""
	}
	return s[dot:]
}

// UrlRoot throws away any "http[s]", "www", etc., as well as everything after
// the first / (inclusive).
// So "https://www.duckduckgo.com/search?" would become "duckduckgo.com"
func UrlRoot(s string) string {
	return regexp.MustCompile(`(?:https?://)?(?:ww[w\d]*\.)?([^/]+).*`).FindStringSubmatch(s)[1]
}

// TimeStamp returns the current UTC time in a format suitable for a filename.
func TimeStamp() string {
	out := time.Now().UTC().Format(time.RFC3339)
	return strings.Replace(out, ":", "_", -1)
}

// FormatFractionU formats a fraction of two unsigned integers by padding the numerator with
// spaces so that it has the same number of characters as the denominator.
func FormatFractionU(left, right uint64) string {
	l := strconv.FormatUint(left, 10)
	r := strconv.FormatUint(right, 10)
	difference := len(r) - len(l)
	prefix := strings.Repeat(" ", difference)
	return prefix + l + "/" + r
}

// FormatFractionL formats a fraction of two signed integers by padding the numerator with
// spaces so that it has the same number of characters as the denominator.
func FormatFractionL(left, right int64) string {
	l := strconv.FormatInt(left, 10)
	r := strconv.FormatInt(right, 10)
	difference := len(r) - len(l)
	prefix := strings.Repeat(" ", difference)
	return prefix + l + "/" + r
}

// FormatFraction formats a fraction of two signed integers by padding the numerator with
// spaces so that it has the same number of characters as the denominator.
func FormatFraction(left, right int) string {
	return FormatFractionL(int64(left), int64(right))
}
