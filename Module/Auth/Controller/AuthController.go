package controller

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mulyo-go/framework/auth"
	"github.com/mulyo-go/framework/helper"
	"github.com/mulyo-go/framework/validation"
	controllers "mulyo-go/app/Http/Controllers"
)

// AuthController handles web authentication (Login, Register, Logout).
type AuthController struct {
	controllers.BaseController
}

type loginInput struct {
	Email    string `form:"email" json:"email" validate:"required,email"`
	Password string `form:"password" json:"password" validate:"required"`
}

type registerInput struct {
	Name     string `form:"name" json:"name" validate:"required,min=2,max=150"`
	Email    string `form:"email" json:"email" validate:"required,email"`
	Password string `form:"password" json:"password" validate:"required,min=6"`
}

func (c *AuthController) Login(ctx *gin.Context) {
	if ctx.Request.Method == http.MethodGet {
		if auth.Check(ctx) {
			ctx.Redirect(http.StatusFound, "/sample/product")
			return
		}
		c.Render(ctx, "Auth/View/Login", gin.H{
			"Title": "Sign In",
		})
		return
	}

	var req loginInput
	if _, ok := validation.Validate(ctx, &req); !ok {
		return
	}

	if _, err := auth.Attempt(ctx, c.DB(), req.Email, req.Password); err != nil {
		helper.ResponseRedirectBack(ctx, "/auth/login", "error", err.Error())
		return
	}

	helper.ResponseRedirect(ctx, "/sample/product", "success", "Selamat datang kembali!")
}

func (c *AuthController) Register(ctx *gin.Context) {
	if ctx.Request.Method == http.MethodGet {
		if auth.Check(ctx) {
			ctx.Redirect(http.StatusFound, "/sample/product")
			return
		}
		c.Render(ctx, "Auth/View/Register", gin.H{
			"Title": "Create Account",
		})
		return
	}

	var req registerInput
	if _, ok := validation.Validate(ctx, &req); !ok {
		return
	}

	if !validation.Unique(c.DB(), "users", "email", req.Email) {
		helper.ResponseRedirectBack(ctx, "/auth/register", "error", "Email sudah terdaftar.")
		return
	}

	hashed, err := helper.HashPassword(req.Password)
	if err != nil {
		helper.ResponseRedirectBack(ctx, "/auth/register", "error", "Gagal memproses password.")
		return
	}

	now := time.Now()
	if err := c.DB().Table("users").Create(map[string]any{
		"name":       req.Name,
		"email":      req.Email,
		"password":   hashed,
		"role":       "user",
		"created_at": now,
		"updated_at": now,
	}).Error; err != nil {
		helper.ResponseRedirectBack(ctx, "/auth/register", "error", "Gagal membuat akun.")
		return
	}

	helper.ResponseRedirect(ctx, "/auth/login", "success", "Akun berhasil dibuat, silakan login.")
}

func (c *AuthController) Logout(ctx *gin.Context) {
	auth.Logout(ctx)
	helper.ResponseRedirect(ctx, "/auth/login", "info", "Anda telah logout.")
}
