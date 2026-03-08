# Hotreload – Go Development Hot Reload CLI

## Overview

**hotreload** is a lightweight CLI tool written in Go that automatically rebuilds and restarts a server whenever source code changes are detected. It eliminates the need for developers to manually stop, rebuild, and rerun their applications during development.

The tool watches a project directory, detects file changes, rebuilds the project using a specified build command, and restarts the server using a specified execution command.

This project was implemented as part of a backend engineering assignment to demonstrate system design, process management, filesystem monitoring, and concurrent programming.

---

## Features

* Recursive directory watching
* Automatic rebuild on file changes
* Automatic server restart after successful builds
* Initial build when the tool starts
* Real-time server log streaming
* Debounced filesystem events to avoid rebuild storms
* Proper process group termination (kills child processes)
* Build cancellation when new changes arrive
* Ignores unnecessary directories such as `.git` and `bin`

---

## Architecture

The system is modular and separated into components responsible for specific tasks.

```
Filesystem Watcher
        │
        ▼
     Debouncer
        │
        ▼
       Builder
        │
        ▼
       Runner
        │
        ▼
   Managed Server Process
```

### Components

**Watcher**

* Uses filesystem notifications to detect file changes
* Watches directories recursively
* Automatically begins watching newly created folders

**Debounce**

* Prevents multiple rebuilds triggered by editors generating many filesystem events

**Builder**

* Executes the configured build command
* Cancels in-progress builds when newer file changes arrive
* Returns errors if the build fails

**Runner**

* Manages the lifecycle of the server process
* Stops the previous server before starting a new one
* Uses process groups to terminate child processes

---

## Project Structure

```
hotreload/
│
├── cmd/
│   └── hotreload/
│       └── main.go
│
├── internal/
│   ├── builder/
│   ├── debounce/
│   ├── runner/
│   ├── watcher/
│   └── config/
│
├── myproject/
│       └── cmd/server/
│           └── main.go
│
├── bin/
├── Makefile
└── go.mod
```

---

## Installation

Build the CLI tool:

```
make build
```

This produces the binary:

```
bin/hotreload
```

---

## Usage

Run the hot reload tool using the following command:

```
./bin/hotreload \
  --root ./examples/myproject \
  --build "go build -o ./bin/server ./cmd/server" \
  --exec "./bin/server"
```

### Command Arguments

| Flag      | Description                       |
| --------- | --------------------------------- |
| `--root`  | Project directory to watch        |
| `--build` | Command used to build the project |
| `--exec`  | Command used to run the server    |

---

## Example

Start the hot reload system:

```
make test
```

Then modify the server source code:

```
examples/myproject/cmd/server/main.go
```

Saving the file will automatically trigger:

```
File change detected
Rebuilding project
Build successful
Restarting server
```

---

## Handling Build Failures

If the build fails:

* The error is logged
* The previous server instance continues running
* The system waits for further file changes before attempting another build

---

## Process Management

Each server instance runs in its own **process group**.
When restarting the server:

1. A termination signal is sent to the process group.
2. If the process does not terminate within a timeout, a force kill signal is sent.

This ensures that all child processes are properly terminated.

---

## Ignored Directories

The watcher ignores directories that should not trigger rebuilds:

* `.git`
* `node_modules`
* `bin`
* temporary editor files

This prevents unnecessary rebuilds and infinite rebuild loops.

---

## Makefile Commands

| Command             | Description                           |
| ------------------- | ------------------------------------- |
| `make build`        | Build the hotreload CLI               |
| `make build-server` | Build the example test server         |
| `make run-server`   | Run the example server directly       |
| `make test`         | Run hotreload with the example server |
| `make clean`        | Remove compiled binaries              |

---

## Performance

* Rebuilds typically complete within **1–2 seconds**
* Debounce logic prevents rebuild storms from rapid file events
* Efficient directory watching supports long-running development sessions

---

## Limitations

* Designed primarily for development environments
* Currently optimized for Linux/WSL environments
* Very large repositories may require tuning filesystem watcher limits

---

## Future Improvements

Possible enhancements include:

* crash loop protection
* configurable debounce timing
* cross-platform process management improvements
* file extension filtering (watch only `.go` files)
* colored terminal logs

---

## Author

Ron Andrew J - Backend Engineering Assignment Implementation
