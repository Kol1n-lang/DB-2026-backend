package user

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"MyStartApp/internal/domain"
	"MyStartApp/internal/infrastructure/jwt"
	myHttp "MyStartApp/internal/transport/http"
	"MyStartApp/internal/usecase/user"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type UserUseCase interface {
	Register(ctx context.Context, input user.RegisterInput) error
	Login(ctx context.Context, input user.LoginInput) (string, string, error)
	RefreshTokens(ctx context.Context, refreshToken string) (string, string, error)
	GetMe(ctx context.Context, userID uuid.UUID) (*domain.UserWithProfile, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error
}

type Handler struct {
	useCase  UserUseCase
	validate *validator.Validate
	jwtSvc   *jwt.JWTService
}

func NewHandler(useCase UserUseCase, validate *validator.Validate, jwtSvc *jwt.JWTService) *Handler {
	return &Handler{
		useCase:  useCase,
		validate: validate,
		jwtSvc:   jwtSvc,
	}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/users/register", h.Register).Methods("POST")
	router.HandleFunc("/api/v1/users/login", h.Login).Methods("POST")
	router.HandleFunc("/api/v1/users/refresh", h.Refresh).Methods("POST")
	router.HandleFunc("/api/v1/users/me", h.GetMe).Methods("GET")
	router.HandleFunc("/api/v1/users/me", h.DeleteUser).Methods("DELETE")

}

// Register godoc
// @Summary      Register user
// @Description  Creates a new user with the given nickname and password.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request body user.RegisterReq true "Registration payload"
// @Success      201  "user created"
// @Failure      400  {object} myHttp.ErrorResp "invalid request body"
// @Failure      500  {object} myHttp.ErrorResp "internal server error"
// @Failure      409  {object} myHttp.ErrorResp "user with this nickname already exists"
// @Router       /users/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		myHttp.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req RegisterReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		myHttp.Error(w, http.StatusBadRequest, "validation failed: "+err.Error())
		return
	}

	input := user.RegisterInput{
		Nickname: req.Nickname,
		Password: req.Password,
	}

	if err := h.useCase.Register(r.Context(), input); err != nil {
		if errors.Is(err, user.ErrUserAlreadyExists) {
			myHttp.Error(w, http.StatusConflict, err.Error())
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// Login godoc
// @Summary      Login user
// @Description  Returns an access/refresh token pair for valid credentials.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request body user.LoginReq true "Credentials"
// @Success      200  {object} user.AuthResp "tokens issued"
// @Failure      400  {object} myHttp.ErrorResp "invalid request body"
// @Failure      401  {object} myHttp.ErrorResp "invalid credentials"
// @Failure      500  {object} myHttp.ErrorResp "internal server error"
// @Router       /users/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		myHttp.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req LoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		myHttp.Error(w, http.StatusBadRequest, "validation failed: "+err.Error())
		return
	}

	input := user.LoginInput{
		Nickname: req.Nickname,
		Password: req.Password,
	}

	accessToken, refreshToken, err := h.useCase.Login(r.Context(), input)
	if err != nil {
		if errors.Is(err, user.ErrInvalidCredentials) {
			myHttp.Error(w, http.StatusUnauthorized, err.Error())
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	myHttp.JSON(w, http.StatusOK, AuthResp{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

// GetMe godoc
// @Summary      Get current user
// @Description  Returns the current user and the linked artist profile (if any).
// @Tags         users
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object} user.UserMeResp "user data"
// @Failure      401  {object} myHttp.ErrorResp "missing authorization header"
// @Failure      401  {object} myHttp.ErrorResp "invalid authorization header format"
// @Failure      401  {object} myHttp.ErrorResp "invalid or expired token"
// @Failure      500  {object} myHttp.ErrorResp "failed to get user info"
// @Router       /users/me [get]
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("X-Access-Token")
	if authHeader == "" {
		myHttp.Error(w, http.StatusUnauthorized, "missing authorization header")
		return
	}

	userID, err := h.jwtSvc.ExtractUserIDFromAccessToken(authHeader)
	if err != nil {
		myHttp.Error(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	userWithProfile, err := h.useCase.GetMe(r.Context(), userID)
	if err != nil {
		myHttp.Error(w, http.StatusInternalServerError, "failed to get user info")
		return
	}

	response := UserMeResp{
		ID:        userWithProfile.ID,
		Nickname:  userWithProfile.Nickname,
		CreatedAt: userWithProfile.CreatedAt,
		UpdatedAt: userWithProfile.UpdatedAt,
	}

	if userWithProfile.Artist != nil {
		response.Artist = &ArtistInfo{
			ID:          userWithProfile.Artist.ID,
			AvatarURL:   userWithProfile.Artist.AvatarURL,
			AudioURL:    userWithProfile.Artist.AudioURL,
			Description: userWithProfile.Artist.Description,
			Genres:      userWithProfile.Artist.Genres,
			CreatedAt:   userWithProfile.Artist.CreatedAt,
			UpdatedAt:   userWithProfile.Artist.UpdatedAt,
		}
	}

	myHttp.JSON(w, http.StatusOK, response)
}

// DeleteUser godoc
// @Summary      Delete current user
// @Description  Deletes the user identified by the access token.
// @Tags         users
// @Security     ApiKeyAuth
// @Success      204  "user deleted"
// @Failure      401  {object} myHttp.ErrorResp "missing authorization header"
// @Failure      401  {object} myHttp.ErrorResp "invalid authorization header format"
// @Failure      401  {object} myHttp.ErrorResp "invalid or expired token"
// @Failure      404  {object} myHttp.ErrorResp "user not found"
// @Failure      500  {object} myHttp.ErrorResp "failed to delete user"
// @Router       /users/me [delete]
func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("X-Access-Token")
	if authHeader == "" {
		myHttp.Error(w, http.StatusUnauthorized, "missing authorization header")
		return
	}

	userID, err := h.jwtSvc.ExtractUserIDFromAccessToken(authHeader)
	if err != nil {
		myHttp.Error(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	err = h.useCase.DeleteUser(r.Context(), userID)
	if err != nil {
		if errors.Is(err, errors.New("user not found")) {
			myHttp.Error(w, http.StatusNotFound, err.Error())
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to delete user")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type RefreshReq struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// Refresh godoc
// @Summary      Refresh tokens
// @Description  Exchanges a refresh token for a new access/refresh token pair.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request body user.RefreshReq true "Refresh token"
// @Success      200  {object} user.AuthResp "tokens refreshed"
// @Failure      400  {object} myHttp.ErrorResp "invalid request body"
// @Failure      401  {object} myHttp.ErrorResp "invalid or expired refresh token"
// @Failure      500  {object} myHttp.ErrorResp "internal server error"
// @Router       /users/refresh [post]
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {

	var req RefreshReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fmt.Printf("[REFRESH] Ошибка декодирования body: %v\n", err)
		myHttp.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	fmt.Printf("[REFRESH] Получен refresh_token: %s...\n", req.RefreshToken[:20]+"...")

	if err := h.validate.Struct(req); err != nil {
		fmt.Printf("[REFRESH] Ошибка валидации: %v\n", err)
		myHttp.Error(w, http.StatusBadRequest, "validation failed: "+err.Error())
		return
	}

	fmt.Println("[REFRESH] Валидация пройдена, вызываем useCase.RefreshTokens()")

	accessToken, refreshToken, err := h.useCase.RefreshTokens(r.Context(), req.RefreshToken)
	if err != nil {
		fmt.Printf("[REFRESH] Ошибка обновления: %v\n", err)
		myHttp.Error(w, http.StatusUnauthorized, err.Error())
		return
	}

	fmt.Println("[REFRESH] Токены успешно обновлены, возвращаем ответ")

	myHttp.JSON(w, http.StatusOK, AuthResp{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}
