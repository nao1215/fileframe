# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.3.0] - 2025-12-11

### Added

- **New Compression Formats**: Added support for 4 new compression formats via fileparser v0.2.0
  - zlib (.z) - Standard DEFLATE compression
  - snappy (.snappy) - Google's high-speed compression
  - s2 (.s2) - Improved Snappy extension, faster
  - lz4 (.lz4) - Extremely fast compression
- **New FileType Constants**: Added 20 new FileType aliases for new compression format combinations
  - CSV: `CSVZLIB`, `CSVSNAPPY`, `CSVS2`, `CSVLZ4`
  - TSV: `TSVZLIB`, `TSVSNAPPY`, `TSVS2`, `TSVLZ4`
  - LTSV: `LTSVZLIB`, `LTSVSNAPPY`, `LTSVS2`, `LTSVLZ4`
  - Parquet: `ParquetZLIB`, `ParquetSNAPPY`, `ParquetS2`, `ParquetLZ4`
  - XLSX: `XLSXZLIB`, `XLSXSNAPPY`, `XLSXS2`, `XLSXLZ4`
- **Integration Tests**: Added comprehensive tests for new compression formats (CSV, TSV, LTSV)

### Changed

- **Dependency Update**: Updated to fileparser v0.2.0 for new compression format support

## [0.2.0] - 2025-12-11

### Changed

- Migrated from `github.com/nao1215/filesql` to `github.com/nao1215/fileparser` for file parsing
- Simplified internal implementation by using `fileparser.BaseFileType()` directly
- Removed `toParserFileType()` function as `FileType` is now directly aliased to `fileparser.FileType`

### Removed

- Dependency on `github.com/nao1215/filesql`

## [0.1.0] - 2025-12-09

### Added

#### DataFrame Creation
- `NewDataFrame(reader io.Reader, fileType FileType)` - Create DataFrame from io.Reader
- `NewDataFrameFromPath(path string)` - Create DataFrame from file path with auto-detection
- `NewDataFrameFromRecords(records []map[string]any)` - Create DataFrame from slice of maps

#### File Format Support
- CSV, TSV, LTSV, Parquet, XLSX input formats
- Compression support: gzip, bzip2, xz, zstd
- CSV and TSV output formats

#### Basic Operations
- `Select(columns ...string)` - Select specific columns
- `Filter(fn func(row map[string]any) bool)` - Filter rows by predicate
- `Mutate(column string, fn func(row map[string]any) any)` - Add or modify columns

#### GroupBy & Aggregation
- `GroupBy(columns ...string)` - Group DataFrame by columns
- `Count()` - Count rows per group
- `Sum(column string)` - Sum values per group (returns error for non-existent columns)
- `Mean(column string)` - Calculate mean per group (returns error for non-existent columns)
- `Min(column string)` - Find minimum per group (returns error for non-existent columns)
- `Max(column string)` - Find maximum per group (returns error for non-existent columns)
- `Agg(column string, fn AggFunc)` - Custom aggregation (returns error for non-existent columns)
- Global aggregation support (GroupBy with no columns)

#### Join Operations
- `Join(other *DataFrame, opt JoinOption)` - SQL-like join operations
- Join types: InnerJoin, LeftJoin, RightJoin, OuterJoin
- Support for same or different column names between DataFrames

#### Concatenation
- `Concat(others ...*DataFrame)` - Concatenate DataFrames with same schema
- `ConcatAll(frames ...*DataFrame)` - Concatenate DataFrames with different schemas

#### Row Operations
- `Sort(column string, order SortOrder)` - Sort by single column
- `SortBy(options ...SortOption)` - Sort by multiple columns
- `Distinct()` - Remove duplicate rows
- `DistinctBy(columns ...string)` - Remove duplicates based on specific columns
- `Head(n int)` - Get first n rows
- `Tail(n int)` - Get last n rows
- `Limit(n int)` - Alias for Head

#### Column Operations
- `Drop(columns ...string)` - Remove columns
- `Rename(oldName, newName string)` - Rename single column
- `RenameColumns(renames map[string]string)` - Rename multiple columns

#### Missing Value Handling
- `DropNA()` - Remove rows with any nil values
- `DropNASubset(columns ...string)` - Remove rows with nil in specific columns
- `FillNA(value any)` - Fill all nil values with a single value
- `FillNAByColumn(values map[string]any)` - Fill nil values with column-specific values

#### Output
- `ToCSV(path string)` - Write to CSV file
- `ToTSV(path string)` - Write to TSV file
- `ToRecords()` - Convert to slice of maps
- `Columns()` - Get column names
- `Len()` - Get row count

#### Design Principles
- Immutable operations - all methods return new DataFrames
- Row-oriented data structure (`[]map[string]any`)
- Immediate execution (no lazy evaluation)
- Explicit error handling (no silent failures)

[0.3.0]: https://github.com/nao1215/fileframe/releases/tag/v0.3.0
[0.2.0]: https://github.com/nao1215/fileframe/releases/tag/v0.2.0
[0.1.0]: https://github.com/nao1215/fileframe/releases/tag/v0.1.0
