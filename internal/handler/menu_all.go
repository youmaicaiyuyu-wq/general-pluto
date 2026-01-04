package handler

import (
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"

	"github.com/go-dev-frame/sponge/pkg/gin/middleware"
	"github.com/go-dev-frame/sponge/pkg/gin/response"
	"github.com/go-dev-frame/sponge/pkg/sgorm"

	"github.com/youmaicaiyuyu-wq/general-pluto/internal/database"
	"github.com/youmaicaiyuyu-wq/general-pluto/internal/model"
	"github.com/youmaicaiyuyu-wq/general-pluto/internal/types"
)

var _ MenuAllHandler = (*menuAllHandler)(nil)

// MenuAllHandler defining the handler interface
type MenuAllHandler interface {
	GetAll(c *gin.Context)
}

type menuAllHandler struct{}

// NewMenuAllHandler creating the handler interface
func NewMenuAllHandler() MenuAllHandler {
	return &menuAllHandler{}
}

// GetAll return all menus as routes
// @Summary Menu list
// @Description Get all menus for backend routing
// @Tags menu
// @Produce json
// @Success 200 {array} types.MenuRoute
// @Router /api/menu/all [get]
func (h *menuAllHandler) GetAll(c *gin.Context) {
	ctx := middleware.WrapCtx(c)
	token := extractBearerToken(c.GetHeader("Authorization"))
	if token == "" {
		response.Output(c, http.StatusUnauthorized)
		return
	}

	payload, err := loadToken(ctx, token)
	if err != nil {
		response.Output(c, http.StatusInternalServerError)
		return
	}
	if payload == nil {
		response.Output(c, http.StatusUnauthorized)
		return
	}

	db := database.GetDB().WithContext(ctx)

	menus, err := listAllMenus(db)
	if err != nil {
		response.Output(c, http.StatusInternalServerError)
		return
	}

	routes := buildMenuTree(menus)
	response.Success(c, routes)
}

func listAllMenus(db *sgorm.DB) ([]*model.Menus, error) {
	var menus []*model.Menus
	err := db.Order("order_num asc, id asc").Find(&menus).Error
	if err != nil {
		return nil, err
	}
	return menus, nil
}

func buildMenuTree(menus []*model.Menus) []*types.MenuRoute {
	if len(menus) == 0 {
		return []*types.MenuRoute{}
	}

	nodes := make(map[uint64]*types.MenuRoute, len(menus))
	for _, menu := range menus {
		route := menuToRoute(menu)
		nodes[menu.ID] = route
	}

	orderedMenus := append([]*model.Menus{}, menus...)
	sort.Slice(orderedMenus, func(i, j int) bool {
		if orderedMenus[i].OrderNum == orderedMenus[j].OrderNum {
			return orderedMenus[i].ID < orderedMenus[j].ID
		}
		return orderedMenus[i].OrderNum < orderedMenus[j].OrderNum
	})

	var roots []*types.MenuRoute
	for _, menu := range orderedMenus {
		node := nodes[menu.ID]
		if menu.ParentID == 0 {
			roots = append(roots, node)
			continue
		}

		parent, ok := nodes[uint64(menu.ParentID)]
		if !ok {
			roots = append(roots, node)
			continue
		}
		parent.Children = append(parent.Children, node)
	}

	return roots
}

func menuToRoute(menu *model.Menus) *types.MenuRoute {
	return &types.MenuRoute{
		Name:      menu.Name,
		Path:      menu.Path,
		Component: menu.Component,
		Meta: types.MenuMeta{
			Title:                    menu.Title,
			Icon:                     menu.Icon,
			Order:                    menu.OrderNum,
			AffixTab:                 tinyBoolValue(menu.AffixTab),
			MenuVisibleWithForbidden: tinyBoolValue(menu.MenuVisibleWithForbidden),
		},
	}
}

func tinyBoolValue(value *sgorm.TinyBool) bool {
	if value == nil {
		return false
	}
	return bool(*value)
}
