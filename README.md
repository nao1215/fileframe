[![Go Reference](https://pkg.go.dev/badge/github.com/nao1215/fileframe.svg)](https://pkg.go.dev/github.com/nao1215/fileframe)
[![Go Report Card](https://goreportcard.com/badge/github.com/nao1215/fileframe)](https://goreportcard.com/report/github.com/nao1215/fileframe)
[![MultiPlatformUnitTest](https://github.com/nao1215/fileframe/actions/workflows/unit_test.yml/badge.svg)](https://github.com/nao1215/fileframe/actions/workflows/unit_test.yml)
![Coverage](https://raw.githubusercontent.com/nao1215/octocovs-central-repo/main/badges/nao1215/fileframe/coverage.svg)

# fileframe

![logo](./doc/images/fileframe-logo-small.png)

>[!IMPORTANT]
> This repository has been merged into [nao1215/filesql](https://github.com/nao1215/filesql) to simplify repository management.

**fileframe** is a lightweight, immutable DataFrame library for Go. It provides intuitive data manipulation without the complexity of pandas-like APIs.

## Features

- Immutable operations - All methods return new DataFrames, never modify the original
- Multiple file formats - CSV, TSV, LTSV, Parquet, XLSX
- Compression support - gzip, bzip2, xz, zstd, zlib, snappy, s2, lz4

## Installation

```bash
go get github.com/nao1215/fileframe
```

## Quick Start

### 1. Load Data

```go
// From file (auto-detects format and compression)
df, err := fileframe.NewDataFrameFromPath("data.csv")
df, err := fileframe.NewDataFrameFromPath("data.csv.gz")  // compressed
df, err := fileframe.NewDataFrameFromPath("data.parquet") // Parquet

// From slice of maps
df := fileframe.NewDataFrameFromRecords([]map[string]any{
    {"name": "Alice", "age": 30, "city": "Tokyo"},
    {"name": "Bob", "age": 25, "city": "Osaka"},
})

// From io.Reader
df, err := fileframe.NewDataFrame(reader, fileframe.CSV)
```

### 2. Transform Data

```go
// All operations return NEW DataFrames (immutable)
result := df.
    Filter(func(row map[string]any) bool {
        age, _ := row["age"].(int64)
        return age >= 20
    }).
    Mutate("adult", func(row map[string]any) any {
        return true
    }).
    Select("name", "age", "adult")
```

### 3. Aggregate Data

```go
grouped, err := df.GroupBy("city")
if err != nil {
    log.Fatal(err)
}

totals, err := grouped.Sum("sales")    // Returns (*DataFrame, error)
averages, err := grouped.Mean("price") // Returns (*DataFrame, error)
counts := grouped.Count()              // Returns *DataFrame
```

### 4. Export Data

```go
err := df.ToCSV("output.csv")
err := df.ToTSV("output.tsv")
records := df.ToRecords() // []map[string]any
```

## Core Concepts

### Immutability

Every operation returns a **new** DataFrame. The original is never modified.

```go
original := fileframe.NewDataFrameFromRecords(data)
filtered := original.Filter(fn)  // original is unchanged
mutated := filtered.Mutate(...)  // filtered is unchanged
```

### Method Chaining

Chain multiple operations for clean, readable code:

```go
result := df.
    FillNA(0).
    Filter(filterFn).
    Mutate("new_col", mutateFn).
    Select("col1", "col2", "new_col").
    Head(100)
```

### Error Handling

Operations that can fail return `(*DataFrame, error)`:

```go
// These return errors
grouped, err := df.GroupBy("category")
sorted, err := df.Sort("price", fileframe.Descending)
joined, err := df.Join(other, opt)

// These never fail (return *DataFrame directly)
filtered := df.Filter(fn)
selected := df.Select("col1", "col2")
head := df.Head(10)
```

## Common Operations

### Filtering & Selection

```go
// Filter rows
adults := df.Filter(func(row map[string]any) bool {
    age, ok := row["age"].(int64)
    return ok && age >= 18
})

// Select columns
subset := df.Select("name", "email", "phone")

// Drop columns
cleaned := df.Drop("internal_id", "debug_flag")
```

### Adding & Modifying Columns

```go
// Add new column
withTotal := df.Mutate("total", func(row map[string]any) any {
    qty, _ := row["quantity"].(int64)
    price, _ := row["price"].(float64)
    return float64(qty) * price
})

// Rename columns
renamed, err := df.Rename("old_name", "new_name")
renamed, err := df.RenameColumns(map[string]string{
    "col1": "column_one",
    "col2": "column_two",
})
```

### Sorting & Deduplication

```go
// Sort by single column
sorted, err := df.Sort("price", fileframe.Descending)

// Sort by multiple columns
sorted, err := df.SortBy(
    fileframe.SortOption{Column: "category", Order: fileframe.Ascending},
    fileframe.SortOption{Column: "price", Order: fileframe.Descending},
)

// Remove duplicates
unique := df.Distinct()
unique := df.DistinctBy("email") // by specific column
```

### Row Selection

```go
first10 := df.Head(10)
last5 := df.Tail(5)
limited := df.Limit(100) // alias for Head
```

### Missing Values

```go
// Remove rows with nil
cleaned := df.DropNA()
cleaned := df.DropNASubset("required_field")

// Fill nil values
filled := df.FillNA(0)
filled := df.FillNAByColumn(map[string]any{
    "name":   "Unknown",
    "age":    0,
    "active": false,
})
```

### Joining DataFrames

```go
users := fileframe.NewDataFrameFromRecords([]map[string]any{
    {"id": 1, "name": "Alice"},
    {"id": 2, "name": "Bob"},
})

orders := fileframe.NewDataFrameFromRecords([]map[string]any{
    {"user_id": 1, "product": "Laptop"},
    {"user_id": 1, "product": "Mouse"},
})

// Join types: InnerJoin, LeftJoin, RightJoin, OuterJoin
result, err := users.Join(orders, fileframe.JoinOption{
    On:  []string{"id", "user_id"}, // left column, right column
    How: fileframe.LeftJoin,
})
```

### Concatenating DataFrames

```go
// Same schema
combined, err := df1.Concat(df2, df3)

// Different schemas (union of columns, nil for missing)
combined, err := fileframe.ConcatAll(df1, df2, df3)
```

### GroupBy & Aggregation

```go
grouped, err := df.GroupBy("category")
if err != nil {
    log.Fatal(err)
}

// Built-in aggregations
counts := grouped.Count()              // *DataFrame
sums, err := grouped.Sum("amount")     // (*DataFrame, error)
means, err := grouped.Mean("price")    // (*DataFrame, error)
mins, err := grouped.Min("value")      // (*DataFrame, error)
maxs, err := grouped.Max("value")      // (*DataFrame, error)

// Custom aggregation
median, err := grouped.Agg("value", func(values []any) any {
    // Your aggregation logic here
    return computeMedian(values)
})

// Global aggregation (no grouping)
globalGrouped, _ := df.GroupBy()
totalSum, _ := globalGrouped.Sum("amount")
```

## Complete Example

```go
package main

import (
    "fmt"
    "log"

    "github.com/nao1215/fileframe"
)

func main() {
    // Load sales data
    df, err := fileframe.NewDataFrameFromPath("sales.csv")
    if err != nil {
        log.Fatal(err)
    }

    // Process data
    result := df.
        FillNAByColumn(map[string]any{"salesperson": "Unknown"}).
        Filter(func(row map[string]any) bool {
            amount, _ := row["amount"].(int64)
            return amount > 0
        }).
        Mutate("revenue", func(row map[string]any) any {
            qty, _ := row["quantity"].(int64)
            price, _ := row["price"].(int64)
            return qty * price
        })

    // Aggregate by region
    grouped, err := result.GroupBy("region")
    if err != nil {
        log.Fatal(err)
    }

    byRegion, err := grouped.Sum("revenue")
    if err != nil {
        log.Fatal(err)
    }

    // Sort and get top 3
    sorted, err := byRegion.Sort("sum_revenue", fileframe.Descending)
    if err != nil {
        log.Fatal(err)
    }
    top3 := sorted.Head(3)

    // Output results
    for _, row := range top3.ToRecords() {
        fmt.Printf("%s: %v\n", row["region"], row["sum_revenue"])
    }

    // Export
    if err := top3.ToCSV("top_regions.csv"); err != nil {
        log.Fatal(err)
    }
}
```

## Supported File Formats

| Format | Read | Write | Compression |
|--------|------|-------|-------------|
| CSV | Yes | Yes | gzip, bzip2, xz, zstd, zlib, snappy, s2, lz4 |
| TSV | Yes | Yes | gzip, bzip2, xz, zstd, zlib, snappy, s2, lz4 |
| LTSV | Yes | - | gzip, bzip2, xz, zstd, zlib, snappy, s2, lz4 |
| Parquet | Yes | - | gzip, bzip2, xz, zstd, zlib, snappy, s2, lz4 |
| XLSX | Yes | - | gzip, bzip2, xz, zstd, zlib, snappy, s2, lz4 |

### Supported Compression Formats

| Format | Extension | Library | Notes |
|--------|-----------|---------|-------|
| gzip | `.gz` | compress/gzip | Standard library |
| bzip2 | `.bz2` | compress/bzip2 | Standard library |
| xz | `.xz` | github.com/ulikunitz/xz | Pure Go |
| zstd | `.zst` | github.com/klauspost/compress/zstd | Pure Go, high performance |
| zlib | `.z` | compress/zlib | Standard library |
| snappy | `.snappy` | github.com/klauspost/compress/snappy | Pure Go, high performance |
| s2 | `.s2` | github.com/klauspost/compress/s2 | Snappy-compatible, faster |
| lz4 | `.lz4` | github.com/pierrec/lz4/v4 | Pure Go |

## Performance

Benchmarks on AMD RYZEN AI MAX+ 395:

| Operation | 100 rows | 1,000 rows | 10,000 rows |
|-----------|----------|------------|-------------|
| CSV Parse | 140 µs | 1.4 ms | 5.1 ms |
| Filter | 27 µs | 304 µs | 2.9 ms |
| Select | 13 µs | 110 µs | 1.5 ms |
| Mutate | 37 µs | 332 µs | 4.5 ms |
| GroupBy + Sum | 7 µs | 57 µs | 635 µs |

Memory usage (10,000 rows):
- CSV Parse: 8.4 MB
- Filter: 5.2 MB
- GroupBy + Sum: 408 KB

## When to Use fileframe

**Use fileframe when:**
- Working with small to medium datasets (< 100,000 rows)
- Need simple, readable data transformations
- Want immutable operations for predictable code
- Working with multiple file formats

**Consider alternatives when:**
- Processing very large files (use [filesql](https://github.com/nao1215/filesql) for streaming)
- Need complex SQL-like queries (use filesql)
- Require lazy evaluation

## Related Projects

- [nao1215/filesql](https://github.com/nao1215/filesql) - SQL driver for CSV, TSV, LTSV, Parquet, XLSX with streaming support
- [nao1215/fileprep](https://github.com/nao1215/fileprep) - Struct-tag preprocessing and validation

## Contributing

Contributions are welcome! Please see the [Contributing Guide](./CONTRIBUTING.md) for details.

## Support

If you find this project useful:

- Give it a star on GitHub
- [Become a sponsor](https://github.com/sponsors/nao1215)

## License

MIT License - see [LICENSE](LICENSE) for details.
