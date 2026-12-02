package types

// ListContentCategoryRequest 内容分类列表查询条件。
type ListContentCategoryRequest struct {
	App      string
	Page     uint32
	PageSize uint32
	Name     *string
}

// ListContentRequest 内容列表查询条件。
type ListContentRequest struct {
	App        string
	Page       uint32
	PageSize   uint32
	CategoryID *uint64
	Status     *int32
	Keyword    *string
}
