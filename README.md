# linreg

[![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Windows exe](https://img.shields.io/badge/Windows-exe-blue.svg)](../../releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

> Ordinary least squares linear regression with slope, intercept and R-squared.

Part of [**StatLab**](https://github.com/Sakibpedia/stat-lab) — twenty standalone statistical
analysis tools for Windows, each shipped as a native executable with no runtime dependencies.
Author: **S M Nazmuz Sakib** · sakibpedia@gmail.com

## Detailed use cases

1. **Trend estimation** — quantify how a KPI changes per unit of time.
2. **Calibration** — map instrument readings to known reference values.
3. **Teaching regression** — inspect the formulas without a statistics package.

## Download and run (Windows)

Download `linreg.exe` from the [Releases](../../releases) page, then:

```powershell
Get-Content data.csv | .\linreg.exe
# or
.\linreg.exe -f data.csv
```

The executable is a native Windows binary — no Python, no installer, no DLLs.

## Build from source

```bash
go test ./...
go build -o linreg.exe .
```

## Example output

```text
{
  "slope": 2,
  "intercept": 1,
  "r_squared": 1
}
```

## Input format

CSV with `x,y` columns. Header rows are skipped.

## Visual preview

![linreg preview](docs/preview.png)

## Testing

`main_test.go` covers the core algorithm with deterministic cases. Run `go test ./...`.

## License and contact

MIT © S M Nazmuz Sakib (2026). Questions: sakibpedia@gmail.com.
