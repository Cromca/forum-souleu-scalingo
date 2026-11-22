package dto

type UserDto struct {
	Id       int    `json:"id"`
	Pseudo   string `json:"pseudo"`
	Mail     string `json:"email"`
	CreateAt string `json:"date_inscription"`
	IsAdmin  int    `json:"is_admin"`
	IsBan    int    `json:"is_ban"`
}
