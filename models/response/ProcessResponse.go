package response

type ProcessResponseDto struct {
	RowsProcessed int `json:"rows_processed"`
	ExecutionTime int `json:"execution_time_ms"`
}
