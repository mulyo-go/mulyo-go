package controller

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mulyo-go/framework/auth"
	"github.com/mulyo-go/framework/helper"
	"github.com/mulyo-go/framework/validation"
	model "mulyo-go/Module/Sample/Model"
	controllers "mulyo-go/app/Http/Controllers"
)

// ProductController demonstrates HMVC CRUD + server-side DataTable protected by auth.Require().
type ProductController struct {
	controllers.BaseController

	_ struct{} `route:"data-table" method:"POST"`
	_ struct{} `route:"store" method:"POST"`
	_ struct{} `route:"update" method:"POST"`
	_ struct{} `route:"delete" method:"POST"`
}

// Middlewares protects every action in ProductController with Web Session authentication.
func (c *ProductController) Middlewares() []gin.HandlerFunc {
	return []gin.HandlerFunc{
		auth.Require("/auth/login"),
	}
}

type productPayload struct {
	ID       int64   `form:"id" json:"id"`
	SKU      string  `form:"sku" json:"sku" validate:"required,min=2,max=64"`
	Name     string  `form:"name" json:"name" validate:"required,min=2,max=180"`
	Category string  `form:"category" json:"category" validate:"required,max=100"`
	Price    float64 `form:"price" json:"price" validate:"gte=0"`
	Stock    int     `form:"stock" json:"stock" validate:"gte=0"`
	Status   string  `form:"status" json:"status" validate:"required,oneof=active inactive"`
}

func (c *ProductController) Index(ctx *gin.Context) {
	var total, activeCount, outOfStock int64
	var categories []string
	db := c.DB()
	if db != nil {
		db.Table("products").Where("deleted_at IS NULL").Count(&total)
		db.Table("products").Where("deleted_at IS NULL AND status = ?", "active").Count(&activeCount)
		db.Table("products").Where("deleted_at IS NULL AND stock <= 0").Count(&outOfStock)
		db.Table("products").Where("deleted_at IS NULL").Distinct().Order("category ASC").Pluck("category", &categories)
	}
	if len(categories) == 0 {
		categories = []string{"Hardware", "Accessories", "Display", "Audio", "Storage", "Workspace", "General"}
	}

	c.Render(ctx, "Sample/View/Product/Index", gin.H{
		"Title":       "Products CRUD & DataTable",
		"TotalCount":  total,
		"ActiveCount": activeCount,
		"OutOfStock":  outOfStock,
		"Categories":  categories,
	})
}

func (c *ProductController) DataTable(ctx *gin.Context) {
	query := c.DB().Table("products").
		Select("products.id, products.sku, products.name, products.category, products.price, products.stock, products.status, products.created_at, products.updated_at").
		Where("products.deleted_at IS NULL")

	dt := helper.NewDataTable(query, ctx).
		WithSearch([]string{"products.sku", "products.name", "products.category", "products.status"}).
		WithSort(map[string]string{"products.id": "DESC"})

	var rows []model.Product
	resp, err := dt.Build(&rows)
	if err != nil {
		helper.ResponseServerError(ctx, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, resp)
}

func (c *ProductController) Store(ctx *gin.Context) {
	var req productPayload
	if _, ok := validation.Validate(ctx, &req); !ok {
		return
	}
	req.SKU = strings.ToUpper(strings.TrimSpace(req.SKU))

	if !validation.Unique(c.DB(), "products", "sku", req.SKU) {
		helper.ResponseValidation(ctx, map[string]string{"sku": "SKU sudah digunakan."})
		return
	}

	now := time.Now()
	item := model.Product{
		SKU:       req.SKU,
		Name:      strings.TrimSpace(req.Name),
		Category:  strings.TrimSpace(req.Category),
		Price:     req.Price,
		Stock:     req.Stock,
		Status:    req.Status,
		CreatedAt: &now,
		UpdatedAt: &now,
	}
	if err := c.DB().Create(&item).Error; err != nil {
		helper.ResponseServerError(ctx, "Gagal menyimpan produk: "+err.Error())
		return
	}
	helper.ResponseCreated(ctx, "Produk berhasil ditambahkan.", item)
}

func (c *ProductController) Update(ctx *gin.Context) {
	var req productPayload
	if _, ok := validation.Validate(ctx, &req); !ok {
		return
	}
	if req.ID <= 0 {
		helper.ResponseBadRequest(ctx, "ID produk tidak valid.")
		return
	}
	req.SKU = strings.ToUpper(strings.TrimSpace(req.SKU))

	if !validation.Unique(c.DB(), "products", "sku", req.SKU, req.ID) {
		helper.ResponseValidation(ctx, map[string]string{"sku": "SKU sudah digunakan oleh produk lain."})
		return
	}

	now := time.Now()
	res := c.DB().Table("products").Where("id = ? AND deleted_at IS NULL", req.ID).Updates(map[string]any{
		"sku":        req.SKU,
		"name":       strings.TrimSpace(req.Name),
		"category":   strings.TrimSpace(req.Category),
		"price":      req.Price,
		"stock":      req.Stock,
		"status":     req.Status,
		"updated_at": now,
	})
	if res.Error != nil {
		helper.ResponseServerError(ctx, "Gagal memperbarui produk: "+res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		helper.ResponseNotFound(ctx, "Produk tidak ditemukan.")
		return
	}
	helper.ResponseSuccess(ctx, "Produk berhasil diperbarui.", req)
}

func (c *ProductController) Delete(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.PostForm("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.ResponseBadRequest(ctx, "ID produk tidak valid.")
		return
	}
	now := time.Now()
	res := c.DB().Table("products").Where("id = ? AND deleted_at IS NULL", id).Update("deleted_at", now)
	if res.Error != nil {
		helper.ResponseServerError(ctx, "Gagal menghapus produk.")
		return
	}
	if res.RowsAffected == 0 {
		helper.ResponseNotFound(ctx, "Produk tidak ditemukan.")
		return
	}
	helper.ResponseSuccess(ctx, "Produk berhasil dihapus.", gin.H{"id": id})
}
