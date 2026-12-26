package example912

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

func (Post) Featured(
	q *model.Builder[Post],
) *model.Builder[Post] {
	return q.Where("votes", ">=", 100)
}
