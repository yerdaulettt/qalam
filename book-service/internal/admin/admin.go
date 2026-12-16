package admin

import "errors"

var ErrEmpty = errors.New("Empty field")

type NewBook struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	AuthorId    int    `json:"author_id"`
	Genres      []int  `json:"genres"`
}

type BookUpdate struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	AuthorId    int    `json:"author_id"`
}

type NewAuthor struct {
	Name    string `json:"name"`
	Surname string `json:"surname"`
	About   string `json:"about"`
}

type BookDeleted struct {
	BookId int `json:"book_id"`
}

type BookEvent struct {
	BookId   int    `json:"book_id"`
	AuthorId int    `json:"author_id"`
	Name     string `json:"name"`
}

type AuthorDeleted struct {
	AuthorId int `json:"author_id"`
}
