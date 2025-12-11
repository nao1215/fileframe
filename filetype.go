package fileframe

import (
	"github.com/nao1215/fileparser"
)

// FileType represents supported file types including compression variants.
// This is an alias for fileparser.FileType.
type FileType = fileparser.FileType

// Supported file types (re-exported from fileparser)
const (
	// CSV represents CSV file type
	CSV = fileparser.CSV
	// TSV represents TSV file type
	TSV = fileparser.TSV
	// LTSV represents LTSV file type
	LTSV = fileparser.LTSV
	// Parquet represents Parquet file type
	Parquet = fileparser.Parquet
	// XLSX represents Excel XLSX file type
	XLSX = fileparser.XLSX

	// Compressed CSV variants
	CSVGZ   = fileparser.CSVGZ
	CSVBZ2  = fileparser.CSVBZ2
	CSVXZ   = fileparser.CSVXZ
	CSVZSTD = fileparser.CSVZSTD

	// Compressed TSV variants
	TSVGZ   = fileparser.TSVGZ
	TSVBZ2  = fileparser.TSVBZ2
	TSVXZ   = fileparser.TSVXZ
	TSVZSTD = fileparser.TSVZSTD

	// Compressed LTSV variants
	LTSVGZ   = fileparser.LTSVGZ
	LTSVBZ2  = fileparser.LTSVBZ2
	LTSVXZ   = fileparser.LTSVXZ
	LTSVZSTD = fileparser.LTSVZSTD

	// Compressed Parquet variants
	ParquetGZ   = fileparser.ParquetGZ
	ParquetBZ2  = fileparser.ParquetBZ2
	ParquetXZ   = fileparser.ParquetXZ
	ParquetZSTD = fileparser.ParquetZSTD

	// Compressed XLSX variants
	XLSXGZ   = fileparser.XLSXGZ
	XLSXBZ2  = fileparser.XLSXBZ2
	XLSXXZ   = fileparser.XLSXXZ
	XLSXZSTD = fileparser.XLSXZSTD

	// ZLIB compressed variants
	CSVZLIB     = fileparser.CSVZLIB
	TSVZLIB     = fileparser.TSVZLIB
	LTSVZLIB    = fileparser.LTSVZLIB
	ParquetZLIB = fileparser.ParquetZLIB
	XLSXZLIB    = fileparser.XLSXZLIB

	// Snappy compressed variants
	CSVSNAPPY     = fileparser.CSVSNAPPY
	TSVSNAPPY     = fileparser.TSVSNAPPY
	LTSVSNAPPY    = fileparser.LTSVSNAPPY
	ParquetSNAPPY = fileparser.ParquetSNAPPY
	XLSXSNAPPY    = fileparser.XLSXSNAPPY

	// S2 compressed variants
	CSVS2     = fileparser.CSVS2
	TSVS2     = fileparser.TSVS2
	LTSVS2    = fileparser.LTSVS2
	ParquetS2 = fileparser.ParquetS2
	XLSXS2    = fileparser.XLSXS2

	// LZ4 compressed variants
	CSVLZ4     = fileparser.CSVLZ4
	TSVLZ4     = fileparser.TSVLZ4
	LTSVLZ4    = fileparser.LTSVLZ4
	ParquetLZ4 = fileparser.ParquetLZ4
	XLSXLZ4    = fileparser.XLSXLZ4
)

// baseType returns the base file type without compression.
func baseType(ft FileType) FileType {
	return fileparser.BaseFileType(ft)
}

// delimiter returns the delimiter character for the file type.
func delimiter(ft FileType) rune {
	switch baseType(ft) {
	case fileparser.TSV:
		return '\t'
	default:
		return ','
	}
}
