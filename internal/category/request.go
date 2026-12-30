package category

type CreateRequest struct {
	Name        string `json:"name" validate:"required,min=3,max=50"`
	Description string `json:"description" validate:"max=255"`
	ParentID    *int64 `json:"parentId"`
}

type ListRequset struct {
	Page  int `json:"page" validate:"numeric,gte=0"`
	Limit int `json:"limit" validate:"numeric,gte=0"`
}

type UpdateRequest struct {
	Name        string `json:"name" validate:"required,min=3,max=50"`
	Description string `json:"description" validate:"max=255"`
	ParentID    *int64 `josn:"parentId"`
}
