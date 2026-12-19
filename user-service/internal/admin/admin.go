package admin

import "user-service/internal/user"

type UserList struct {
	Users      []user.User `json:"users"`
	NextCursor int         `json:"next_cursor"`
}
