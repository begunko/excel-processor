package processor

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"excel-processor/internal/models"
)

func cleanNumericColumns(df []map[string]interface{}, headers []string) ([]map[string]interface{}, map[string]models.Statistics) {
	stats := make(map[string]models.Statistics)

	for _, row := range df {
		for _, col := range headers {
			colLower := strings.ToLower(col)
			value := row[col]

			if col == "Ошибка" {
				if val, ok := value.(string); ok && val != "" {
					row[col] = val
				} else if value != nil {
					row[col] = fmt.Sprintf("%v", value)
				}
				continue
			}

			if strings.Contains(colLower, "количество") || strings.Contains(colLower, "кол-во") {
				cleaned := cleanToInt(value)
				row[col] = cleaned
				if stat, ok := stats[col]; ok {
					stat.Sum += float64(cleaned)
					stats[col] = stat
				} else {
					stats[col] = models.Statistics{Type: "integer", Sum: float64(cleaned)}
				}
			} else if strings.Contains(colLower, "сумма") {
				cleaned := cleanToFloat(value)
				row[col] = cleaned
				if stat, ok := stats[col]; ok {
					stat.Sum += cleaned
					stats[col] = stat
				} else {
					stats[col] = models.Statistics{Type: "currency", Sum: cleaned}
				}
			} else if strings.Contains(colLower, "процент") || strings.Contains(colLower, "%") {
				cleaned := cleanToFloat(value)
				row[col] = cleaned
				if stat, ok := stats[col]; ok {
					stat.Sum += cleaned
					stats[col] = stat
				} else {
					stats[col] = models.Statistics{Type: "percentage", Sum: cleaned}
				}
			}
		}
	}

	return df, stats
}

func cleanToInt(value interface{}) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		v = strings.TrimSpace(v)
		if v == "" {
			return 0
		}
		re := regexp.MustCompile(`[^\d-]`)
		cleaned := re.ReplaceAllString(v, "")
		if cleaned != "" && cleaned != "-" {
			if val, err := strconv.Atoi(cleaned); err == nil {
				return val
			}
		}
		return 0
	default:
		return 0
	}
}

func cleanToFloat(value interface{}) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		v = strings.TrimSpace(v)
		if v == "" {
			return 0.0
		}
		v = strings.ReplaceAll(v, ",", ".")
		re := regexp.MustCompile(`[^\d.-]`)
		cleaned := re.ReplaceAllString(v, "")
		if cleaned != "" && cleaned != "-" && cleaned != "." {
			if val, err := strconv.ParseFloat(cleaned, 64); err == nil {
				return val
			}
		}
		return 0.0
	default:
		return 0.0
	}
}

func removeZeroSumRows(df []map[string]interface{}) []map[string]interface{} {
	result := make([]map[string]interface{}, 0)
	zeroCount := 0

	for _, row := range df {
		var sum float64
		if val, ok := row["Сумма"]; ok && val != nil {
			switch v := val.(type) {
			case float64:
				sum = v
			case int:
				sum = float64(v)
			case string:
				cleaned := strings.ReplaceAll(v, ",", ".")
				cleaned = regexp.MustCompile(`[^\d.-]`).ReplaceAllString(cleaned, "")
				if cleaned != "" && cleaned != "-" && cleaned != "." {
					if num, err := strconv.ParseFloat(cleaned, 64); err == nil {
						sum = num
					}
				}
			}
		}

		if sum != 0 {
			result = append(result, row)
		} else {
			zeroCount++
		}
	}

	if zeroCount > 0 {
		// log.Printf("Удалено %d строк с нулевой суммой", zeroCount)
	}

	if len(result) == 0 {
		return df
	}

	return result
}
