package model

import (
	"gorm.io/datatypes"
	"time"
)

type Users struct {
	ID        uint64          `gorm:"column:id;type:bigint(20);primary_key;AUTO_INCREMENT" json:"id"`
	Username  string          `gorm:"column:username;type:varchar(64);not null" json:"username"`
	Password  string          `gorm:"column:password;type:varchar(255);not null" json:"password"`
	RealName  string          `gorm:"column:real_name;type:varchar(64);not null" json:"realName"`
	Avatar    string          `gorm:"column:avatar;type:varchar(255)" json:"avatar"`
	Roles     *datatypes.JSON `gorm:"column:roles;type:json" json:"roles"`
	DescText  string          `gorm:"column:desc_text;type:varchar(255)" json:"descText"`
	HomePath  string          `gorm:"column:home_path;type:varchar(255);default:/analytics" json:"homePath"`
	CreatedAt *time.Time      `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt *time.Time      `gorm:"column:updated_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"updatedAt"`
}

// UsersColumnNames Whitelist for custom query fields to prevent sql injection attacks
var UsersColumnNames = map[string]bool{
	"id":         true,
	"username":   true,
	"password":   true,
	"real_name":  true,
	"avatar":     true,
	"roles":      true,
	"desc_text":  true,
	"home_path":  true,
	"created_at": true,
	"updated_at": true,
}


