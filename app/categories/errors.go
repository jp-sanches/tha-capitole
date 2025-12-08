package categories

import "errors"

var (
    ErrCodeRequired     = errors.New("code is required")
    ErrNameRequired     = errors.New("name is required")
    ErrCategoryExists   = errors.New("category with this code already exists")
    ErrCategoryNotFound = errors.New("category not found")
)