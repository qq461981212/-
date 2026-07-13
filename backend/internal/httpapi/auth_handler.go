package httpapi

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"vip-system/internal/models"
)

type AuthHandler struct {
	deps Dependencies
}

func NewAuthHandler(deps Dependencies) *AuthHandler {
	return &AuthHandler{deps: deps}
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login 门店端登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	var user models.User
	if err := h.deps.DB.Where("username = ? AND is_active = 1", req.Username).First(&user).Error; err != nil {
		Fail(c, CodeUnauthorized, "账号或密码错误")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		Fail(c, CodeUnauthorized, "账号或密码错误")
		return
	}

	// 查询角色 code（用于 RBAC）
	var role models.Role
	_ = h.deps.DB.First(&role, user.RoleID).Error

	// 查询角色权限（用于更细粒度控制）
	var rps []models.RolePermission
	_ = h.deps.DB.Where("role_id = ?", user.RoleID).Find(&rps).Error
	perms := make([]string, 0, len(rps))
	for _, rp := range rps {
		perms = append(perms, rp.PermissionCode)
	}

	claims := jwt.MapClaims{
		"uid":       user.ID,
		"rid":       user.RoleID,
		"role_code": role.Code,
		"perms":     perms,
		"exp":       time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat":       time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(h.deps.JWTSecret)
	if err != nil {
		Fail(c, CodeInternal, "生成 token 失败")
		return
	}

	OK(c, gin.H{
		"token": tokenStr,
		"user": gin.H{
			"id":        user.ID,
			"username":  user.Username,
			"name":      user.Name,
			"role_id":   user.RoleID,
			"role_code": role.Code,
		},
	})
}
