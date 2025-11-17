package auth

import (
	"errors"
	"signup-service/pkg/configs/supabase"
	"signup-service/pkg/consts"
	"signup-service/pkg/dto/auth"
	"signup-service/pkg/dto/common"
	m_user "signup-service/pkg/models/user/m_user"
	"signup-service/pkg/services/utils/exception"
	"signup-service/pkg/services/utils/jwt"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func SignupCandidate(c *gin.Context) (interface{}, *common.ResponseError) {
	var req auth.SignupCandidateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	// Check if user already exists
	exists, err := m_user.Exists(req.Email)
	if err != nil {
		return exception.Throw(err)
	}
	if exists {
		return exception.ThrowCustom(consts.AlreadyExistsException,
			errors.New("user with this email already exists"), "", false)
	}

	// Create Supabase auth user
	authUser, err := supabase.SignUp(req.Email, req.Password, map[string]interface{}{
		"first_name": req.FirstName,
		"last_name":  req.LastName,
		"role":       "candidate",
	})
	if err != nil {
		return exception.Throw(err)
	}

	// Create MongoDB user profile
	user := &m_user.User{
		ID:               primitive.NewObjectID(),
		SupabaseUserID:   authUser.ID,
		Email:            req.Email,
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		Role:             "candidate",
		Phone:            req.Phone,
		ProfileCompleted: false,
	}

	if err := m_user.Create(user); err != nil {
		return exception.Throw(err)
	}

	// Update Supabase user_infos with mongo_id
	if err := supabase.UpdateUserInfo(authUser.ID, user.ID.Hex()); err != nil {
		// Log error but don't fail - can be updated later
	}

	// Generate JWT token
	accessToken, err := jwt.Generate(authUser.ID, req.Email, "candidate")
	if err != nil {
		return exception.Throw(err)
	}

	return &auth.SignupResponse{
		AccessToken:  accessToken,
		RefreshToken: "", // Will be handled by Supabase
		User: auth.UserDTO{
			ID:        user.ID.Hex(),
			Email:     req.Email,
			FirstName: req.FirstName,
			LastName:  req.LastName,
			Role:      "candidate",
		},
	}, nil
}

func SignupCompany(c *gin.Context) (interface{}, *common.ResponseError) {
	var req auth.SignupCompanyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	// Check if user already exists
	exists, err := m_user.Exists(req.Email)
	if err != nil {
		return exception.Throw(err)
	}
	if exists {
		return exception.ThrowCustom(consts.AlreadyExistsException,
			errors.New("user with this email already exists"), "", false)
	}

	// Create Supabase auth user
	authUser, err := supabase.SignUp(req.Email, req.Password, map[string]interface{}{
		"first_name":   req.FirstName,
		"last_name":    req.LastName,
		"role":         "company",
		"company_name": req.CompanyName,
	})
	if err != nil {
		return exception.Throw(err)
	}

	// Create MongoDB user profile
	user := &m_user.User{
		ID:               primitive.NewObjectID(),
		SupabaseUserID:   authUser.ID,
		Email:            req.Email,
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		Role:             "company",
		ProfileCompleted: false,
	}

	if err := m_user.Create(user); err != nil {
		return exception.Throw(err)
	}

	// Update Supabase user_infos
	if err := supabase.UpdateUserInfo(authUser.ID, user.ID.Hex()); err != nil {
		// Log error but don't fail
	}

	// Generate JWT
	accessToken, err := jwt.Generate(authUser.ID, req.Email, "company")
	if err != nil {
		return exception.Throw(err)
	}

	return &auth.SignupResponse{
		AccessToken:  accessToken,
		RefreshToken: "",
		User: auth.UserDTO{
			ID:        user.ID.Hex(),
			Email:     req.Email,
			FirstName: req.FirstName,
			LastName:  req.LastName,
			Role:      "company",
		},
	}, nil
}

func SignupRecruiter(c *gin.Context) (interface{}, *common.ResponseError) {
	token := c.Param("token")
	if token == "" {
		return exception.ThrowCustom(consts.ValidationException,
			errors.New("invitation token required"), "", false)
	}

	var req auth.SignupRecruiterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	// TODO: Validate invitation token with company-service via gRPC

	// Check if user already exists
	exists, err := m_user.Exists(req.Email)
	if err != nil {
		return exception.Throw(err)
	}
	if exists {
		return exception.ThrowCustom(consts.AlreadyExistsException,
			errors.New("user with this email already exists"), "", false)
	}

	// Create Supabase auth user
	authUser, err := supabase.SignUp(req.Email, req.Password, map[string]interface{}{
		"first_name": req.FirstName,
		"last_name":  req.LastName,
		"role":       "recruiter",
	})
	if err != nil {
		return exception.Throw(err)
	}

	// Create MongoDB user profile
	user := &m_user.User{
		ID:               primitive.NewObjectID(),
		SupabaseUserID:   authUser.ID,
		Email:            req.Email,
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		Role:             "recruiter",
		Phone:            req.Phone,
		ProfileCompleted: false,
	}

	if err := m_user.Create(user); err != nil {
		return exception.Throw(err)
	}

	// Update Supabase user_infos
	if err := supabase.UpdateUserInfo(authUser.ID, user.ID.Hex()); err != nil {
		// Log error but don't fail
	}

	// TODO: Call company-service to approve membership via gRPC

	// Generate JWT
	accessToken, err := jwt.Generate(authUser.ID, req.Email, "recruiter")
	if err != nil {
		return exception.Throw(err)
	}

	return &auth.SignupResponse{
		AccessToken:  accessToken,
		RefreshToken: "",
		User: auth.UserDTO{
			ID:        user.ID.Hex(),
			Email:     req.Email,
			FirstName: req.FirstName,
			LastName:  req.LastName,
			Role:      "recruiter",
		},
	}, nil
}
