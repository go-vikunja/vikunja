// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package migration

import (
	"bufio"
	"encoding/csv"
	"errors"
	"io"
)

const (
	maxCSVSeparators = 4096
	// Average budget per row; TickTick exports have 24 columns.
	maxCSVFieldsPerRow = 64
)

type CSVReader struct {
	parser    *csv.Reader
	input     *csvInput
	fields    int64
	maxFields int64
}

func NewCSVReader(r io.Reader, delimiter byte) *CSVReader {
	input := &csvInput{reader: bufio.NewReader(r), delimiter: delimiter}
	parser := csv.NewReader(input)
	parser.Comma = rune(delimiter)
	parser.FieldsPerRecord = -1
	parser.LazyQuotes = true
	parser.TrimLeadingSpace = true
	// The header and the lookahead record count too.
	return &CSVReader{parser: parser, input: input, maxFields: (MaxCSVRows() + 2) * maxCSVFieldsPerRow}
}

func (r *CSVReader) Read() ([]string, error) {
	r.input.separators = 0
	row, err := r.parser.Read()
	r.fields += int64(len(row))
	if r.fields > r.maxFields {
		return nil, &ErrImportBudgetExceeded{Exceeded: "CSV fields"}
	}
	return row, err
}

// ReadAll accepts up to migration.maxcsvrows records after the header.
// One lookahead record detects the overflow without retaining it (GHSA-pqf9-h8g4-8gmh).
func (r *CSVReader) ReadAll() ([][]string, error) {
	maxRows := MaxCSVRows()
	records := [][]string{}
	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			return records, nil
		}
		if err != nil {
			return nil, err
		}
		if int64(len(records)) > maxRows {
			return nil, &ErrImportRowLimitExceeded{MaxRows: maxRows}
		}
		records = append(records, record)
	}
}

type csvInput struct {
	reader     *bufio.Reader
	delimiter  byte
	separators int
}

// Stop at each physical newline to prevent read-ahead into the next record.
// Only a completed record resets the count, including separators inside quotes.
func (r *csvInput) Read(p []byte) (int, error) {
	for i := range p {
		b, err := r.reader.ReadByte()
		if err != nil {
			return i, err
		}
		if b == r.delimiter {
			r.separators++
			if r.separators > maxCSVSeparators {
				return 0, &ErrImportBudgetExceeded{Exceeded: "CSV separators"}
			}
		}
		p[i] = b
		if b == '\n' {
			return i + 1, nil
		}
	}
	return len(p), nil
}
