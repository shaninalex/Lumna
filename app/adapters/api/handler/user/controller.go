package user

import (
	"errors"
	"io"
	"net/mail"
	"strings"

	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/core/errs"
	"gitlab.com/shaninalex/lumna/app/core/secure"
	authContract "gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/identity/contract"
)

var (
	ErrPasswordsDoesNotMatch = errs.Define(errs.KindValidation, "PASSWORDS_MISMATCH", "passwords does not match")
	ErrPasswordToWeak        = errs.Define(errs.KindValidation, "PASSWORD_TOO_WEAK", "password too weak")
)

func Register(resolve core.Resolve, router *gin.RouterGroup, verifier authContract.PasswordVerifier, cookies httpx.CookieConfig) {
	router.GET("/me", handleMe(resolve))
	router.PATCH("", handleUpdateMe(resolve))
	router.POST("/change-password", handleChangePassword(resolve, verifier, cookies))
	router.POST("/delete-account", handleDeleteAccount(resolve, cookies))
}

func handleMe(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, ok := actor.From(c.Request.Context())
		if !ok {
			httpx.Fail(c, httpx.ErrAuthRequired)
			return
		}
		identity, err := contract.AskGetProfile(c.Request.Context(), resolve(), contract.GetProfile{IdentityID: a.IdentityID})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		httpx.Success(c, profileDTO{
			ID:       identity.ID,
			Email:    identity.Email,
			FullName: identity.FullName,
			Active:   identity.Active,
		})
	}
}

func handleChangePassword(resolve core.Resolve, verifier authContract.PasswordVerifier, cookies httpx.CookieConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, ok := actor.From(c.Request.Context())
		if !ok {
			httpx.Fail(c, httpx.ErrAuthRequired)
			return
		}

		data, err := httpx.BindPayload(c, changePasswordDTO{})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		securePassword := secure.Secret(data.Password)
		if verifier.Verify(securePassword) < 4 {
			httpx.Fail(c, ErrPasswordToWeak)
			return
		}

		ok, err = contract.ExecPasswordChange(c.Request.Context(), resolve(), contract.PasswordChange{
			IdentityId:      a.IdentityID,
			CurrentPassword: secure.Secret(data.CurrentPassword),
			Password:        securePassword,
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		if !ok {
			httpx.Fail(c, errors.New("password was not changed"))
			return
		}

		if a.SessionID > 0 {
			rotated, err := authContract.ExecRotateSession(c.Request.Context(), resolve(), authContract.RotateSession{
				IP:          c.ClientIP(),
				UserAgent:   c.Request.UserAgent(),
				ElevateSudo: true,
			})
			if err != nil {
				httpx.Fail(c, err)
				return
			}
			httpx.SetSession(c, cookies, rotated.Token, rotated.Duration)
		}

		httpx.Success(c, true)
	}
}

func handleUpdateMe(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, ok := actor.From(c.Request.Context())
		if !ok {
			httpx.Fail(c, httpx.ErrAuthRequired)
			return
		}

		data, err := httpx.BindPayload(c, accountChangeDTO{})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		data.Email = strings.ToLower(data.Email)

		_, err = mail.ParseAddress(data.Email)
		if err != nil {
			httpx.Fail(c, httpx.Invalid(err))
			return
		}
		identity, err := contract.ExecAccountChange(c.Request.Context(), resolve(), contract.AccountChange{
			IdentityID: a.IdentityID,
			Email:      data.Email,
			FullName:   data.FullName,
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		httpx.Success(c, profileDTO{
			ID:       identity.ID,
			Email:    identity.Email,
			FullName: identity.FullName,
			Active:   identity.Active,
		})
	}
}

func handleDeleteAccount(resolve core.Resolve, cookies httpx.CookieConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, ok := actor.From(c.Request.Context())
		if !ok {
			httpx.Fail(c, httpx.ErrAuthRequired)
			return
		}

		var data deleteAccountDTO
		if c.Request.Body != nil {
			if err := c.ShouldBindJSON(&data); err != nil && !errors.Is(err, io.EOF) {
				httpx.Fail(c, httpx.Invalid(err))
				return
			}
		}

		ok, err := contract.ExecAccountDelete(c.Request.Context(), resolve(), contract.AccountDelete{
			IdentityID:      a.IdentityID,
			CurrentPassword: secure.Secret(data.CurrentPassword),
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		if !ok {
			httpx.Fail(c, errors.New("account was not deleted"))
			return
		}

		httpx.ClearSession(c, cookies)
		httpx.Success(c, map[string]any{"deleted": true})
	}
}
