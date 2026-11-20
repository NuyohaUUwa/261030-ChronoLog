package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	Email   string `json:"email"`
	IsAdmin bool   `json:"is_admin"`
	jwt.RegisteredClaims
}

// GenerateToken 为用户签发 JWT 凭据
func GenerateToken(email string, isAdmin bool, secret string, expiryHours int) (string, error) {
	if expiryHours <= 0 {
		expiryHours = 720
	}
	claims := Claims{
		Email:   email,
		IsAdmin: isAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   email,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expiryHours) * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateToken 解析并验证 JWT
func ValidateToken(tokenStr, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("不支持的签名算法")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("无效的 Token")
}

// AuthMiddleware Gin 认证中间件
func AuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "UNAUTHORIZED",
					"message": "缺少 Authorization 头部",
				},
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "UNAUTHORIZED",
					"message": "Authorization 格式应为 Bearer <token>",
				},
			})
			return
		}

		claims, err := ValidateToken(parts[1], secret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "UNAUTHORIZED",
					"message": "凭据无效或已过期: " + err.Error(),
				},
			})
			return
		}

		c.Set("user_email", claims.Email)
		c.Set("is_admin", claims.IsAdmin)
		c.Next()
	}
}

// AccountStatus 账号状态枚举，用于认证中间件严格区分活跃、停用、缺失与校验异常
type AccountStatus int

const (
	AccountActive AccountStatus = iota
	AccountDisabled
	AccountNotFound
	AccountCheckError
)

// ActiveAccountMiddleware 严格校验账号状态，仅在明确查询成功且处于活跃状态时放行
func ActiveAccountMiddleware(checkFn func(email string) AccountStatus) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := strings.TrimSpace(c.GetString("user_email"))
		if email == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "UNAUTHORIZED",
					"message": "凭据缺少用户身份标识",
				},
			})
			return
		}
		if checkFn == nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": gin.H{
					"code":    "SERVICE_UNAVAILABLE",
					"message": "账号状态校验服务不可用",
				},
			})
			return
		}

		switch checkFn(email) {
		case AccountActive:
			c.Next()
		case AccountDisabled:
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "ACCOUNT_DISABLED",
					"message": "该账号已被管理员停用",
				},
			})
		case AccountNotFound:
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "USER_NOT_FOUND",
					"message": "账号不存在或已被删除",
				},
			})
		default:
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": gin.H{
					"code":    "SERVICE_UNAVAILABLE",
					"message": "账号状态校验失败，请稍后重试",
				},
			})
		}
	}
}

// AdminRequired 管理员权限保护中间件
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, exists := c.Get("is_admin")
		if !exists || !isAdmin.(bool) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "FORBIDDEN",
					"message": "仅管理员可访问此接口",
				},
			})
			return
		}
		c.Next()
	}
}
