package entity

type Pagination struct {
	Total       int64 `json:"total"`
	Limit       int64 `json:"limit"`
	Page        int64 `json:"page"`
	Offset      int64 `json:"offset"`
	CurrentPage int64 `json:"current_page"`
	LastPage    int64 `json:"last_page"`
	TotalPage   int64 `json:"total_page"`
}
