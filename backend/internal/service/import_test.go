package service

import (
	"fmt"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func xlsxWithRows(t *testing.T, dataRows int) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", importSheet); err != nil {
		t.Fatal(err)
	}
	sw, err := f.NewStreamWriter(importSheet)
	if err != nil {
		t.Fatal(err)
	}
	header := []any{"设备编号", "设备名称", "设备类型", "所属组织"}
	if err := sw.SetRow("A1", header); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= dataRows; i++ {
		row := []any{fmt.Sprintf("ROW-%05d", i), "name", "PUMP", "1"}
		if err := sw.SetRow(fmt.Sprintf("A%d", i+1), row); err != nil {
			t.Fatal(err)
		}
	}
	if err := sw.Flush(); err != nil {
		t.Fatal(err)
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestReadImportXLSXAbortsAtRowLimit(t *testing.T) {
	data := xlsxWithRows(t, 10001)
	_, _, aerr := readImportXLSX(data, 10000)
	if aerr == nil || aerr.Code != model.CodeImportLimitExceeded {
		t.Fatalf("expected IMPORT_LIMIT_EXCEEDED, got %v", aerr)
	}
	if aerr.Details["maxRows"] != 10000 {
		t.Fatalf("missing maxRows detail: %v", aerr.Details)
	}
}

func TestReadImportXLSXAcceptsLimitBoundary(t *testing.T) {
	data := xlsxWithRows(t, 2)
	rows, headers, aerr := readImportXLSX(data, 10000)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(rows) != 3 || headers["设备编号"] != 0 {
		t.Fatalf("unexpected parse: rows=%d headers=%v", len(rows), headers)
	}
}
