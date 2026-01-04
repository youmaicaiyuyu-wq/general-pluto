package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateMenusRequest request params
type CreateMenusRequest struct {
	ParentID  int64 `json:"parentID" binding:""`
	Name  string `json:"name" binding:""`
	Path  string `json:"path" binding:""`
	Component  string `json:"component" binding:""`
	Title  string `json:"title" binding:""`
	Icon  string `json:"icon" binding:""`
	OrderNum  int `json:"orderNum" binding:""`
	AffixTab  *bool `json:"affixTab" binding:""`
	MenuVisibleWithForbidden  *bool `json:"menuVisibleWithForbidden" binding:""`
}

// UpdateMenusByIDRequest request params
type UpdateMenusByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	ParentID  int64 `json:"parentID" binding:""`
	Name  string `json:"name" binding:""`
	Path  string `json:"path" binding:""`
	Component  string `json:"component" binding:""`
	Title  string `json:"title" binding:""`
	Icon  string `json:"icon" binding:""`
	OrderNum  int `json:"orderNum" binding:""`
	AffixTab  *bool `json:"affixTab" binding:""`
	MenuVisibleWithForbidden  *bool `json:"menuVisibleWithForbidden" binding:""`
}

// MenusObjDetail detail
type MenusObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	ParentID  int64 `json:"parentID"`
	Name  string `json:"name"`
	Path  string `json:"path"`
	Component  string `json:"component"`
	Title  string `json:"title"`
	Icon  string `json:"icon"`
	OrderNum  int `json:"orderNum"`
	AffixTab  *bool `json:"affixTab"`
	MenuVisibleWithForbidden  *bool `json:"menuVisibleWithForbidden"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
}


// CreateMenusReply only for api docs
type CreateMenusReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteMenusByIDReply only for api docs
type DeleteMenusByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateMenusByIDReply only for api docs
type UpdateMenusByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetMenusByIDReply only for api docs
type GetMenusByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		Menus MenusObjDetail `json:"menus"`
	} `json:"data"` // return data
}

// ListMenussRequest request params
type ListMenussRequest struct {
	query.Params
}

// ListMenussReply only for api docs
type ListMenussReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		Menuss []MenusObjDetail `json:"menuss"`
	} `json:"data"` // return data
}
