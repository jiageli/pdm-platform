//go:build ignore

// Generator for the P0-A import acceptance fixtures.
// Run: cd backend/testdata/import && go run gen.go
package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/xuri/excelize/v2"
)

func main() {
	if err := writeZip("missing-code.zip", []string{"设备名称", "设备类型", "所属组织"}, nil, nil); err != nil {
		panic(err)
	}
	row := []string{"IMP-2026-0001", "导入泵1", "PUMP", "2", "P-100", "厂商A", "2026-01-01", "1号泵房", "A线", "75", "1480", "380", "140", "RUNNING", "import,e2e", "验收导入"}
	if err := writeZip("valid.zip", []string{"设备编号", "设备名称", "设备类型", "所属组织", "型号", "制造商", "投运日期", "位置", "产线", "额定功率kW", "额定转速rpm", "额定电压V", "额定电流A", "状态", "标签", "备注"}, [][]string{row}, pngBytes()); err != nil {
		panic(err)
	}
	if err := writeZip("duplicate.zip", []string{"设备编号", "设备名称", "设备类型", "所属组织"}, [][]string{{"IMP-DUP-1", "重复1", "PUMP", "2"}, {"IMP-DUP-1", "重复2", "PUMP", "2"}}, nil); err != nil {
		panic(err)
	}
	fmt.Println("fixtures written")
}

func pngBytes() []byte {
	const tinyPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAFgwJ/lK3b6QAAAABJRU5ErkJggg=="
	b, err := base64.StdEncoding.DecodeString(tinyPNG)
	if err != nil {
		panic(err)
	}
	return b
}

func writeZip(name string, headers []string, rows [][]string, image []byte) error {
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", "equipments"); err != nil {
		return err
	}
	h := make([]any, len(headers))
	for i, v := range headers {
		h[i] = v
	}
	if err := f.SetSheetRow("equipments", "A1", &h); err != nil {
		return err
	}
	for i, r := range rows {
		vals := make([]any, len(r))
		for j, v := range r {
			vals[j] = v
		}
		if err := f.SetSheetRow("equipments", fmt.Sprintf("A%d", i+2), &vals); err != nil {
			return err
		}
	}
	xlsx, err := f.WriteToBuffer()
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("equipments.xlsx")
	if _, err := w.Write(xlsx.Bytes()); err != nil {
		return err
	}
	if image != nil {
		iw, _ := zw.Create("images/IMP-2026-0001.png")
		if _, err := iw.Write(image); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return os.WriteFile(name, buf.Bytes(), 0o644)
}
