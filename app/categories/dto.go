package categories

type CreateCategoryRequest struct {
    Code string `json:"code"`
    Name string `json:"name"`
}

func (r *CreateCategoryRequest) Validate() error {
    if r.Code == "" {
        return ErrCodeRequired
    }
    if r.Name == "" {
        return ErrNameRequired
    }
    return nil
}