package controllers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mulyo-go/framework/config"
	"github.com/mulyo-go/framework/gbr"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// BaseController provides common helpers for all HMVC controllers.
type BaseController struct {
	Ctx        *gin.Context
	Module     string
	Controller string
	Action     string
}

func (b *BaseController) SetRequestContext(c *gin.Context, module, controller, action string) {
	b.Ctx = c
	b.Module = module
	b.Controller = controller
	b.Action = action
}

func (b *BaseController) AllowMethod(c *gin.Context, methods []string) bool {
	allowed := make(map[string]struct{}, len(methods))
	for _, m := range methods {
		allowed[strings.ToUpper(m)] = struct{}{}
	}
	if _, ok := allowed[c.Request.Method]; !ok {
		c.Status(http.StatusMethodNotAllowed)
		return false
	}
	return true
}

func (b *BaseController) JSON(c *gin.Context, status int, data interface{}) {
	c.JSON(status, data)
}

func (b *BaseController) Render(c *gin.Context, name string, data gin.H) {
	if data == nil {
		data = gin.H{}
	}
	if _, ok := data["AppName"]; !ok {
		data["AppName"] = config.Env("APP_NAME", "Mulyo Go")
	}
	gbr.Render(c, name, data)
}

func (b *BaseController) RenderWithLayout(c *gin.Context, name string, layout string, data gin.H) {
	if data == nil {
		data = gin.H{}
	}
	if _, ok := data["AppName"]; !ok {
		data["AppName"] = config.Env("APP_NAME", "Mulyo Go")
	}
	gbr.RenderWithLayout(c, name, layout, data)
}

func (b *BaseController) Redirect(c *gin.Context, location string, status int) {
	c.Redirect(status, location)
}

func (b *BaseController) DB() *gorm.DB {
	db := config.DefaultDB()
	if db == nil {
		return nil
	}
	if b.Ctx == nil || b.Ctx.Request == nil {
		return db
	}
	req := b.Ctx.Request
	ctx := config.WithRequestInfo(req.Context(), config.RequestInfo{
		Method:     req.Method,
		URL:        req.URL.RequestURI(),
		Module:     b.Module,
		Controller: b.Controller,
		Action:     b.Action,
	})
	return db.WithContext(ctx)
}

func (b *BaseController) DBConnection(name string) *gorm.DB {
	db := config.DB(name)
	if db == nil {
		return nil
	}
	if b.Ctx == nil || b.Ctx.Request == nil {
		return db
	}
	req := b.Ctx.Request
	ctx := config.WithRequestInfo(req.Context(), config.RequestInfo{
		Method:     req.Method,
		URL:        req.URL.RequestURI(),
		Module:     b.Module,
		Controller: b.Controller,
		Action:     b.Action,
	})
	return db.WithContext(ctx)
}

func (b *BaseController) Cache() config.CacheStore {
	return config.Cache
}

func (b *BaseController) Redis() *redis.Client {
	return config.RedisClient
}
