# Gown

Universal downloader that can be executed as a CLI application, a GRPC server,
or as a set of worker nodes interfacing with a message queue.
Downloads can be added to a queue for later download.
Supports multiple URLs at once. Optionally concurrent.

For most websites, the process is delegated to specialised programmes
which will need to be installed.

Worker node functionality is a work-in-progress.

#### Related programmes:
[Tiara](https://github.com/lfknudsen/tiara): Cross-platform frontend\
[Convoy](https://github.com/lfknudsen/convoy): Message queue

## Dependencies
To build, only `Go` is required to be installed.

The following dependencies are only required if you wish to download from the
websites they support. You will need the executables/scripts to be on your PATH:

Cloning Git repositories requires `git`.\
Downloading from Reddit (and other gallery websites) requires `gallery-dl`.\
Downloading from YouTube (and other video websites) requires `yt-dlp`.\
Downloading from Mega requires `megatools`.\
Downloading from Instagram requires `instaloader`\
Downloading from Google Drive requires `gdown`

## Build

The project can build several separate executables, though all functionality can
be reached with the main `gown`, located in `cmd\gown`:

```
go build -C cmd/gown [-o <output directory or file>]
```

To build the other utilities:
```
go build -C cmd/queue [-o <output directory or file>]
go build -C cmd/gown-srv [-o <output directory or file>]
go build -C cmd/gown-client [-o <output directory or file>]
go build -C cmd/worker [-o <output directory or file>]
```

A Makefile exists to ease the build process. Some of the recipes (including `all`)
rely on my "[install](https://github.com/lfknudsen/install)" programme.

```
make
```

## Usage

In practice, I recommend you use `gown` for standalone, non-server use.\
The same applies to `queue`, a subset of `gown` which exists for the sake of usability.

The server is most easily started with `gown-srv`.\
`gown-client` is a CLI client which interacts with `gown-srv`.\
`worker` is a back-end client and server which only interacts with the [Convoy](https://github.com/lfknudsen/convoy) message queue.

```
gown [OPTIONS] <URLs...>
            Downloads the given URL(s).

gown [OPTIONS] queue <URLs...>
queue [OPTIONS] <URLs...>
            Saves the URL(s) to timestamped files in the 'gown/queue' directory.

gown queue download [<number>]
queue download [<number>]
            Downloads the files in the queue. If <number> is included, will
            download the first <number> of entries in the queue.

gown queue list
queue list
            Opens an interactive list of the current queue entries, letting you
            download or delete individual ones.

gown retry
gown queue retry
queue retry
            Adds any previously-failed downloads to the queue,
            then downloads the files in the queue.

gown queue dedup
gown queue uniq
queue dedup
queue uniq
            Removes duplicate entries from the queue.

gown queue count
queue count
            Prints the number of entries in the queue.

gown [OPTIONS] interactive, gown [OPTIONS] repl
gown-srv [OPTIONS]
            Launches an interactive shell which allows you to repeatedly
            input and download/queue URLs.
            Exit by entering (without quotiation marks) "exit" or "quit".

gown [OPTIONS] server
gown-srv [OPTIONS]
            Launches a GRPC server which will allow clients to request it to
            perform download of URLs.

gown [OPTIONS] client <URL(s)...>
gown-client [OPTIONS] <URL(s)...>
            Requests a GRPC server to download the given URL(s).

Options:
-h, --help                    Print help message and exit.

-o, --overwrite               If a file with the name already exists, delete it. If this is
                              false, the new file will be given a unique name instead.
                              Default: false.

-g, --generate-lists          Generates/re-generates the lists which contain the gallery
                              and video websites supported for download. If your version
                              of `gallery-dl` or `yt-dlp` is newer than when you last
                              used this programme to download something using one of those,
                              include this argument to update the lists, so that this
                              programme can correctly delegate URLs to those services.
                              Default: false.

-c, --concurrent              Perform downloads concurrently. Overrides --sequential.
-s, --sequential              Perform downloads sequentially (this is the default behaviour).

-v, --verbose <integer>       Verbosity level. Higher = more info is printed to console.
                              0 is silent. Default: 1.

-r, --retries <integer>       The number of retries to attempt when downloading through
                              gallery-dl. Less than 0 = infinite. Default: 5.

-p, --port <integer>          The port to connect/listen to when in client or server mode.
                              Default: 8080

-u, --using <string>          Use the download handler specified rather than delegating
                              automatically based on URL. Accepted options are:
                              "gallery", "video", "mediafire", "mega", "gdrive", "file", "custom".
```

## Supported websites

GitLab.com, GitHub.com, any website that ends in .git\
Mediafire.com\
Reddit, and anything else supported by `gallery-dl`\
YouTube, and anything else supported by `yt-dlp`\
Mega.nz\
Instagram.com (individual posts)\
Google Drive

#### Custom downloader

It is possible to "plug in" a custom command-line download utility for a particular domain.
These plugins will be checked before any of the built-in supported handlers, so that you have
the option of overriding them if you wish.\
To add plugins, create a file in your `gown/data` directory named `plugins.toml`,
or edit if it you already have it.\
To add a custom download handler to this file, create a new TOML object with a non-empty name.\
When searching for a suitable custom downloader, the programme will check if the given URL
(minus http, www, etc.) starts with any of the strings in `urls`.\
If not, it will check if any of the regular expressions in `regex` match.\
If it matches, it will execute the programme in `exec` with the arguments in `arguments`.\
The final argument to the programme will be the URL. If `prefix` exists, this will be prepended
to the URL.\
`dir` is the name of the directory where the command will be executed; this will be a subdirectory
of the Gown downloads folder.\
`extractor` is a regular expression with a capturing group. Instead of passing the full URL to the
executable, only whatever is matched by the (first) capturing group will be passed on. If the field
is missing, the full URL will be passed on.\
You can omit any unneccessary fields.

```
[<Handler name>]
urls = [<list of supported URL prefixes>]
regex = [<list of regular expressions>]
exec = "<executable>"
arguments = [<list of arguments>]
prefix = "<text to be prepended to the URL when executing the command>"
dir = "<Name of the directory to execute the command in. Will be created if it doesn't exist.>"
extractor = "<regex used to extract the part of the URL to use>"
```
