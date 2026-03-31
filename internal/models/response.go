package models

type SheetInfo struct {
	Name string `json:"name"`
	Rows int    `json:"rows"`
}

type Statistics struct {
	Type string  `json:"type"`
	Sum  float64 `json:"sum"`
}

type Response struct {
	Success           bool                  `json:"success"`
	Filename          string                `json:"filename"`
	TotalRows         int                   `json:"total_rows"`
	TotalColumns      int                   `json:"total_columns"`
	Sheets            []SheetInfo           `json:"sheets"`
	DuplicatesRemoved int                   `json:"duplicates_removed"`
	Columns           []string              `json:"columns"`
	Preview           []map[string]any      `json:"preview"`
	Statistics        map[string]Statistics `json:"statistics"`
	Error             string                `json:"error,omitempty"`
	TaskID            string                `json:"task_id,omitempty"`
}
