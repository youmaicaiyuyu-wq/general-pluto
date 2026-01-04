package types

// LoginRequest request params
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginReply response data
type LoginReply struct {
	AccessToken string `json:"accessToken"`
}

// RefreshReply response data
type RefreshReply struct {
	Data   string `json:"data"`
	Status int    `json:"status"`
}

// UserInfoReply response data
type UserInfoReply struct {
	UserID   string   `json:"userId"`
	Username string   `json:"username"`
	RealName string   `json:"realName"`
	Avatar   string   `json:"avatar"`
	Roles    []string `json:"roles"`
	Desc     string   `json:"desc"`
	HomePath string   `json:"homePath"`
	Token    string   `json:"token"`
}

// MenuMeta menu meta data
type MenuMeta struct {
	Title                    string `json:"title"`
	Icon                     string `json:"icon,omitempty"`
	Order                    int    `json:"order"`
	AffixTab                 bool   `json:"affixTab"`
	MenuVisibleWithForbidden bool   `json:"menuVisibleWithForbidden"`
}

// MenuRoute menu route info
type MenuRoute struct {
	Name      string       `json:"name"`
	Path      string       `json:"path"`
	Component string       `json:"component"`
	Meta      MenuMeta     `json:"meta"`
	Children  []*MenuRoute `json:"children,omitempty"`
}
