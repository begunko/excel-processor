package processor

import (
	"encoding/xml"
	"fmt"
	"os"
	"regexp"
	"strings"

	"excel-processor/internal/models"
)

// Workbook структура для парсинга Excel XML
type Workbook struct {
	XMLName    xml.Name    `xml:"urn:schemas-microsoft-com:office:spreadsheet Workbook"`
	Worksheets []Worksheet `xml:"urn:schemas-microsoft-com:office:spreadsheet Worksheet"`
}

type Worksheet struct {
	XMLName xml.Name `xml:"urn:schemas-microsoft-com:office:spreadsheet Worksheet"`
	Name    string   `xml:"Name,attr"`
	Table   Table    `xml:"urn:schemas-microsoft-com:office:spreadsheet Table"`
}

type Table struct {
	XMLName xml.Name `xml:"urn:schemas-microsoft-com:office:spreadsheet Table"`
	Rows    []Row    `xml:"urn:schemas-microsoft-com:office:spreadsheet Row"`
}

type Row struct {
	XMLName xml.Name `xml:"urn:schemas-microsoft-com:office:spreadsheet Row"`
	Cells   []Cell   `xml:"urn:schemas-microsoft-com:office:spreadsheet Cell"`
}

type Cell struct {
	XMLName xml.Name `xml:"urn:schemas-microsoft-com:office:spreadsheet Cell"`
	Data    Data     `xml:"urn:schemas-microsoft-com:office:spreadsheet Data"`
}

type Data struct {
	XMLName xml.Name `xml:"urn:schemas-microsoft-com:office:spreadsheet Data"`
	Type    string   `xml:"Type,attr"`
	Value   string   `xml:",chardata"`
}

func parseExcelXML(filePath string) (*Workbook, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения файла: %v", err)
	}

	var workbook Workbook

	// Удаляем пространства имен для упрощения парсинга
	re := regexp.MustCompile(`xmlns:[^=]+="[^"]+"`)
	data = re.ReplaceAll(data, []byte{})

	err = xml.Unmarshal(data, &workbook)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга XML: %v", err)
	}

	return &workbook, nil
}

func extractRows(workbook *Workbook) ([][]string, []models.SheetInfo) {
	var allRows [][]string
	var sheetsInfo []models.SheetInfo

	for _, ws := range workbook.Worksheets {
		if len(ws.Table.Rows) == 0 {
			continue
		}

		sheetRows := make([][]string, 0)

		for rowIdx, row := range ws.Table.Rows {
			// Получаем данные ячеек
			rowData := make([]string, len(row.Cells))
			for j, cell := range row.Cells {
				if cell.Data.Value != "" {
					rowData[j] = strings.TrimSpace(cell.Data.Value)
				} else {
					rowData[j] = ""
				}
			}

			// Проверяем, является ли строка заголовком
			if rowIdx == 0 {
				isHeader := false
				for _, cell := range rowData {
					lower := strings.ToLower(cell)
					if strings.Contains(lower, "автор") ||
						strings.Contains(lower, "ошибка") ||
						strings.Contains(lower, "количество") ||
						strings.Contains(lower, "сумма") {
						isHeader = true
						break
					}
				}
				if isHeader {
					continue
				}
			}

			// Пропускаем пустые строки
			emptyRow := true
			for _, cell := range rowData {
				if cell != "" {
					emptyRow = false
					break
				}
			}
			if emptyRow {
				continue
			}

			sheetRows = append(sheetRows, rowData)
		}

		if len(sheetRows) > 0 {
			allRows = append(allRows, sheetRows...)
			sheetsInfo = append(sheetsInfo, models.SheetInfo{
				Name: ws.Name,
				Rows: len(sheetRows),
			})
		}
	}

	return allRows, sheetsInfo
}
