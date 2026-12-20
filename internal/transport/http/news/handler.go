package news

import (
	"io"
	"net/http"
	"strconv"

	"MyStartApp/internal/infrastructure/jwt"
	"MyStartApp/internal/pkg/file"
	myHttp "MyStartApp/internal/transport/http"
	newsUseCase "MyStartApp/internal/usecase/news"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type Handler struct {
	useCase  newsUseCase.NewsUseCase
	validate *validator.Validate
	jwtSvc   *jwt.JWTService
}

func NewHandler(useCase newsUseCase.NewsUseCase, validate *validator.Validate, jwtSvc *jwt.JWTService) *Handler {
	return &Handler{
		useCase:  useCase,
		validate: validate,
		jwtSvc:   jwtSvc,
	}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/news", h.CreateNews).Methods("POST")
	router.HandleFunc("/api/v1/news", h.GetPublishedNews).Methods("GET")
	router.HandleFunc("/api/v1/news/my", h.GetMyNews).Methods("GET")
	router.HandleFunc("/api/v1/news/{id}", h.GetNewsByID).Methods("GET")
	router.HandleFunc("/api/v1/news/{id}/publish", h.PublishNews).Methods("POST")
	router.HandleFunc("/api/v1/news/{id}", h.UpdateNews).Methods("PATCH")
	router.HandleFunc("/api/v1/news/{id}", h.DeleteNews).Methods("DELETE")
}

// CreateNews godoc
// @Summary      Create news
// @Description  Creates a news post for the current artist. Requires multipart/form-data due to image/audio uploads.
// @Tags         news
// @Accept       multipart/form-data
// @Produce      json
// @Security     ApiKeyAuth
// @Param        title    formData string true  "News title"
// @Param        content  formData string true  "News content"
// @Param        image    formData file   false "Image file"
// @Param        audio    formData file   false "Audio file"
// @Success      201      {object} newsUseCase.NewsOutput "news created"
// @Failure      400      {object} myHttp.ErrorResp "failed to parse form data / title and content are required / failed to read image or audio file"
// @Failure      401      {object} myHttp.ErrorResp "missing authorization header / invalid or expired token"
// @Failure      404      {object} myHttp.ErrorResp "artist profile not found"
// @Failure      500      {object} myHttp.ErrorResp "failed to create news: ..."
// @Router       /news [post]
func (h *Handler) CreateNews(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("X-Access-Token")
	if authHeader == "" {
		myHttp.Error(w, http.StatusUnauthorized, "missing authorization header")
		return
	}

	tokenString := authHeader

	userID, err := h.jwtSvc.ExtractUserIDFromAccessToken(tokenString)
	if err != nil {
		myHttp.Error(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	err = r.ParseMultipartForm(32 << 20)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "failed to parse form data")
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")

	if title == "" || content == "" {
		myHttp.Error(w, http.StatusBadRequest, "title and content are required")
		return
	}

	imageFile, imageHeader, err := r.FormFile("image")
	var imageData []byte
	var imageExt string

	if err == nil {
		defer imageFile.Close()
		imageData, err = io.ReadAll(imageFile)
		if err != nil {
			myHttp.Error(w, http.StatusBadRequest, "failed to read image file")
			return
		}
		imageExt = file.GetFileExtension(imageHeader)
	}

	audioFile, audioHeader, err := r.FormFile("audio")
	var audioData []byte
	var audioExt string

	if err == nil {
		defer audioFile.Close()
		audioData, err = io.ReadAll(audioFile)
		if err != nil {
			myHttp.Error(w, http.StatusBadRequest, "failed to read audio file")
			return
		}
		audioExt = file.GetFileExtension(audioHeader)
	}

	input := newsUseCase.CreateNewsInput{
		UserID:   userID,
		Title:    title,
		Content:  content,
		Image:    imageData,
		ImageExt: imageExt,
		Audio:    audioData,
		AudioExt: audioExt,
	}

	newsResp, err := h.useCase.CreateNews(r.Context(), input)
	if err != nil {
		if err.Error() == "artist profile not found" {
			myHttp.Error(w, http.StatusNotFound, "artist profile not found")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to create news: "+err.Error())
		return
	}

	myHttp.JSON(w, http.StatusCreated, newsResp)
}

// UpdateNews godoc
// @Summary      Update news
// @Description  Updates an existing news post. Requires multipart/form-data.
// @Tags         news
// @Accept       multipart/form-data
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id       path     string true  "News ID (UUID)"
// @Param        title    formData string true  "News title"
// @Param        content  formData string true  "News content"
// @Param        image    formData file   false "New image file"
// @Param        audio    formData file   false "New audio file"
// @Success      200      {object} newsUseCase.NewsOutput "news updated"
// @Failure      400      {object} myHttp.ErrorResp "invalid news id format / failed to parse form data / title and content are required / cannot edit news in current status"
// @Failure      401      {object} myHttp.ErrorResp "missing authorization header / invalid or expired token"
// @Failure      403      {object} myHttp.ErrorResp "you don't have permission to edit this news"
// @Failure      404      {object} myHttp.ErrorResp "artist profile not found / news not found"
// @Failure      500      {object} myHttp.ErrorResp "failed to update news: ..."
// @Router       /news/{id} [patch]
func (h *Handler) UpdateNews(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	newsIDStr := vars["id"]

	newsID, err := uuid.Parse(newsIDStr)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid news id format")
		return
	}

	authHeader := r.Header.Get("X-Access-Token")
	if authHeader == "" {
		myHttp.Error(w, http.StatusUnauthorized, "missing authorization header")
		return
	}

	tokenString := authHeader

	userID, err := h.jwtSvc.ExtractUserIDFromAccessToken(tokenString)
	if err != nil {
		myHttp.Error(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	err = r.ParseMultipartForm(32 << 20)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "failed to parse form data")
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")

	if title == "" || content == "" {
		myHttp.Error(w, http.StatusBadRequest, "title and content are required")
		return
	}

	imageFile, imageHeader, err := r.FormFile("image")
	var imageData []byte
	var imageExt string

	if err == nil {
		defer imageFile.Close()
		imageData, err = io.ReadAll(imageFile)
		if err != nil {
			myHttp.Error(w, http.StatusBadRequest, "failed to read image file")
			return
		}
		imageExt = file.GetFileExtension(imageHeader)
	}

	audioFile, audioHeader, err := r.FormFile("audio")
	var audioData []byte
	var audioExt string

	if err == nil {
		defer audioFile.Close()
		audioData, err = io.ReadAll(audioFile)
		if err != nil {
			myHttp.Error(w, http.StatusBadRequest, "failed to read audio file")
			return
		}
		audioExt = file.GetFileExtension(audioHeader)
	}

	input := newsUseCase.UpdateNewsInput{
		UserID:   userID,
		NewsID:   newsID,
		Title:    title,
		Content:  content,
		Image:    imageData,
		ImageExt: imageExt,
		Audio:    audioData,
		AudioExt: audioExt,
	}

	newsResp, err := h.useCase.UpdateNews(r.Context(), input)
	if err != nil {
		if err.Error() == "artist profile not found" {
			myHttp.Error(w, http.StatusNotFound, "artist profile not found")
			return
		}
		if err.Error() == "news not found" {
			myHttp.Error(w, http.StatusNotFound, "news not found")
			return
		}
		if err.Error() == "you don't have permission to edit this news" {
			myHttp.Error(w, http.StatusForbidden, "you don't have permission to edit this news")
			return
		}
		if err.Error() == "cannot edit news in current status" {
			myHttp.Error(w, http.StatusBadRequest, "cannot edit news in current status")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to update news: "+err.Error())
		return
	}

	myHttp.JSON(w, http.StatusOK, newsResp)
}

// DeleteNews godoc
// @Summary      Delete news
// @Description  Deletes a news post owned by the current artist.
// @Tags         news
// @Security     ApiKeyAuth
// @Param        id path string true "News ID (UUID)"
// @Success      204 "news deleted"
// @Failure      400 {object} myHttp.ErrorResp "invalid news id format"
// @Failure      401 {object} myHttp.ErrorResp "missing authorization header / invalid or expired token"
// @Failure      403 {object} myHttp.ErrorResp "you don't have permission to delete this news"
// @Failure      404 {object} myHttp.ErrorResp "artist profile not found / news not found"
// @Failure      500 {object} myHttp.ErrorResp "failed to delete news: ..."
// @Router       /news/{id} [delete]
func (h *Handler) DeleteNews(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	newsIDStr := vars["id"]

	newsID, err := uuid.Parse(newsIDStr)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid news id format")
		return
	}

	authHeader := r.Header.Get("X-Access-Token")
	if authHeader == "" {
		myHttp.Error(w, http.StatusUnauthorized, "missing authorization header")
		return
	}

	tokenString := authHeader

	userID, err := h.jwtSvc.ExtractUserIDFromAccessToken(tokenString)
	if err != nil {
		myHttp.Error(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	err = h.useCase.DeleteNews(r.Context(), userID, newsID)
	if err != nil {
		if err.Error() == "artist profile not found" {
			myHttp.Error(w, http.StatusNotFound, "artist profile not found")
			return
		}
		if err.Error() == "news not found" {
			myHttp.Error(w, http.StatusNotFound, "news not found")
			return
		}
		if err.Error() == "you don't have permission to delete this news" {
			myHttp.Error(w, http.StatusForbidden, "you don't have permission to delete this news")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to delete news: "+err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetPublishedNews godoc
// @Summary      Get published news
// @Description  Returns a paginated list of published news.
// @Tags         news
// @Produce      json
// @Param        limit  query int false "Limit" default(20)
// @Param        offset query int false "Offset" default(0)
// @Success      200 {array}  newsUseCase.NewsListOutput "list of published news"
// @Failure      500 {object} myHttp.ErrorResp "failed to get news"
// @Router       /news [get]
func (h *Handler) GetPublishedNews(w http.ResponseWriter, r *http.Request) {
	limit := 20
	offset := 0

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	result, err := h.useCase.GetPublishedNews(r.Context(), limit, offset)
	if err != nil {
		myHttp.Error(w, http.StatusInternalServerError, "failed to get news")
		return
	}

	myHttp.JSON(w, http.StatusOK, result)
}

// GetMyNews godoc
// @Summary      Get my news
// @Description  Returns a paginated list of news belonging to the current artist.
// @Tags         news
// @Produce      json
// @Security     ApiKeyAuth
// @Param        limit  query int false "Limit" default(20)
// @Param        offset query int false "Offset" default(0)
// @Success      200 {array}  newsUseCase.NewsListOutput "list of my news"
// @Failure      401 {object} myHttp.ErrorResp "missing authorization header / invalid or expired token"
// @Failure      404 {object} myHttp.ErrorResp "artist profile not found"
// @Failure      500 {object} myHttp.ErrorResp "failed to get news"
// @Router       /news/my [get]
func (h *Handler) GetMyNews(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("X-Access-Token")
	if authHeader == "" {
		myHttp.Error(w, http.StatusUnauthorized, "missing authorization header")
		return
	}

	tokenString := authHeader

	userID, err := h.jwtSvc.ExtractUserIDFromAccessToken(tokenString)
	if err != nil {
		myHttp.Error(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	limit := 20
	offset := 0

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	result, err := h.useCase.GetMyNews(r.Context(), userID, limit, offset)
	if err != nil {
		if err.Error() == "artist profile not found" {
			myHttp.Error(w, http.StatusNotFound, "artist profile not found")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to get news")
		return
	}

	myHttp.JSON(w, http.StatusOK, result)
}

// GetNewsByID godoc
// @Summary      Get news by ID
// @Description  Returns a single news post. Drafts and other unpublished statuses are accessible only by their owner.
// @Tags         news
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id path string true "News ID (UUID)"
// @Success      200 {object} newsUseCase.NewsOutput "news data"
// @Failure      400 {object} myHttp.ErrorResp "invalid news id format"
// @Failure      401 {object} myHttp.ErrorResp "missing authorization header / invalid or expired token (for unpublished news)"
// @Failure      403 {object} myHttp.ErrorResp "you don't have permission to view this news"
// @Failure      404 {object} myHttp.ErrorResp "news not found"
// @Failure      500 {object} myHttp.ErrorResp "failed to get news"
// @Router       /news/{id} [get]
func (h *Handler) GetNewsByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	newsIDStr := vars["id"]

	newsID, err := uuid.Parse(newsIDStr)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid news id format")
		return
	}

	news, err := h.useCase.GetNewsByID(r.Context(), newsID)
	if err != nil {
		if err.Error() == "news not found" {
			myHttp.Error(w, http.StatusNotFound, "news not found")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to get news")
		return
	}

	if news.Status != "PUBLISHED" {
		authHeader := r.Header.Get("X-Access-Token")
		if authHeader == "" {
			myHttp.Error(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		tokenString := authHeader

		userID, err := h.jwtSvc.ExtractUserIDFromAccessToken(tokenString)
		if err != nil {
			myHttp.Error(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		artist, err := h.useCase.GetArtistByUserID(r.Context(), userID)
		if err != nil || artist.ID != news.ArtistID {
			myHttp.Error(w, http.StatusForbidden, "you don't have permission to view this news")
			return
		}
	}

	myHttp.JSON(w, http.StatusOK, news)
}

// PublishNews godoc
// @Summary      Publish news
// @Description  Transitions a news post from DRAFT to PUBLISHED status.
// @Tags         news
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id path string true "News ID (UUID)"
// @Success      200 {object} newsUseCase.NewsOutput "news published"
// @Failure      400 {object} myHttp.ErrorResp "invalid news id format / news must be in DRAFT status to publish"
// @Failure      401 {object} myHttp.ErrorResp "missing authorization header / invalid or expired token"
// @Failure      403 {object} myHttp.ErrorResp "you don't have permission to publish this news"
// @Failure      404 {object} myHttp.ErrorResp "artist profile not found / news not found"
// @Failure      500 {object} myHttp.ErrorResp "failed to publish news: ..."
// @Router       /news/{id}/publish [post]
func (h *Handler) PublishNews(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	newsIDStr := vars["id"]

	newsID, err := uuid.Parse(newsIDStr)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid news id format")
		return
	}

	authHeader := r.Header.Get("X-Access-Token")
	if authHeader == "" {
		myHttp.Error(w, http.StatusUnauthorized, "missing authorization header")
		return
	}

	tokenString := authHeader

	userID, err := h.jwtSvc.ExtractUserIDFromAccessToken(tokenString)
	if err != nil {
		myHttp.Error(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	newsResp, err := h.useCase.PublishNews(r.Context(), userID, newsID)
	if err != nil {
		if err.Error() == "artist profile not found" {
			myHttp.Error(w, http.StatusNotFound, "artist profile not found")
			return
		}
		if err.Error() == "news not found" {
			myHttp.Error(w, http.StatusNotFound, "news not found")
			return
		}
		if err.Error() == "you don't have permission to publish this news" {
			myHttp.Error(w, http.StatusForbidden, "you don't have permission to publish this news")
			return
		}
		if err.Error() == "news must be in DRAFT status to publish" {
			myHttp.Error(w, http.StatusBadRequest, "news must be in DRAFT status to publish")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to publish news: "+err.Error())
		return
	}

	myHttp.JSON(w, http.StatusOK, newsResp)
}
