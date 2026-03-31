package processor

import (
	"excel-processor/internal/models"
)

// Статистика уже обрабатывается в cleaner.go
// Этот файл оставляем для будущего расширения функционала статистики
// Например, можно добавить:
// - Медиану
// - Среднее арифметическое
// - Минимум/максимум
// - Стандартное отклонение

type StatisticsCalculator struct{}

func NewStatisticsCalculator() *StatisticsCalculator {
	return &StatisticsCalculator{}
}

// CalculateMedian вычисляет медиану для числового слайса
func (s *StatisticsCalculator) CalculateMedian(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	// TODO: реализовать при необходимости
	return 0
}

// CalculateAverage вычисляет среднее арифметическое
func (s *StatisticsCalculator) CalculateAverage(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// UpdateStatistics обновляет статистику для колонки
func (s *StatisticsCalculator) UpdateStatistics(stats map[string]models.Statistics, col string, value float64, statType string) {
	if stat, ok := stats[col]; ok {
		stat.Sum += value
		stats[col] = stat
	} else {
		stats[col] = models.Statistics{
			Type: statType,
			Sum:  value,
		}
	}
}
