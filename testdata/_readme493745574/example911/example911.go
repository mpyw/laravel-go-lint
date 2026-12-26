package example911

import "go.laravel.com/model"

var _ model.Model

type Owner struct {
	ID    int64
	Posts []Post `model:"has_many,scope=Featured"`
}

type Post struct {
	ID    int64
	Votes int64
}
