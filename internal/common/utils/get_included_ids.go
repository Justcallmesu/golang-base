package utils

import (
	"gorm.io/gorm"
	"justcallmesu.com/golang-base/internal/common/types"
)

func PrependPinnedItems[T any](queryParams *types.PaginationQueryParams, paginatedResponse *types.PaginatedResponse[T], queryBuilder *gorm.DB) error {
	var pinnedData []T

	if queryParams.Page != 1 || len(queryParams.IncludeIDs) == 0 {
		return nil
	}

	if err := queryBuilder.Where("id IN ?", queryParams.IncludeIDs).Find(&pinnedData).Error; err != nil {
		return err
	}

	paginatedResponse.Items = append(pinnedData, paginatedResponse.Items...)

	return nil
}
