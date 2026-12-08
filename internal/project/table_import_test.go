package project

import (
	"archive/zip"
	"bytes"
	"testing"
)

func buildTestXLSX(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	addFile := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}

	addFile("xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <sheets>
    <sheet name="生图脚本" sheetId="1" r:id="rId1"/>
    <sheet name="参考链接" sheetId="2" r:id="rId2"/>
  </sheets>
</workbook>`)

	addFile("xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet2.xml"/>
</Relationships>`)

	addFile("xl/sharedStrings.xml", `<?xml version="1.0" encoding="UTF-8"?>
<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="5" uniqueCount="5">
  <si><t>主角</t></si>
  <si><t>场景</t></si>
  <si><t>画风</t></si>
  <si><r><t>戴草帽的</t></r><r><t>柴犬</t></r></si>
  <si><t>阳光咖啡馆</t></si>
</sst>`)

	addFile("xl/worksheets/sheet1.xml", `<?xml version="1.0" encoding="UTF-8"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <sheetData>
    <row r="1">
      <c r="A1" t="s"><v>0</v></c>
      <c r="B1" t="s"><v>1</v></c>
      <c r="C1" t="s"><v>2</v></c>
    </row>
    <row r="2">
      <c r="A2" t="s"><v>3</v></c>
      <c r="B2" t="s"><v>4</v></c>
      <c r="C2" t="inlineStr"><is><t>暖纸水彩手绘</t></is></c>
    </row>
    <row r="3">
      <c r="A3" t="inlineStr"><is><t>橘猫画家</t></is></c>
      <c r="C3" t="inlineStr"><is><t>日系绘本</t></is></c>
    </row>
  </sheetData>
</worksheet>`)

	addFile("xl/worksheets/sheet2.xml", `<?xml version="1.0" encoding="UTF-8"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <sheetData>
    <row r="1">
      <c r="A1" t="inlineStr"><is><t>名称</t></is></c>
      <c r="B1" t="inlineStr"><is><t>网址</t></is></c>
    </row>
    <row r="2">
      <c r="A2" t="inlineStr"><is><t>官网</t></is></c>
      <c r="B2" t="inlineStr"><is><t>https://example.com/art</t></is></c>
    </row>
  </sheetData>
</worksheet>`)

	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func TestParseXLSXAndCSVAndMarkdownAndImport(t *testing.T) {
	xlsxBytes := buildTestXLSX(t)
	parsed, err := ParseSpreadsheetFile("plan.xlsx", xlsxBytes, 0)
	if err != nil {
		t.Fatalf("ParseSpreadsheetFile xlsx sheet0: %v", err)
	}
	if len(parsed.Sheets) != 2 || parsed.Sheets[0] != "生图脚本" || parsed.Sheets[1] != "参考链接" {
		t.Fatalf("unexpected sheets: %+v", parsed.Sheets)
	}
	if len(parsed.Matrix) != 3 || len(parsed.Matrix[0]) != 3 {
		t.Fatalf("unexpected matrix size: %+v", parsed.Matrix)
	}
	if parsed.Matrix[1][0] != "戴草帽的柴犬" || parsed.Matrix[1][2] != "暖纸水彩手绘" {
		t.Fatalf("unexpected row1: %+v", parsed.Matrix[1])
	}
	// Sparse cell B3 should be empty while C3 is populated
	if parsed.Matrix[2][1] != "" || parsed.Matrix[2][2] != "日系绘本" {
		t.Fatalf("sparse cell parse failed: %+v", parsed.Matrix[2])
	}

	// Sheet 2
	parsed2, err := ParseSpreadsheetFile("plan.xlsx", xlsxBytes, 1)
	if err != nil {
		t.Fatalf("ParseSpreadsheetFile xlsx sheet1: %v", err)
	}
	if len(parsed2.Matrix) != 2 || parsed2.Matrix[1][1] != "https://example.com/art" {
		t.Fatalf("unexpected sheet2: %+v", parsed2.Matrix)
	}

	// CSV with UTF-8 BOM + quoted comma
	csvData := append([]byte{0xEF, 0xBB, 0xBF}, []byte("角色,场景,备注\n\"小狐狸, 戴围巾\",雪地森林,https://handraw-style.com\n")...)
	csvParsed, err := ParseSpreadsheetFile("story.csv", csvData, 0)
	if err != nil {
		t.Fatalf("csv parse failed: %v", err)
	}
	if len(csvParsed.Matrix) != 2 || csvParsed.Matrix[1][0] != "小狐狸, 戴围巾" {
		t.Fatalf("unexpected csv matrix: %+v", csvParsed.Matrix)
	}

	// Markdown pipe table
	mdMat := ParseTabularText("| 列A | 列B |\n|---|---|\n| 柴犬 | 咖啡馆 |\n")
	if len(mdMat) != 2 || mdMat[1][0] != "柴犬" || mdMat[1][1] != "咖啡馆" {
		t.Fatalf("unexpected markdown matrix: %+v", mdMat)
	}

	// Full Manager Import + Append + SetTableCellImage
	mgr, err := NewManager(t.TempDir())
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	tbl, err := mgr.ImportTableMatrix("AI分镜表", parsed.Matrix, true, "", 100, 120)
	if err != nil {
		t.Fatalf("ImportTableMatrix: %v", err)
	}
	if len(tbl.Columns) != 3 || len(tbl.Rows) != 2 {
		t.Fatalf("unexpected imported table: cols=%d rows=%d", len(tbl.Columns), len(tbl.Rows))
	}

	// Append via CSV matrix (headers match partially + adds new column)
	appended, err := mgr.ImportTableMatrix("", csvParsed.Matrix, true, tbl.ID, 0, 0)
	if err != nil {
		t.Fatalf("Append ImportTableMatrix: %v", err)
	}
	if len(appended.Rows) != 3 {
		t.Fatalf("expected 3 rows after append, got %d", len(appended.Rows))
	}
	// Verify URL auto-extraction into Links on the newly appended row
	lastRow := appended.Rows[2]
	foundLink := false
	for _, cell := range lastRow.Cells {
		if len(cell.Links) > 0 && cell.Links[0].URL == "https://handraw-style.com" {
			foundLink = true
		}
	}
	if !foundLink {
		t.Fatalf("expected auto-extracted URL link in appended row: %+v", lastRow.Cells)
	}

	// SetTableCellImage auto-creates 'AI 成图' column and reuses it on row 2 without duplicating column
	t1, colID1, err := mgr.SetTableCellImage(tbl.ID, appended.Rows[0].ID, "", "AI 成图", "assets/ai-1.png")
	if err != nil {
		t.Fatalf("SetTableCellImage row0: %v", err)
	}
	t2, colID2, err := mgr.SetTableCellImage(tbl.ID, appended.Rows[1].ID, "", "AI 成图", "assets/ai-2.png")
	if err != nil {
		t.Fatalf("SetTableCellImage row1: %v", err)
	}
	if colID1 == "" || colID1 != colID2 {
		t.Fatalf("expected reused AI 成图 colID, got %q vs %q", colID1, colID2)
	}
	if len(t2.Columns) != len(t1.Columns) {
		t.Fatalf("AI 成图 column was duplicated: %d -> %d", len(t1.Columns), len(t2.Columns))
	}
	if t2.Rows[0].Cells[colID1].ImageAsset != "assets/ai-1.png" || t2.Rows[1].Cells[colID2].ImageAsset != "assets/ai-2.png" {
		t.Fatalf("cell image assets not persisted properly")
	}
}
