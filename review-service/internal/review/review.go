package review

import (
	"errors"
)

var (
	ErrNotFound = errors.New("Not found")
	ErrEmpty    = errors.New("Empty field")
	ErrUnauth   = errors.New("Unauthorized")
)

type Review struct {
	Id       int    `json:"id"`
	Content  string `json:"content"`
	Username string `json:"username"`
	UserId   int    `json:"user_id"`
	BookId   int    `json:"book_id"`
	Likes    int    `json:"likes"`
}

type ReviewList struct {
	Reviews    []Review `json:"reviews"`
	NextCursor int      `json:"next_cursor"`
}

type UserReview struct {
	Id       int    `json:"id"`
	Content  string `json:"content"`
	BookName string `json:"book_name"`
	BookId   int    `json:"book_id"`
	Likes    int    `json:"likes"`
}

type UserReviews struct {
	Reviews    []UserReview `json:"reviews"`
	NextCursor int          `json:"next_cursor"`
}

type Message struct {
	BookId int `json:"book_id"`
}

type BookMessage struct {
	BookId int    `json:"book_id"`
	Name   string `json:"name"`
}
