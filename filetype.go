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
