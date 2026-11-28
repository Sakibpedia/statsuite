# StatSuite — Descriptive Analytics Studio

[![Windows app](https://img.shields.io/badge/Windows-desktop%20app-blue.svg)](../../releases)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

> A complete descriptive analytics workspace: distributions, quartiles, entropy and time-series smoothing in one dashboard.

A **complete desktop application** from the StatLab family. It merges 5 analysis
workflows into one local browser dashboard: choose a module, paste or upload data, run the
analysis, and open a printable HTML report. Everything runs on your machine — no cloud,
no account, no internet connection required.

**Author:** S M Nazmuz Sakib · **Email:** sakibpedia@gmail.com

## Use cases

1. **Weekly data audit** — load a metric column and review centre, spread, outliers and shape in one screen.
2. **Operations monitoring** — paste a day of latency values, see the histogram and moving average, then open a printable report.
3. **Quality control** — use IQR outlier counts to flag unusual batches before investigation.
4. **Teaching** — demonstrate entropy and trend concepts with built-in sample data.

## Download and run

1. Download `statsuite.exe` from the [Releases](../../releases) page.
2. Double-click it. A terminal window prints the dashboard address.
3. Open **http://127.0.0.1:8765** in your browser (or run `statsuite.exe -open` to launch it automatically).
4. Pick a module, paste data into the input box, press **Run analysis**, then **Open report**.

The app is a native Windows executable with an embedded web interface — no Python, no
installer, no external DLLs.

## Included modules

| `summary` | Descriptive summary — Count, mean, median, variance, stddev, range |
| `quartiles` | Quartiles and outliers — Q1, median, Q3, IQR and 1.5xIQR outliers |
| `histogram` | Histogram — Ten-bin ASCII frequency distribution |
| `entropy` | Categorical entropy — Shannon entropy in bits for label lists |
| `timeseries` | Time-series smoother — Moving average and linear trend slope |

## Sample data

Each module ships with sample data that loads automatically when selected, so the
application is usable immediately after download.

## Screenshot

![StatSuite — Descriptive Analytics Studio dashboard](docs/preview.png)

## Demo

[StatLab demo video](docs/demo.mp4)

## Build from source

```bash
go test ./...
go build -o statsuite.exe .
```

## Testing

`main_test.go` verifies every bundled module end to end through the JSON API, plus core
statistical functions. Run `go test ./...`.

## License and contact

MIT © S M Nazmuz Sakib (2026) · sakibpedia@gmail.com

