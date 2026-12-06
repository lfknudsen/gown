package util

import (
	"io"
	"os"
)

// CloseFile closes the file if not nil and ignores any errors. Convenience function that
// can be deferred.
func CloseFile(f *os.File) {
	if f != nil {
		_ = f.Close()
	}
}

// CloseReadCloser closes the ReadCloser if not nil and ignores any errors. Convenience function
// that can be deferred.
func CloseReadCloser(body io.ReadCloser) {
	if body != nil {
		_ = body.Close()
	}
}
