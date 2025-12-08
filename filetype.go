package fileframe

import (
	"github.com/nao1215/filesql"
	"github.com/nao1215/filesql/parser"
)

// FileType represents supported file types including compression variants.
// This is an alias for filesql.FileType to maintain compatibility with filesql.
type FileType = filesql.FileType

// Supported file types (re-exported from filesql)
const (
	// CSV represents CSV file type
	CSV = filesql.FileTypeCSV
	// TSV represents TSV file type
	TSV = filesql.FileTypeTSV
	// LTSV represents LTSV file type
	LTSV = filesql.FileTypeLTSV
	// Parquet represents Parquet file type
	Parquet = filesql.FileTypeParquet
	// XLSX represents Excel XLSX file type
	XLSX = filesql.FileTypeXLSX

	// Compressed CSV variants
	CSVGZ   = filesql.FileTypeCSVGZ
	CSVBZ2  = filesql.FileTypeCSVBZ2
	CSVXZ   = filesql.FileTypeCSVXZ
	CSVZSTD = filesql.FileTypeCSVZSTD

	// Compressed TSV variants
	TSVGZ   = filesql.FileTypeTSVGZ
	TSVBZ2  = filesql.FileTypeTSVBZ2
	TSVXZ   = filesql.FileTypeTSVXZ
	TSVZSTD = filesql.FileTypeTSVZSTD

	// Compressed LTSV variants
	LTSVGZ   = filesql.FileTypeLTSVGZ
	LTSVBZ2  = filesql.FileTypeLTSVBZ2
	LTSVXZ   = filesql.FileTypeLTSVXZ
	LTSVZSTD = filesql.FileTypeLTSVZSTD

	// Compressed Parquet variants
	ParquetGZ   = filesql.FileTypeParquetGZ
	ParquetBZ2  = filesql.FileTypeParquetBZ2
	ParquetXZ   = filesql.FileTypeParquetXZ
	ParquetZSTD = filesql.FileTypeParquetZSTD

	// Compressed XLSX variants
	XLSXGZ   = filesql.FileTypeXLSXGZ
	XLSXBZ2  = filesql.FileTypeXLSXBZ2
	XLSXXZ   = filesql.FileTypeXLSXXZ
	XLSXZSTD = filesql.FileTypeXLSXZSTD
)

// baseType returns the base file type without compression.
func baseType(ft FileType) FileType {
	switch ft {
	case filesql.FileTypeCSV, filesql.FileTypeCSVGZ, filesql.FileTypeCSVBZ2, filesql.FileTypeCSVXZ, filesql.FileTypeCSVZSTD:
		return filesql.FileTypeCSV
	case filesql.FileTypeTSV, filesql.FileTypeTSVGZ, filesql.FileTypeTSVBZ2, filesql.FileTypeTSVXZ, filesql.FileTypeTSVZSTD:
		return filesql.FileTypeTSV
	case filesql.FileTypeLTSV, filesql.FileTypeLTSVGZ, filesql.FileTypeLTSVBZ2, filesql.FileTypeLTSVXZ, filesql.FileTypeLTSVZSTD:
		return filesql.FileTypeLTSV
	case filesql.FileTypeParquet, filesql.FileTypeParquetGZ, filesql.FileTypeParquetBZ2, filesql.FileTypeParquetXZ, filesql.FileTypeParquetZSTD:
		return filesql.FileTypeParquet
	case filesql.FileTypeXLSX, filesql.FileTypeXLSXGZ, filesql.FileTypeXLSXBZ2, filesql.FileTypeXLSXXZ, filesql.FileTypeXLSXZSTD:
		return filesql.FileTypeXLSX
	default:
		return filesql.FileTypeUnsupported
	}
}

// delimiter returns the delimiter character for the file type.
func delimiter(ft FileType) rune {
	switch baseType(ft) {
	case filesql.FileTypeTSV:
		return '\t'
	default:
		return ','
	}
}

// toParserFileType converts fileframe.FileType to parser.FileType.
func toParserFileType(ft FileType) parser.FileType {
	switch ft {
	case CSV:
		return parser.CSV
	case TSV:
		return parser.TSV
	case LTSV:
		return parser.LTSV
	case Parquet:
		return parser.Parquet
	case XLSX:
		return parser.XLSX
	case CSVGZ:
		return parser.CSVGZ
	case CSVBZ2:
		return parser.CSVBZ2
	case CSVXZ:
		return parser.CSVXZ
	case CSVZSTD:
		return parser.CSVZSTD
	case TSVGZ:
		return parser.TSVGZ
	case TSVBZ2:
		return parser.TSVBZ2
	case TSVXZ:
		return parser.TSVXZ
	case TSVZSTD:
		return parser.TSVZSTD
	case LTSVGZ:
		return parser.LTSVGZ
	case LTSVBZ2:
		return parser.LTSVBZ2
	case LTSVXZ:
		return parser.LTSVXZ
	case LTSVZSTD:
		return parser.LTSVZSTD
	case ParquetGZ:
		return parser.ParquetGZ
	case ParquetBZ2:
		return parser.ParquetBZ2
	case ParquetXZ:
		return parser.ParquetXZ
	case ParquetZSTD:
		return parser.ParquetZSTD
	case XLSXGZ:
		return parser.XLSXGZ
	case XLSXBZ2:
		return parser.XLSXBZ2
	case XLSXXZ:
		return parser.XLSXXZ
	case XLSXZSTD:
		return parser.XLSXZSTD
	default:
		return parser.Unsupported
	}
}
