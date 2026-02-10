# lncho Logger

`lncho` or `log_e cho` is a **simple, lightweight singleton logger for Go**, with support for **log levels**, **ANSI-colored output**, and convenient shortcut methods for each level.

---

## Installation

```bash
go get github.com/mr-lasoma/lncho
```

---

## Features

* **Singleton logger**: single global instance.
* **Log levels**: `Debug`, `Info`, `Warn`, `Error`, `Fatal`.
* Supports **variadic formatting** (`Log`, `Logf`, `Logln`).
* **ANSI color support** for terminals.
* Shortcut methods for each level: `Info()`, `Errorf()`, `Debugln()`, etc.

---

## Basic Usage

```go
package main

import (
    "github.com/your-username/lncho"
)

func main() {
    log := lncho.GetInstance()

    log.Info("Informational message")
    log.Debugf("Variable value: %d", 42)
    log.Warnln("Warning!")
    log.Error("Critical error!")
}
```

Output (without colors):

```
(2026-02-10 15:04:05) [INFO]: Informational message
(2026-02-10 15:04:05) [DEBUG]: Variable value: 42
(2026-02-10 15:04:05) [WARN]: Warning!
(2026-02-10 15:04:05) [ERROR]: Critical error!
```

---

## ANSI Colored Logs

```go
package main

import (
    "github.com/your-username/lncho"
)

func main() {
    log := lncho.GetInstance()

    log.InfoANSI("Colored message",)
    log.ErrorANSI("%s", "Something went wrong",)
}
```

Output on ANSI terminals:

* Green on black for `(2026-02-10 15:04:05) [INFO]: Colored message`
* Red on black for `(2026-02-10 15:04:05) [ERROR]: Something went wrong`

---

## Configuration

You can currently configure the logger using the following methods:

* `TimeStamp(bool)` → enable or disable timestamps in log messages.
* `Level(lncho.Level)` → set the minimum log level to display.
* `Output(io.Writer)` → set the log output destination (e.g., `os.Stdout` or a file).

---

## Note

If you are not using a true terminal, some terminals or output viewers may reset the foreground color when a background color is applied, causing colors to display incorrectly.