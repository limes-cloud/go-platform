package types

// ListPlatformRequest 平台列表查询条件。
type ListPlatformRequest struct {
	Page     uint32
	PageSize uint32
	Keyword  *string
	Status   *int32
}
