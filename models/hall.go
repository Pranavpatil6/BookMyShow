package models

type Hall struct {
	Id uint `json:"id"`
	Name string `json:"name"`
	Capacity int  `json:"capacity"`
	Show []Show
}


