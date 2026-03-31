package processor

import (
	"bytes"
	"fmt"
	"log"

	"excel-processor/internal/models"
)

type ProcessResult struct {
	Response  *models.Response
	ExcelData *bytes.Buffer
	Filename  string
}

type ExcelProcessor struct{}

func NewExcelProcessor() *ExcelProcessor {
	return &ExcelProcessor{}
}

func (p *ExcelProcessor) Process(filePath, originalFilename string) (*ProcessResult, error) {
	// Парсим XML
	workbook, err := parseExcelXML(filePath)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга файла: %v", err)
	}

	// Извлекаем данные
	allRows, sheetsInfo := extractRows(workbook)
	if len(allRows) == 0 {
		return nil, fmt.Errorf("не удалось извлечь данные из файла")
	}

	// Преобразуем в DataFrame
	standardHeaders := []string{"Автор", "Ошибка", "Количество", "Процент", "Сумма"}
	df := convertToDataFrame(allRows, standardHeaders)

	// Фильтруем строки с числовыми данными
	df = filterDataRowsLikeFlask(df, standardHeaders)

	// Очищаем числовые колонки
	df, stats := cleanNumericColumns(df, standardHeaders)

	// Удаляем дубликаты
	before := len(df)
	df = removeDuplicates(df)
	duplicatesRemoved := before - len(df)

	// Удаляем строки с нулевой суммой
	df = removeZeroSumRows(df)

	// Создаем превью
	preview := createPreview(df, 10)

	// Сохраняем в Excel
	excelData, err := saveToExcel(df, standardHeaders)
	if err != nil {
		log.Printf("Ошибка сохранения Excel: %v", err)
		// Не возвращаем ошибку, так как данные уже обработаны
	}

	response := &models.Response{
		Success:           true,
		Filename:          originalFilename,
		TotalRows:         len(df),
		TotalColumns:      len(standardHeaders),
		Sheets:            sheetsInfo,
		DuplicatesRemoved: duplicatesRemoved,
		Columns:           standardHeaders,
		Preview:           preview,
		Statistics:        stats,
	}

	return &ProcessResult{
		Response:  response,
		ExcelData: excelData,
		Filename:  originalFilename,
	}, nil
}
