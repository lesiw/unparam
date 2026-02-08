# lesiw.io/unparam

An analysis.Analyzer wrapper for [mvdan.cc/unparam](https://mvdan.cc/unparam) that reports unused function parameters.

## Overview

This package provides an `analysis.Analyzer` that integrates the `unparam` tool into the Go analysis framework. It detects:

- Unused function parameters
- Function parameters that always receive the same constant value
- Unused function return values

## Usage

### As a standalone tool

```bash
go run ./cmd/unparam [flags] [packages...]
```

### As an analyzer

```go
import "lesiw.io/unparam"

// Use unparam.Analyzer with the analysis framework
```

## Flags

- `-tests`: Load tests too (default: false)
- `-exported`: Inspect exported functions (default: false)  
- `-debug`: Debug prints (default: false)

## Implementation

This analyzer acts as a bridge between the existing `mvdan.cc/unparam/check` package and the `golang.org/x/tools/go/analysis` framework. The majority of the analysis work is still performed by the original unparam package, while this wrapper translates between the two APIs.

## Testing

Run tests with:

```bash
go test
```

## Building

Build the command-line tool:

```bash
go build ./cmd/unparam
```

## License

See LICENSE file.
