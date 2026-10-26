package handlers

type PageRequest struct {
	Limit  int `form:"limit,default=20" binding:"min=1,max=100"`
	Offset int `form:"offset,default=0" binding:"min=0"`
}

type PageResponse[T any] struct {
	TotalCount int `json:"total_count"`
	Items      []T `json:"items"`
}
