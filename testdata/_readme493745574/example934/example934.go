package example934

import "go.laravel.com/model"

type Land struct{ ID int64 }

func tableFromConfig() string { return "lands" }

var _ = model.Query[Land]().Where("lands.whatever", "=", 1)

func (Land) TableName() string {
	return tableFromConfig()
}
