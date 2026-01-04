package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"time"
)

type Menus struct {
	ID                       uint64          `gorm:"column:id;type:bigint(20);primary_key;AUTO_INCREMENT" json:"id"`
	ParentID                 int64           `gorm:"column:parent_id;type:bigint(20);default:0" json:"parentID"`
	Name                     string          `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Path                     string          `gorm:"column:path;type:varchar(255);not null" json:"path"`
	Component                string          `gorm:"column:component;type:varchar(255);not null" json:"component"`
	Title                    string          `gorm:"column:title;type:varchar(64);not null" json:"title"`
	Icon                     string          `gorm:"column:icon;type:varchar(64)" json:"icon"`
	OrderNum                 int             `gorm:"column:order_num;type:int(11);default:0" json:"orderNum"`
	AffixTab                 *sgorm.TinyBool `gorm:"column:affix_tab;type:tinyint(1);default:0" json:"affixTab"`
	MenuVisibleWithForbidden *sgorm.TinyBool `gorm:"column:menu_visible_with_forbidden;type:tinyint(1);default:0" json:"menuVisibleWithForbidden"`
	CreatedAt                *time.Time      `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt                *time.Time      `gorm:"column:updated_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"updatedAt"`
}

// MenusColumnNames Whitelist for custom query fields to prevent sql injection attacks
var MenusColumnNames = map[string]bool{
	"id":                          true,
	"parent_id":                   true,
	"name":                        true,
	"path":                        true,
	"component":                   true,
	"title":                       true,
	"icon":                        true,
	"order_num":                   true,
	"affix_tab":                   true,
	"menu_visible_with_forbidden": true,
	"created_at":                  true,
	"updated_at":                  true,
}


