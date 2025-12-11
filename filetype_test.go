package fileframe

import (
	"testing"

	"github.com/nao1215/fileparser"
	"github.com/stretchr/testify/assert"
)

func TestDelimiter(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		fileType FileType
		expected rune
	}{
		{"CSV uses comma", CSV, ','},
		{"TSV uses tab", TSV, '\t'},
		{"LTSV uses comma", LTSV, ','},
		{"CSVGZ uses comma", CSVGZ, ','},
		{"CSVBZ2 uses comma", CSVBZ2, ','},
		{"CSVXZ uses comma", CSVXZ, ','},
		{"CSVZSTD uses comma", CSVZSTD, ','},
		{"TSVGZ uses tab", TSVGZ, '\t'},
		{"TSVBZ2 uses tab", TSVBZ2, '\t'},
		{"TSVXZ uses tab", TSVXZ, '\t'},
		{"TSVZSTD uses tab", TSVZSTD, '\t'},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := delimiter(tc.fileType)

			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestBaseType(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		fileType FileType
		expected FileType
	}{
		{"CSV returns CSV", CSV, CSV},
		{"CSVGZ returns CSV", CSVGZ, CSV},
		{"CSVBZ2 returns CSV", CSVBZ2, CSV},
		{"CSVXZ returns CSV", CSVXZ, CSV},
		{"CSVZSTD returns CSV", CSVZSTD, CSV},
		{"TSV returns TSV", TSV, TSV},
		{"TSVGZ returns TSV", TSVGZ, TSV},
		{"TSVBZ2 returns TSV", TSVBZ2, TSV},
		{"TSVXZ returns TSV", TSVXZ, TSV},
		{"TSVZSTD returns TSV", TSVZSTD, TSV},
		{"LTSV returns LTSV", LTSV, LTSV},
		{"LTSVGZ returns LTSV", LTSVGZ, LTSV},
		{"Parquet returns Parquet", Parquet, Parquet},
		{"ParquetGZ returns Parquet", ParquetGZ, Parquet},
		{"XLSX returns XLSX", XLSX, XLSX},
		{"XLSXGZ returns XLSX", XLSXGZ, XLSX},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := baseType(tc.fileType)

			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestBaseTypeUnsupported(t *testing.T) {
	t.Parallel()

	// Test with an invalid FileType value
	result := baseType(FileType(999))

	// Should return Unsupported from fileparser
	assert.Equal(t, fileparser.Unsupported, result)
}
