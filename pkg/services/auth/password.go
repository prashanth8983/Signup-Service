package auth

import (
	"errors"
	"signup-service/pkg/consts"
	"signup-service/pkg/dto/auth"
	"signup-service/pkg/dto/common"
	"signup-service/pkg/services/utils/exception"

	"github.com/gin-gonic/gin"
)

func ForgotPassword(c *gin.Context) (interface{}, *common.ResponseError) {
	var req auth.ForgotPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	// TODO: Send password reset email via Supabase

	return &auth.ForgotPasswordResponse{
		Message: "Password reset email sent",
	}, nil
}

func ResetPassword(c *gin.Context) (interface{}, *common.ResponseError) {
	var req auth.ResetPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	// TODO: Validate token and reset password via Supabase

	return gin.H{"message": "Password reset successfully"}, nil
}

func ValidateToken(c *gin.Context) (interface{}, *common.ResponseError) {
	token := c.Param("token")
	if token == "" {
		return exception.ThrowCustom(consts.ValidationException,
			errors.New("token required"), "", false)
	}

	// TODO: Validate password setup token from Supabase

	return &auth.ValidateTokenResponse{
		Valid:     true,
		Email:     "user@example.com",
		FirstName: "John",
		LastName:  "Doe",
	}, nil
}

func SetupPassword(c *gin.Context) (interface{}, *common.ResponseError) {
	var req auth.SetupPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	// TODO: Set password in Supabase and clear setup token

	return gin.H{"message": "Password set successfully"}, nil
}
