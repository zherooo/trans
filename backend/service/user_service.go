package service

import (
	"errors"
	"time"

	"trans/config"
	"trans/dao"
	"trans/model/entity"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// UserService 用户服务
type UserService struct {
	userDAO *dao.UserDAO
}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
	return &UserService{
		userDAO: dao.NewUserDAO(),
	}
}

// Register 用户注册
func (s *UserService) Register(username, password, email string) error {
	// 检查用户名是否已存在
	_, err := s.userDAO.FindByUsername(username)
	if err == nil {
		return errors.New("用户名已存在")
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密失败")
	}

	user := &entity.User{
		Username:     username,
		PasswordHash: string(hashedPassword),
		Email:        email,
	}

	return s.userDAO.Create(user)
}

// Login 用户登录
func (s *UserService) Login(username, password string) (string, error) {
	// 查找用户
	user, err := s.userDAO.FindByUsername(username)
	if err != nil {
		return "", errors.New("用户名或密码错误")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("用户名或密码错误")
	}

	// 生成 JWT Token
	token, err := generateJWTToken(user.ID, user.Username)
	if err != nil {
		return "", errors.New("生成 Token 失败")
	}

	return token, nil
}

// generateJWTToken 生成 JWT Token
func generateJWTToken(userID uint64, username string) (string, error) {
	cfg := config.GlobalConfig.JWT

	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(time.Duration(cfg.ExpireHours) * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.Secret))
}

// ParseJWTToken 解析 JWT Token
func ParseJWTToken(tokenString string) (uint64, string, error) {
	cfg := config.GlobalConfig.JWT

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(cfg.Secret), nil
	})

	if err != nil || !token.Valid {
		return 0, "", errors.New("无效的 Token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, "", errors.New("解析 Claims 失败")
	}

	userID := uint64(claims["user_id"].(float64))
	username := claims["username"].(string)

	return userID, username, nil
}
