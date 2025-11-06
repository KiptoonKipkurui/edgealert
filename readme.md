# EdgeAlert

**EdgeAlert** is a lightweight Go project demonstrating idiomatic Go package design, structured concurrency, error handling, and testing.
It monitors a directory for new or modified files, processes images, and logs alerts based on simple rules like image size.

This project was created as a learning skeleton to **apply the 10× Commandments of Highly Effective Go** from [JetBrains Blog](https://blog.jetbrains.com/go/2025/10/16/the-10x-commandments-of-highly-effective-go/).

---

## Table of Contents

* [Features](#features)
* [Installation](#installation)
* [Usage](#usage)
* [Directory Structure](#directory-structure)
* [Processor Rules](#processor-rules)
* [How the Project Applies the 10× Go Commandments](#how-the-project-applies-the-10x-go-commandments)
* [Testing](#testing)

---

## Features

* Monitors a directory for changes using `fsnotify`
* Processes image files (`PNG`, `JPEG`, `GIF`)
* Generates alerts for:

  * Very large images (`width * height > 10_000_000`)
  * Very small images (`width < 50` or `height < 50`)
* Structured logging with Go 1.21 `slog`
* Configurable watch directory, worker pool, and poll interval
* Concurrency-safe worker pool for processing events
* Unit and integration tests included

---

## Installation

1. Install [Go 1.21+](https://golang.org/dl/)
2. Clone the repository:

```bash
git clone https://github.com/yourusername/edgealert.git
cd edgealert
```

3. Create a watch directory:

```bash
mkdir watchdir
```

---

## Usage

Run EdgeAlert directly with `go run`:

```bash
go run ./cmd/edgealert -dir ./watchdir -v
```

* `-dir` → directory to watch (`./watchdir` by default)
* `-v` → verbose logging

While it’s running, add files to the watch directory:

```bash
cp sample.png watchdir/
```

You should see alerts printed in the terminal if the file meets the processor rules.

---

## Directory Structure

```
edgealert/
├── go.mod
├── README.md
├── cmd/
│   └── edgealert/
│       └── main.go          # CLI entry point
└── edgealert/
    ├── config.go             # Configuration defaults & helpers
    ├── errors.go             # Sentinel errors
    ├── processor.go          # File processing & alert generation
    ├── processor_test.go     # Unit tests for processor
    ├── run.go                # Orchestrates watcher + worker pool
    ├── integration_test.go   # End-to-end tests
    └── watcher.go            # Filesystem watcher logic
```

---

## Processor Rules

EdgeAlert currently uses simple rules to decide whether to generate an alert:

| Rule               | Trigger                                       |
| ------------------ | --------------------------------------------- |
| `large_image`      | width × height > 10,000,000                   |
| `thumbnail`        | width < 50 or height < 50                     |
| unsupported format | logs warning (ignored in future improvements) |

You can extend these rules easily in `processor.go`.

---

## How the Project Applies the 10× Go Commandments

| Commandment                         | How EdgeAlert Implements It                                                                                                |
| ----------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| **1. Write packages, not programs** | Core logic lives in `edgealert/` package; `cmd/edgealert` only contains CLI bootstrap.                                     |
| **2. Test everything**              | Unit tests (`processor_test.go`) and integration tests (`integration_test.go`) cover processing and watcher functionality. |
| **3. Write code for reading**       | Clear, short functions with descriptive names (`Processor.Process`, `Watcher.Watch`, `Run`).                               |
| **4. Be safe by default**           | Config defaults provided via `NewConfig()`, worker pool handles concurrency safely.                                        |
| **5. Wrap errors**                  | All errors are wrapped using `fmt.Errorf("%w")`, preserving context.                                                       |
| **6. Avoid global state**           | Config and logger instances are passed explicitly; no globals are used.                                                    |
| **7. Use concurrency sparingly**    | Worker pool size is configurable; `errgroup` ensures structured concurrency.                                               |
| **8. Decouple from environment**    | Code is independent of CLI; `edgealert.Run` can be called from any environment.                                            |
| **9. Design for errors**            | Errors in processing do not stop the watcher; they are logged and skipped.                                                 |
| **10. Log only actionable info**    | Only errors or meaningful alerts are logged; verbose mode prints debug info.                                               |

---

## Testing

Run all tests with:

```bash
go test ./edgealert/...
```

* Unit tests verify processor rules
* Integration tests verify watcher + processor end-to-end

---

## Notes / Future Improvements

* Ignore partially-written files to avoid `image: unknown format` errors
* Support additional image formats (e.g., WEBP, BMP) via extra decoders
* Add more alert rules (e.g., darkness check, color histogram)
* Optionally persist alerts to JSON or a database

---

**EdgeAlert** is a learning project — a compact, structured, idiomatic Go example demonstrating the 10× Go principles in practice.
