package processor

import (
	"bytes"
	"fmt"

	"github.com/xuri/excelize/v2"
)

func saveToExcel(df []map[string]interface{}, headers []string) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Sheet1"

	// Записываем заголовки
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)

		if header == "Ошибка" {
			style, _ := f.NewStyle(&excelize.Style{
				NumFmt: 49, // текстовый формат
			})
			colLetter := string(rune('A' + i))
			f.SetCellStyle(sheet, fmt.Sprintf("%s2", colLetter), fmt.Sprintf("%s100000", colLetter), style)
		}
	}

	// Записываем данные
	for i, row := range df {
		for j, header := range headers {
			if value, ok := row[header]; ok && value != nil {
				cell, _ := excelize.CoordinatesToCellName(j+1, i+2)

				if header == "Ошибка" {
					f.SetCellStr(sheet, cell, fmt.Sprintf("%v", value))
				} else {
					f.SetCellValue(sheet, cell, value)
				}
			}
		}
	}

	buf := new(bytes.Buffer)
	err := f.Write(buf)
	if err != nil {
		return nil, err
	}

	return buf, nil
}
