package project

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

type ParsedSheet struct {
	Sheets     []string   `json:"sheets,omitempty"`
	SheetIndex int        `json:"sheetIndex"`
	Matrix     [][]string `json:"matrix"`
}

// ParseSpreadsheetFile parses .xlsx, .csv, or .tsv raw bytes into a 2D string matrix.
func ParseSpreadsheetFile(filename string, data []byte, sheetIndex int) (ParsedSheet, error) {
	if len(data) == 0 {
		return ParsedSheet{}, errors.New("文件内容为空")
	}
	lower := strings.ToLower(strings.TrimSpace(filename))
	// Detect ZIP magic header (PK\x03\x04) for .xlsx regardless of filename
	if strings.HasSuffix(lower, ".xlsx") || (len(data) >= 4 && data[0] == 'P' && data[1] == 'K' && data[2] == 3 && data[3] == 4) {
		return ParseXLSX(data, sheetIndex)
	}
	if strings.HasSuffix(lower, ".xls") {
		return ParsedSheet{}, errors.New("暂不支持旧版二进制 .xls 格式，请在 Excel/WPS 中另存为 .xlsx 或 .csv 后导入，或直接全选复制并粘贴到画布")
	}
	text := decodeTextBytes(data)
	mat := ParseTabularText(text)
	if len(mat) == 0 {
		return ParsedSheet{}, errors.New("未识别到有效的表格数据")
	}
	return ParsedSheet{
		Sheets:     []string{"Sheet1"},
		SheetIndex: 0,
		Matrix:     mat,
	}, nil
}

func decodeTextBytes(data []byte) string {
	// UTF-8 BOM
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return string(data[3:])
	}
	// UTF-16 LE BOM
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		return decodeUTF16(data[2:], binary.LittleEndian)
	}
	// UTF-16 BE BOM
	if len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF {
		return decodeUTF16(data[2:], binary.BigEndian)
	}
	if utf8.Valid(data) {
		return string(data)
	}
	return string(bytes.ToValidUTF8(data, []byte("?")))
}

func decodeUTF16(b []byte, order binary.ByteOrder) string {
	n := len(b) / 2
	u16 := make([]uint16, n)
	for i := 0; i < n; i++ {
		u16[i] = order.Uint16(b[i*2 : i*2+2])
	}
	return string(utf16.Decode(u16))
}

// ParseXLSX reads an Office Open XML (.xlsx) workbook using pure Go stdlib.
func ParseXLSX(data []byte, sheetIndex int) (ParsedSheet, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return ParsedSheet{}, fmt.Errorf("解析 .xlsx 失败：%w", err)
	}
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[strings.TrimPrefix(path.Clean(strings.ReplaceAll(f.Name, "\\", "/")), "/")] = f
	}

	readEntry := func(name string) ([]byte, error) {
		f, ok := files[strings.TrimPrefix(path.Clean(name), "/")]
		if !ok {
			return nil, osErrNotExist(name)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(io.LimitReader(rc, 64<<20))
	}

	// 1. Parse sharedStrings.xml (optional)
	var sharedStrings []string
	if ssBytes, err := readEntry("xl/sharedStrings.xml"); err == nil {
		sharedStrings = parseSharedStrings(ssBytes)
	}

	// 2. Parse workbook.xml + workbook.xml.rels to discover sheets
	type sheetMeta struct {
		Name   string
		Target string
	}
	var sheets []sheetMeta
	rels := map[string]string{}
	if relBytes, err := readEntry("xl/_rels/workbook.xml.rels"); err == nil {
		var relDoc struct {
			Relationships []struct {
				ID     string `xml:"Id,attr"`
				Target string `xml:"Target,attr"`
			} `xml:"Relationship"`
		}
		if xml.Unmarshal(relBytes, &relDoc) == nil {
			for _, r := range relDoc.Relationships {
				t := strings.TrimPrefix(r.Target, "/")
				if !strings.HasPrefix(t, "xl/") {
					t = path.Clean("xl/" + t)
				}
				rels[r.ID] = t
			}
		}
	}
	if wbBytes, err := readEntry("xl/workbook.xml"); err == nil {
		var wbDoc struct {
			Sheets []struct {
				Name string `xml:"name,attr"`
				RID  string `xml:"id,attr"`
			} `xml:"sheets>sheet"`
		}
		if xml.Unmarshal(wbBytes, &wbDoc) == nil {
			for i, s := range wbDoc.Sheets {
				target := rels[s.RID]
				if target == "" {
					target = fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1)
				}
				name := strings.TrimSpace(s.Name)
				if name == "" {
					name = fmt.Sprintf("Sheet%d", i+1)
				}
				sheets = append(sheets, sheetMeta{Name: name, Target: target})
			}
		}
	}
	if len(sheets) == 0 {
		// Fallback to sheet1.xml
		if _, ok := files["xl/worksheets/sheet1.xml"]; ok {
			sheets = append(sheets, sheetMeta{Name: "Sheet1", Target: "xl/worksheets/sheet1.xml"})
		} else {
			return ParsedSheet{}, errors.New("未在 .xlsx 中找到工作表")
		}
	}

	if sheetIndex < 0 || sheetIndex >= len(sheets) {
		sheetIndex = 0
	}
	sheetBytes, err := readEntry(sheets[sheetIndex].Target)
	if err != nil {
		return ParsedSheet{}, fmt.Errorf("读取工作表 %s 失败：%w", sheets[sheetIndex].Name, err)
	}
	mat, err := parseWorksheetXML(sheetBytes, sharedStrings)
	if err != nil {
		return ParsedSheet{}, err
	}
	names := make([]string, len(sheets))
	for i, s := range sheets {
		names[i] = s.Name
	}
	return ParsedSheet{
		Sheets:     names,
		SheetIndex: sheetIndex,
		Matrix:     trimEmptyMatrix(mat),
	}, nil
}

