package domain

type ProcessResult struct {
    RowsCount int     `json:"rows_count"`
    Sum       float64 `json:"sum,omitempty"`
    Message   string  `json:"message,omitempty"`
}

type Processor interface {
    // Process returns result or error
    Process(path string, params map[string]string) (ProcessResult, error)
}