package pkg

import (
	"os"
	"path/filepath"
)

// envGownDir is the environment variable whose variable determines the path to the Gown directory.
const envGownDir = "GOWN_DIR"
const gownDirName = "gown"
const outputDirName = "downloads"
const dataDirName = "data"
const queueDirName = "queue"
const failedDirName = "failed"

/*
determineGownDir returns the path to the Gown directory.

If the envGownDir environment variable has not been set, this will be a
subdirectory to the current executable.
*/
func determineGownDir() string {
	gownDir, found := os.LookupEnv(envGownDir)
	if !found {
		INFO("GOWN_DIR environment variable not found.")
		ex, err := os.Executable()
		FATAL(err)
		ExecutableDir := filepath.Dir(ex)
		gownDir = filepath.Join(ExecutableDir, gownDirName)
	}
	INFO("Gown dir is " + gownDir)
	return gownDir
}

// GownDirectory is the parent directory to various directories which Gown uses internally to
// manage its queue and save downloads, etc.
var GownDirectory = determineGownDir()

// OutputDir is the path to the directory where files are downloaded to. Generally, individual
// downloaders will download to a subdirectory of this.
var OutputDir = filepath.Join(GownDirectory, outputDirName)

// DataDir is the path to the directory where various assorted config files are stored.
var DataDir = filepath.Join(GownDirectory, dataDirName)

// QueueDir is the path to the directory where queue entries are stored.
var QueueDir = filepath.Join(GownDirectory, queueDirName)

// FailedDir is the path to the directory where failed downloads are stored.
var FailedDir = filepath.Join(GownDirectory, failedDirName)

// InitialiseDirectories ensures that the given directory or directories exist by
// creating them if they do not.
func InitialiseDirectories(dir ...string) {
	for _, d := range dir {
		INFO("Ensuring that " + d + " exists.")
		err := os.MkdirAll(d, os.ModeDir)
		FATAL(err)
	}
}

// SetupDirs creates the major subdirectories needed. Individual handlers
// may initialise and use their own if they so wish, but they can rely on
// e.g. OutputDir existing.
func SetupDirs() {
	InitialiseDirectories(OutputDir, QueueDir, DataDir, DirMega, RepoDir, FailedDir)
}