func osErrNotExist(name string) error {
	return fmt.Errorf("missing entry %s", name)
}

func parseSharedStrings(b []byte) []string {
	var doc struct {
		SI []struct {
			T string `xml:"t"`
			R []struct {
				T string `xml:"t"`
			} `xml:"r"`
		} `xml:"si"`
	}
	if err := xml.Unmarshal(b, &doc); err != nil {
		return nil
	}
	out := make([]string, len(doc.SI))
	for i, item := range doc.SI {
		if len(item.R) > 0 {
			var sb strings.Builder
			for _, run := range item.R {
				sb.WriteString(run.T)
			}
			out[i] = sb.String()
		} else {
			out[i] = item.T
		}
	}
	return out
}

func parseWorksheetXML(b []byte, sharedStrings []string) ([][]string, error) {
	var ws struct {
		Rows []struct {
			R     int `xml:"r,attr"`
			Cells []struct {
				Ref string `xml:"r,attr"`
				T   string `xml:"t,attr"`
				V   string `xml:"v"`
				IS  struct {
					T string `xml:"t"`
					R []struct {
						T string `xml:"t"`
					} `xml:"r"`
				} `xml:"is"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := xml.Unmarshal(b, &ws); err != nil {
		return nil, fmt.Errorf("解析工作表 XML 失败：%w", err)
	}

	type rowEntry struct {
		rowNum int
		cells  map[int]string
	}
	var entries []rowEntry
	maxCol := 0
	lastRow := 0
	for _, r := range ws.Rows {
		rNum := r.R
		if rNum <= 0 {
			rNum = lastRow + 1
		}
		lastRow = rNum
		rowMap := map[int]string{}
		nextCol := 0
		for _, c := range r.Cells {
			colIdx := nextCol
			if idx, ok := cellRefToColIndex(c.Ref); ok {
				colIdx = idx
			}
			nextCol = colIdx + 1
			if colIdx+1 > maxCol {
				maxCol = colIdx + 1
			}
			var val string
			switch c.T {
			case "s":
				if idx, err := strconv.Atoi(strings.TrimSpace(c.V)); err == nil && idx >= 0 && idx < len(sharedStrings) {
					val = sharedStrings[idx]
				}
			case "inlineStr":
				if len(c.IS.R) > 0 {
					var sb strings.Builder
					for _, run := range c.IS.R {
						sb.WriteString(run.T)
					}
					val = sb.String()
				} else {
					val = c.IS.T
				}
			case "b":
				if strings.TrimSpace(c.V) == "1" {
					val = "TRUE"
				} else {
					val = "FALSE"
				}
			default:
				val = c.V
			}
			rowMap[colIdx] = strings.TrimSpace(val)
		}
		entries = append(entries, rowEntry{rowNum: rNum, cells: rowMap})
	}
	if maxCol == 0 || len(entries) == 0 {
		return nil, nil
	}
	mat := make([][]string, 0, len(entries))
	for _, e := range entries {
		row := make([]string, maxCol)
		for ci, v := range e.cells {
			if ci >= 0 && ci < maxCol {
				row[ci] = v
			}
		}
		mat = append(mat, row)
	}
	return mat, nil
}

func cellRefToColIndex(ref string) (int, bool) {
	if ref == "" {
		return 0, false
	}
	col := 0
	found := false
	for i := 0; i < len(ref); i++ {
		ch := ref[i]
		if ch >= 'A' && ch <= 'Z' {
			col = col*26 + int(ch-'A'+1)
			found = true
		} else if ch >= 'a' && ch <= 'z' {
			col = col*26 + int(ch-'a'+1)
			found = true
		} else {
			break
		}
	}
	if !found {
		return 0, false
	}
	return col - 1, true
}

var mdSepLineRe = regexp.MustCompile(`^\|?[\s:\-\|]+\|?$`)

// ParseTabularText parses pasted Excel/WPS/Feishu TSV, CSV, semicolon-CSV, or Markdown pipe tables.
func ParseTabularText(raw string) [][]string {
	raw = strings.TrimPrefix(raw, "\uFEFF")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	// 1. Check Markdown pipe table
	lines := strings.Split(raw, "\n")
	if len(lines) >= 2 && strings.Contains(lines[0], "|") && mdSepLineRe.MatchString(strings.TrimSpace(lines[1])) && strings.Contains(lines[1], "-") {
		var mat [][]string
		for i, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || (i == 1 && mdSepLineRe.MatchString(line)) {
				continue
			}
			line = strings.TrimPrefix(line, "|")
			line = strings.TrimSuffix(line, "|")
			parts := strings.Split(line, "|")
			row := make([]string, len(parts))
			for j, p := range parts {
				row[j] = strings.TrimSpace(p)
			}
			mat = append(mat, row)
		}
		return normalizeRectMatrix(trimEmptyMatrix(mat))
	}

	// 2. Auto-detect delimiter (\t vs , vs ;)
	delim := detectDelimiter(lines)
	r := csv.NewReader(strings.NewReader(raw))
	r.Comma = delim
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil || len(records) == 0 {
		// Fallback simple split by delimiter
		var mat [][]string
		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				continue
			}
			parts := strings.Split(line, string(delim))
			for j := range parts {
				parts[j] = strings.TrimSpace(parts[j])
			}
			mat = append(mat, parts)
		}
		return normalizeRectMatrix(trimEmptyMatrix(mat))
	}
	for i := range records {
		for j := range records[i] {
			records[i][j] = strings.TrimSpace(records[i][j])
		}
	}
	return normalizeRectMatrix(trimEmptyMatrix(records))
}

func detectDelimiter(lines []string) rune {
	sample := lines
	if len(sample) > 8 {
		sample = sample[:8]
	}
	tabHits, commaHits, semiHits := 0, 0, 0
	for _, l := range sample {
		if strings.TrimSpace(l) == "" {
			continue
		}
		tabHits += strings.Count(l, "\t")
		commaHits += strings.Count(l, ",")
		semiHits += strings.Count(l, ";")
	}
	if tabHits > 0 && tabHits >= commaHits {
		return '\t'
	}
	if semiHits > commaHits && semiHits > 0 {
		return ';'
	}
	return ','
}

func trimEmptyMatrix(mat [][]string) [][]string {
	// Drop completely empty rows
	var nonEmpty [][]string
	for _, row := range mat {
		hasAny := false
		for _, cell := range row {
			if strings.TrimSpace(cell) != "" {
				hasAny = true
				break
			}
		}
		if hasAny {
			nonEmpty = append(nonEmpty, row)
		}
	}
	if len(nonEmpty) == 0 {
		return nil
	}
	// Trim trailing completely empty columns
	maxCol := 0
	for _, row := range nonEmpty {
		for j := len(row) - 1; j >= 0; j-- {
			if strings.TrimSpace(row[j]) != "" {
				if j+1 > maxCol {
					maxCol = j + 1
				}
				break
			}
		}
	}
	if maxCol == 0 {
		return nil
	}
	out := make([][]string, len(nonEmpty))
	for i, row := range nonEmpty {
		r := make([]string, maxCol)
		copy(r, row)
		out[i] = r
	}
	return out
}

func normalizeRectMatrix(mat [][]string) [][]string {
	if len(mat) == 0 {
		return nil
	}
	maxCol := 0
	for _, r := range mat {
		if len(r) > maxCol {
			maxCol = len(r)
		}
	}
	if maxCol == 0 {
		return nil
	}
	out := make([][]string, len(mat))
	for i, r := range mat {
		row := make([]string, maxCol)
		copy(row, r)
		out[i] = row
	}
	return out
}

var urlTokenRe = regexp.MustCompile(`https?://[^\s<>"']+`)

func buildCellFromText(raw string) TableCell {
	s := strings.TrimSpace(raw)
	if s == "" {
		return TableCell{}
	}
	urls := urlTokenRe.FindAllString(s, -1)
	if len(urls) == 0 {
		return TableCell{Text: s}
	}
	links := make([]CellLink, 0, len(urls))
	cleanText := s
	for _, u := range urls {
		links = append(links, CellLink{URL: u})
		cleanText = strings.Replace(cleanText, u, "", 1)
	}
	return TableCell{
		Text:  strings.TrimSpace(cleanText),
		Links: links,
	}
}

// ImportTableMatrix creates a new ProjectTable from a 2D string matrix, or appends rows into targetTableID.
func (m *Manager) ImportTableMatrix(title string, matrix [][]string, firstRowHeader bool, targetTableID string, x, y float64) (*ProjectTable, error) {
	mat := normalizeRectMatrix(trimEmptyMatrix(matrix))
	if len(mat) == 0 {
		return nil, errors.New("表格内容为空，无法导入")
	}

	var headers []string
	dataRows := mat
	if firstRowHeader && len(mat) >= 2 {
		headers = mat[0]
		dataRows = mat[1:]
	} else if firstRowHeader && len(mat) == 1 {
		// Only 1 row: keep it as headers with 1 blank row ready to edit
		headers = mat[0]
		dataRows = [][]string{make([]string, len(headers))}
	} else {
		headers = make([]string, len(mat[0]))
		for i := range headers {
			headers[i] = fmt.Sprintf("列 %d", i+1)
		}
	}
	for i := range headers {
		headers[i] = strings.TrimSpace(headers[i])
		if headers[i] == "" {
			headers[i] = fmt.Sprintf("列 %d", i+1)
		}
	}

	if strings.TrimSpace(targetTableID) != "" {
		return m.appendRowsToTable(targetTableID, headers, dataRows, firstRowHeader)
	}

	now := time.Now()
	cols := make([]TableColumn, len(headers))
	totalW := 0.0
	for i, h := range headers {
		// Estimate comfortable width from header + sample content length
		maxLen := len([]rune(h))
		for rIdx := 0; rIdx < len(dataRows) && rIdx < 12; rIdx++ {
			if l := len([]rune(dataRows[rIdx][i])); l > maxLen {
				maxLen = l
			}
		}
		w := math.Max(180, math.Min(340, float64(maxLen)*12+90))
		cols[i] = TableColumn{
			ID:    fmt.Sprintf("c%d", i+1),
			Name:  h,
			Width: math.Round(w),
		}
		totalW += w
	}
	if totalW < 680 {
		totalW = 680
	}
	if totalW > 1800 {
		totalW = 1800
	}

	rows := make([]TableRow, 0, len(dataRows))
	for ri, dr := range dataRows {
		cells := make(map[string]TableCell, len(cols))
		for ci, col := range cols {
			val := ""
			if ci < len(dr) {
				val = dr[ci]
			}
			cells[col.ID] = buildCellFromText(val)
		}
		rows = append(rows, TableRow{
			ID:    fmt.Sprintf("r-%d-%d", now.UnixNano()%1000000, ri+1),
			Cells: cells,
		})
	}

	tblTitle := strings.TrimSpace(title)
	if tblTitle == "" {
		tblTitle = "导入表格"
	}
	tbl := ProjectTable{
		Title:      tblTitle,
		X:          math.Round(x),
		Y:          math.Round(y),
		Width:      math.Round(totalW),
		Scale:      1,
		HeaderTint: "paper",
		Columns:    cols,
		Rows:       rows,
	}
	return m.AddTable(tbl)
}

func (m *Manager) appendRowsToTable(tableID string, headers []string, dataRows [][]string, matchByHeader bool) (*ProjectTable, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	var tbl *ProjectTable
	for i := range m.active.Tables {
		if m.active.Tables[i].ID == tableID {
			tbl = &m.active.Tables[i]
			break
		}
	}
	if tbl == nil {
		return nil, fmt.Errorf("未找到目标表格：%s", tableID)
	}

	// Map each imported column index -> existing (or newly appended) TableColumn ID
	colMap := make([]string, len(headers))
	for i, h := range headers {
		mapped := ""
		if matchByHeader {
			for _, ec := range tbl.Columns {
				if strings.EqualFold(strings.TrimSpace(ec.Name), strings.TrimSpace(h)) {
					mapped = ec.ID
					break
				}
			}
		} else if i < len(tbl.Columns) {
			mapped = tbl.Columns[i].ID
		}
		if mapped == "" {
			if i < len(tbl.Columns) && !matchByHeader {
				mapped = tbl.Columns[i].ID
			} else {
				newID := fmt.Sprintf("c-%d-%d", time.Now().UnixNano()%1000000, i+1)
				tbl.Columns = append(tbl.Columns, TableColumn{ID: newID, Name: h, Width: 230})
				for ri := range tbl.Rows {
					if tbl.Rows[ri].Cells == nil {
						tbl.Rows[ri].Cells = map[string]TableCell{}
					}
					tbl.Rows[ri].Cells[newID] = TableCell{}
				}
				mapped = newID
			}
		}
		colMap[i] = mapped
	}

	now := time.Now()
	for ri, dr := range dataRows {
		cells := make(map[string]TableCell, len(tbl.Columns))
		for _, ec := range tbl.Columns {
			cells[ec.ID] = TableCell{}
		}
		for ci, colID := range colMap {
			if ci < len(dr) {
				cells[colID] = buildCellFromText(dr[ci])
			}
		}
		tbl.Rows = append(tbl.Rows, TableRow{
			ID:    fmt.Sprintf("r-%d-%d", now.UnixNano()%1000000, ri+1),
			Cells: cells,
		})
	}

	ts := now.Format(time.RFC3339)
	tbl.UpdatedAt = ts
	m.active.UpdatedAt = ts
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	cp := *tbl
	return &cp, nil
}

// SetTableCellImage writes an image asset into a table cell atomically, creating a new column when targetColID is empty.
func (m *Manager) SetTableCellImage(tableID, rowID, targetColID, newColName, imageAsset string) (*ProjectTable, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, "", errors.New("no active project")
	}
	var tbl *ProjectTable
	for i := range m.active.Tables {
		if m.active.Tables[i].ID == tableID {
			tbl = &m.active.Tables[i]
			break
		}
	}
	if tbl == nil {
		return nil, "", fmt.Errorf("未找到表格：%s", tableID)
	}

	colID := strings.TrimSpace(targetColID)
	colExists := false
	if colID != "" {
		for _, c := range tbl.Columns {
			if c.ID == colID {
				colExists = true
				break
			}
		}
	}
	if !colExists {
		name := strings.TrimSpace(newColName)
		if name == "" {
			name = "AI 成图"
		}
		// Reuse an existing column with the exact same name if one was already created by an earlier row in the batch
		for _, c := range tbl.Columns {
			if strings.TrimSpace(c.Name) == name {
				colID = c.ID
				colExists = true
				break
			}
		}
		if !colExists {
			colID = fmt.Sprintf("c-ai-%d", time.Now().UnixNano()%1000000)
			tbl.Columns = append(tbl.Columns, TableColumn{
				ID:    colID,
				Name:  name,
				Width: 280,
			})
			tbl.Width = math.Max(tbl.Width, math.Min(1900, float64(len(tbl.Columns))*260))
			for ri := range tbl.Rows {
				if tbl.Rows[ri].Cells == nil {
					tbl.Rows[ri].Cells = map[string]TableCell{}
				}
				if _, ok := tbl.Rows[ri].Cells[colID]; !ok {
					tbl.Rows[ri].Cells[colID] = TableCell{}
				}
			}
		}
	}

	var targetRow *TableRow
	for i := range tbl.Rows {
		if tbl.Rows[i].ID == rowID {
			targetRow = &tbl.Rows[i]
			break
		}
	}
	if targetRow == nil {
		return nil, "", fmt.Errorf("未找到表格行：%s", rowID)
	}
	if targetRow.Cells == nil {
		targetRow.Cells = map[string]TableCell{}
	}
	cell := targetRow.Cells[colID]
	cell.ImageAsset = imageAsset
	targetRow.Cells[colID] = cell

	ts := time.Now().Format(time.RFC3339)
	tbl.UpdatedAt = ts
	m.active.UpdatedAt = ts
	if err := saveProjectFile(m.active); err != nil {
		return nil, "", err
	}
	cp := *tbl
	return &cp, colID, nil
}
