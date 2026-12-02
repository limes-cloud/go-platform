package dbs

import "time"

func offset(page, pageSize uint32) int {
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	return int((page - 1) * pageSize)
}

func setCreateTimes(createdAt, updatedAt *int64) {
	if *createdAt == 0 {
		*createdAt = time.Now().Unix()
	}
	if *updatedAt == 0 {
		*updatedAt = *createdAt
	}
}
