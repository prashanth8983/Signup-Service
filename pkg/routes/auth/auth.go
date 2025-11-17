package auth

import (
	"net/http"
	"signup-service/pkg/consts"
	"signup-service/pkg/dto/common"
	services "signup-service/pkg/services/auth"
	"signup-service/pkg/services/utils/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Route(route *gin.Engine) {
	auth := route.Group("/auth/v1")
	{
		auth.POST("/signup/candidate", wrap(services.SignupCandidate))
		auth.POST("/signup/company", wrap(services.SignupCompany))
		auth.POST("/signup/recruiter/:token", wrap(services.SignupRecruiter))
		auth.POST("/login", wrap(services.Login))
		auth.POST("/logout", wrap(services.Logout))
		auth.POST("/refresh", wrap(services.Refresh))
		auth.POST("/forgot-password", wrap(services.ForgotPassword))
		auth.POST("/reset-password", wrap(services.ResetPassword))
		auth.GET("/me", wrap(services.GetMe))
	}

	setup := route.Group("/setup/v1")
	{
		setup.GET("/validate-token/:token", wrap(services.ValidateToken))
		setup.POST("/password", wrap(services.SetupPassword))
	}
}

func wrap(f func(c *gin.Context) (interface{}, *common.ResponseError)) gin.HandlerFunc {
	return func(c *gin.Context) {
		lg := logger.Logger(logger.WithCorrelationId(c))
		resp, err := f(c)

		if err != nil {
			lg.Error(err.Exception.Error(),
				zap.String("exceptionName", err.ExceptionName),
				zap.String("sessionId", err.SessionId),
				zap.Bool("updateStatus", err.UpdateStatus),
				zap.Stack("stack"))

			message := consts.DEFAULT
			errCode := consts.ERROR_SERVER
			httpCode := http.StatusInternalServerError

			switch err.ExceptionName {
			case consts.ValidationException:
				message = consts.VALIDATION_FAILED
				errCode = consts.ERROR_VALIDATION
				httpCode = http.StatusBadRequest

			case consts.InvalidParameterException:
				message = consts.INVALID_PAGINATION
				errCode = consts.ERROR_VALIDATION
				httpCode = http.StatusBadRequest

			case consts.UnauthorizedException:
				message = consts.UNAUTHORIZED
				errCode = consts.ERROR_UNAUTHORIZED
				httpCode = http.StatusUnauthorized

			case consts.NotFoundException:
				message = consts.NOT_FOUND
				errCode = consts.ERROR_NOT_FOUND
				httpCode = http.StatusNotFound

			case consts.AlreadyExistsException:
				message = consts.ALREADY_EXISTS
				errCode = consts.ERROR_EXISTS
				httpCode = http.StatusConflict

			default:
				message = consts.DEFAULT
				errCode = consts.ERROR_SERVER
				httpCode = http.StatusInternalServerError
			}

			c.JSON(httpCode, common.HttpErrorResponse{
				Error: errCode,
				Status: common.StatusResponse{
					Msg:   message,
					Error: true,
				},
			})
		} else {
			c.JSON(http.StatusOK, common.HttpResponse{
				Payload: resp,
				Status: common.StatusResponse{
					Msg:   "",
					Error: false,
				},
			})
		}
	}
}
