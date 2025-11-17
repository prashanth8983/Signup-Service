package auth

import (
	"errors"
	"signup-service/pkg/consts"
	"signup-service/pkg/dto/auth"
	"signup-service/pkg/dto/common"
	m_user "signup-service/pkg/models/user/m_user"
	"signup-service/pkg/services/utils/exception"
	"signup-service/pkg/services/utils/jwt"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) (interface{}, *common.ResponseError) {
	var req auth.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	// Get user from MongoDB
	user, err := m_user.GetByEmail(req.Email)
	if err != nil {
		return exception.ThrowCustom(consts.UnauthorizedException,
			errors.New("invalid email or password"), "", false)
	}

	// TODO: Validate password with Supabase
	// For now, we'll skip password validation (implement proper auth flow)

	// Generate JWT
	accessToken, err := jwt.Generate(user.SupabaseUserID, user.Email, user.Role)
	if err != nil {
		return exception.Throw(err)
	}

	return &auth.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: "", // Handled by Supabase
		User: auth.UserDTO{
			ID:        user.ID.Hex(),
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Role:      user.Role,
		},
	}, nil
}

func Logout(c *gin.Context) (interface{}, *common.ResponseError) {
	// TODO: Implement logout (invalidate token, call Supabase)
	return gin.H{"message": "Logged out successfully"}, nil
}

func Refresh(c *gin.Context) (interface{}, *common.ResponseError) {
	var req auth.RefreshRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	// TODO: Validate refresh token with Supabase and generate new access token

	return &auth.RefreshResponse{
		AccessToken:  "new_access_token",
		RefreshToken: req.RefreshToken,
	}, nil
}

func GetMe(c *gin.Context) (interface{}, *common.ResponseError) {
	// Get user from JWT token in Authorization header
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return exception.ThrowCustom(consts.UnauthorizedException,
			errors.New("missing authorization header"), "", false)
	}

	// Extract token (remove "Bearer " prefix)
	token := authHeader
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		token = authHeader[7:]
	}

	// Validate JWT
	claims, err := jwt.Validate(token)
	if err != nil {
		return exception.ThrowCustom(consts.UnauthorizedException, err, "", false)
	}

	// Get user from MongoDB
	user, err := m_user.GetBySupabaseID(claims.UserID)
	if err != nil {
		return exception.ThrowCustom(consts.NotFoundException,
			errors.New("user not found"), "", false)
	}

	return &auth.UserDTO{
		ID:        user.ID.Hex(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      user.Role,
	}, nil
}
