package types

import (
	"fmt"

	"justcallmesu.com/golang-base/internal/common/apperror"
)

type QueryParams struct {
	Search     string   `form:"search"`
	SortDir    string   `form:"sortDir"`
	SortBy     string   `form:"sortBy"`
	IncludeIDs []string `form:"includeIds[]" binding:"omitempty,max=50,dive,uuid"` // Optional Field to include specific IDs in the query results
	ExcludeIDs []string `form:"excludeIds[]" binding:"omitempty,max=50,dive,uuid"` // Optional Field to exclude specific IDs from the query results
	Limit      int      `form:"limit" binding:"min=1"`
}

type PaginationQueryParams struct {
	QueryParams
	Page     int `form:"page" binding:"min=1"`
	PageSize int `form:"pageSize" binding:"min=1,max=100"`
}

func NewPaginationQueryParams() PaginationQueryParams {
	return PaginationQueryParams{
		QueryParams: QueryParams{
			Search:     "",
			SortDir:    "DESC",
			SortBy:     "createdAt",
			IncludeIDs: []string{},
			ExcludeIDs: []string{},
			Limit:      10,
		},
		Page:     1,
		PageSize: 10,
	}
}

func (query *PaginationQueryParams) ValidateIDFilters() error {
	includedIDs := make(map[string]struct{}, len(query.IncludeIDs))

	for _, id := range query.IncludeIDs {
		includedIDs[id] = struct{}{}
	}

	for _, id := range query.ExcludeIDs {
		if _, exists := includedIDs[id]; exists {
			return apperror.BadRequest(fmt.Sprintf("%s exists in both includeIds and excludeIds", id))
		}
	}

	return nil
}
