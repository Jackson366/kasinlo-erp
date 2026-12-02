package inv

import (
	"strings"

	"github.com/gin-gonic/gin"

	"nova-erp/internal/pkg/bind"
	"nova-erp/internal/pkg/errcode"
	"nova-erp/internal/pkg/response"
)

type platformDuplicateCandidates struct {
	Rows []ProductDupRow `json:"rows"`
}

type platformCategoryOptions struct {
	Rows []CategoryOption `json:"rows"`
}

// @Summary 查询商品名称相似的候选记录（最多十条）
// @Tags 开放平台内部接口
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param keyword query string true "商品名称片段，最多 500 字节"
// @Param excludeId query int false "编辑时排除的商品 ID"
// @Success 200 {object} response.Body{data=inv.platformDuplicateCandidates}
// @Failure 400 {object} response.Body
// @Router /internal/open-platform/product-duplicates [get]
func (h *Handler) platformProductDuplicates(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	keyword := strings.TrimSpace(c.Query("keyword"))
	if keyword == "" || len(keyword) > 500 {
		response.Fail(c, errcode.New(errcode.ErrBadRequest, "请输入商品名称片段（最多 500 字节）"))
		return
	}
	id, err := bind.IntQuery(c, "excludeId")
	if err != nil {
		response.Fail(c, err)
		return
	}
	rows, err := h.svc.ProductDuplicates(keyword, id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, platformDuplicateCandidates{Rows: rows})
}

// @Summary 查询启用的商品分类及可选的当前分类
// @Tags 开放平台内部接口
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param currentId query int false "一并返回的当前分类 ID"
// @Success 200 {object} response.Body{data=inv.platformCategoryOptions}
// @Failure 400 {object} response.Body
// @Router /internal/open-platform/product-category-options [get]
func (h *Handler) platformCategoryOptions(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	id, err := bind.IntQuery(c, "currentId")
	if err != nil {
		response.Fail(c, err)
		return
	}
	rows, err := h.svc.CategoryOptions(id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, platformCategoryOptions{Rows: rows})
}
