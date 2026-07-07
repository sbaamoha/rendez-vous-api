package doctors

type CatalogServiceInput struct {
	Name  string  `json:"name" binding:"required,max=255"`
	Price float64 `json:"price" binding:"required,min=0"`
}

type UpdateCatalogRequest struct {
	Skills   []string              `json:"skills"`
	Services []CatalogServiceInput `json:"services"`
}

type CatalogResponse struct {
	Skills   []string     `json:"skills"`
	Services []ServiceRef `json:"services"`
}
