package service

import (
	"time"

	"github.com/limes-cloud/kratosx/model"
)

func modelBase(id uint32) model.BaseModel {
	now := time.Now().Unix()
	return model.BaseModel{Id: id, CreatedAt: now, UpdatedAt: now}
}
