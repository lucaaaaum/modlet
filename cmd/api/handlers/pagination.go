package handlers

type PageRequest struct {
	Limit  int `query:"limit" default:"20" minimum:"1" maximum:"100" doc:"Maximum number of items to return"`
	Offset int `query:"offset" default:"0" minimum:"0" doc:"Number of items to skip"`
}

type PageBody[T any] struct {
	TotalCount int `json:"total_count" doc:"Number of items across all pages"`
	Items      []T `json:"items"`
}

type PageResponse[T any] struct {
	Body PageBody[T]
}
