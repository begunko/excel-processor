package processor

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func convertToDataFrame(rows [][]string, headers []string) []map[string]interface{} {
	df := make([]map[string]interface{}, 0)

	for _, row := range rows {
		if len(row) == 0 {
			continue
		}

		rowMap := make(map[string]interface{})
		for i, header := range headers {
			if i < len(row) {
				val := row[i]
				if val != "" {
					rowMap[header] = val
				} else {
					rowMap[header] = nil
				}
			} else {
				rowMap[header] = nil
			}
		}

		// Проверяем, что строка не пустая
		hasData := false
		for _, v := range rowMap {
			if v != nil {
				hasData = true
				break
			}
		}

		if hasData {
			df = append(df, rowMap)
		}
	}

	return df
}

func filterDataRowsLikeFlask(df []map[string]interface{}, headers []string) []map[string]interface{} {
	if len(df) == 0 {
		return df
	}

	numericCols := headers
	if len(headers) >= 3 {
		numericCols = headers[len(headers)-3:]
	}

	filtered := make([]map[string]interface{}, 0)
	for _, row := range df {
		hasNumber := false
		for _, col := range numericCols {
			if val, ok := row[col]; ok && val != nil {
				switch v := val.(type) {
				case float64:
					if v != 0 {
						hasNumber = true
					}
				case int:
					if v != 0 {
						hasNumber = true
					}
				case string:
					cleaned := strings.ReplaceAll(v, ",", ".")
					cleaned = regexp.MustCompile(`[^\d.-]`).ReplaceAllString(cleaned, "")
					if cleaned != "" && cleaned != "-" && cleaned != "." {
						if num, err := strconv.ParseFloat(cleaned, 64); err == nil && num != 0 {
							hasNumber = true
						}
					}
				}
			}
		}
		if hasNumber {
			filtered = append(filtered, row)
		}
	}

	if len(filtered) == 0 {
		return df
	}

	return filtered
}

func removeDuplicates(df []map[string]interface{}) []map[string]interface{} {
	seen := make(map[string]bool)
	result := make([]map[string]interface{}, 0)

	for _, row := range df {
		key := fmt.Sprintf("%v", row)
		if !seen[key] {
			seen[key] = true
			result = append(result, row)
		}
	}

	return result
}

func createPreview(df []map[string]interface{}, limit int) []map[string]interface{} {
	if len(df) < limit {
		return df
	}
	return df[:limit]
}
