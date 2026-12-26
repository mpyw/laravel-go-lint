package example635

import "go.laravel.com/factory"

type Book struct {
	ID       int64
	AuthorID int64
}

var (
	books   *factory.Factory[Book]
	shelves *factory.Factory[Shelf]
)

type Shelf struct {
	ID    int64
	Books []Book `model:"has_many"`
}

// Book has no ShelfID field.
func _() {
shelves.HasWith(1, books, nil, "books")
}
