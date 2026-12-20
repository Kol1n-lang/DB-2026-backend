package artist

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"MyStartApp/internal/infrastructure/jwt"
	"MyStartApp/internal/pkg/file"
	myHttp "MyStartApp/internal/transport/http"
	artistUseCase "MyStartApp/internal/usecase/artist"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type Handler struct {
	useCase  artistUseCase.ArtistUseCase
	validate *validator.Validate
	jwtSvc   *jwt.JWTService
}

func NewHandler(useCase artistUseCase.ArtistUseCase, validate *validator.Validate, jwtSvc *jwt.JWTService) *Handler {
	return &Handler{
		useCase:  useCase,
		validate: validate,
		jwtSvc:   jwtSvc,
	}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/artists/discovery", h.GetDiscoveryArtists).Methods("GET")
	router.HandleFunc("/api/v1/artists", h.CreateArtist).Methods("POST")
	router.HandleFunc("/api/v1/artists", h.UpdateArtist).Methods("PATCH")
	router.HandleFunc("/api/v1/artists", h.DeleteArtist).Methods("DELETE")
	router.HandleFunc("/api/v1/artists/genres", h.GetAllGenres).Methods("GET")
	router.HandleFunc("/api/v1/artists/liked", h.GetLikedArtists).Methods("GET")
	router.HandleFunc("/api/v1/artists/liked-me", h.GetWhoLikedMe).Methods("GET")
	router.HandleFunc("/api/v1/artists/{id}/action", h.ArtistAction).Methods("POST")
	router.HandleFunc("/api/v1/artists/{id}", h.GetArtistByID).Methods("GET")
	router.HandleFunc(
		"/api/v1/artists/{id}/like",
		h.RemoveArtistLike,
	).Methods("DELETE")
}

func (h *Handler) CreateArtist(w http.ResponseWriter, r *http.Request) {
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

	avatarFile, avatarHeader, err := r.FormFile("avatar")
	var avatarData []byte
	var avatarExt string

	if err == nil {
		defer avatarFile.Close()
		avatarData, err = io.ReadAll(avatarFile)
		if err != nil {
			myHttp.Error(w, http.StatusBadRequest, "failed to read avatar file")
			return
		}
		avatarExt = file.GetFileExtension(avatarHeader)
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

	description := r.FormValue("description")

	var genreIDs []uuid.UUID
	genreIDsStr := r.FormValue("genre_ids")
	if genreIDsStr != "" {
		err = json.Unmarshal([]byte(genreIDsStr), &genreIDs)
		if err != nil {
			myHttp.Error(w, http.StatusBadRequest, "invalid genre_ids format")
			return
		}
	}

	input := artistUseCase.CreateArtistInput{
		UserID:      userID,
		Avatar:      avatarData,
		AvatarExt:   avatarExt,
		Audio:       audioData,
		AudioExt:    audioExt,
		Description: description,
		GenreIDs:    genreIDs,
	}

	artistResp, err := h.useCase.CreateArtist(r.Context(), input)
	if err != nil {
		fmt.Println(err)
		if err.Error() == "artist profile already exists" {
			myHttp.Error(w, http.StatusConflict, "artist profile already exists")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to create artist")
		return
	}

	myHttp.JSON(w, http.StatusCreated, artistResp)
}

func (h *Handler) UpdateArtist(w http.ResponseWriter, r *http.Request) {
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

	avatarFile, avatarHeader, err := r.FormFile("avatar")
	var avatarData []byte
	var avatarExt string

	if err == nil {
		defer avatarFile.Close()
		avatarData, err = io.ReadAll(avatarFile)
		if err != nil {
			myHttp.Error(w, http.StatusBadRequest, "failed to read avatar file")
			return
		}
		avatarExt = file.GetFileExtension(avatarHeader)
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

	description := r.FormValue("description")
	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}

	var genreIDs []uuid.UUID
	genreIDsStr := r.FormValue("genre_ids")
	if genreIDsStr != "" {
		err = json.Unmarshal([]byte(genreIDsStr), &genreIDs)
		if err != nil {
			myHttp.Error(w, http.StatusBadRequest, "invalid genre_ids format")
			return
		}
	}

	input := artistUseCase.UpdateArtistInput{
		UserID:      userID,
		Avatar:      avatarData,
		AvatarExt:   avatarExt,
		Audio:       audioData,
		AudioExt:    audioExt,
		Description: descriptionPtr,
		GenreIDs:    genreIDs,
	}

	artistResp, err := h.useCase.UpdateArtist(r.Context(), input)
	if err != nil {
		if err.Error() == "artist not found" {
			myHttp.Error(w, http.StatusNotFound, "artist not found")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to update artist")
		return
	}

	myHttp.JSON(w, http.StatusOK, artistResp)
}

func (h *Handler) GetArtistByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	artistIDStr := vars["id"]

	artistID, err := uuid.Parse(artistIDStr)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid artist id format")
		return
	}

	artistResp, err := h.useCase.GetArtistByID(r.Context(), artistID)
	if err != nil {
		if err.Error() == "artist not found" {
			myHttp.Error(w, http.StatusNotFound, "artist not found")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to get artist")
		return
	}

	myHttp.JSON(w, http.StatusOK, artistResp)
}

func (h *Handler) DeleteArtist(w http.ResponseWriter, r *http.Request) {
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

	err = h.useCase.DeleteArtist(r.Context(), userID)
	if err != nil {
		if err.Error() == "artist not found" {
			myHttp.Error(w, http.StatusNotFound, "artist not found")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, "failed to delete artist")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetDiscoveryArtists(w http.ResponseWriter, r *http.Request) {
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
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	result, err := h.useCase.GetDiscoveryArtists(r.Context(), userID, limit)
	if err != nil {
		myHttp.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	myHttp.JSON(w, http.StatusOK, result)
}

func (h *Handler) ArtistAction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	artistIDStr := vars["id"]

	viewedArtistID, err := uuid.Parse(artistIDStr)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid artist id")
		return
	}

	var req ArtistActionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		myHttp.Error(w, http.StatusBadRequest, "validation failed: "+err.Error())
		return
	}
	fmt.Println("auth")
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
	fmt.Println("Testing")

	err = h.useCase.ArtistAction(r.Context(), userID, viewedArtistID, req.Action)
	if err != nil {
		myHttp.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	myHttp.JSON(w, http.StatusOK, map[string]string{"message": req.Action + "d"})
}

func (h *Handler) GetLikedArtists(w http.ResponseWriter, r *http.Request) {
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

	artists, err := h.useCase.GetLikedArtists(r.Context(), userID)
	if err != nil {
		myHttp.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	myHttp.JSON(w, http.StatusOK, artists)
}

func (h *Handler) GetWhoLikedMe(w http.ResponseWriter, r *http.Request) {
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

	users, err := h.useCase.GetWhoLikedMe(r.Context(), userID)
	if err != nil {
		if err.Error() == "you need to create an artist profile first" {
			myHttp.Error(w, http.StatusBadRequest, "you need to create an artist profile first")
			return
		}
		myHttp.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	myHttp.JSON(w, http.StatusOK, users)
}

func (h *Handler) GetAllGenres(w http.ResponseWriter, r *http.Request) {
	genres, err := h.useCase.GetAllGenres(r.Context())
	if err != nil {
		myHttp.Error(w, http.StatusInternalServerError, "failed to get genres")
		return
	}

	myHttp.JSON(w, http.StatusOK, genres)
}

func (h *Handler) RemoveArtistLike(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)

	artistID, err := uuid.Parse(vars["id"])
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid artist id")
		return
	}

	authHeader := r.Header.Get("X-Access-Token")
	if authHeader == "" {
		myHttp.Error(w, http.StatusUnauthorized, "missing authorization header")
		return
	}

	userID, err := h.jwtSvc.ExtractUserIDFromAccessToken(authHeader)
	if err != nil {
		myHttp.Error(w, http.StatusUnauthorized, "invalid token")
		return
	}

	if err := h.useCase.RemoveArtistLike(
		r.Context(),
		userID,
		artistID,
	); err != nil {
		myHttp.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	myHttp.JSON(w, http.StatusOK, map[string]string{
		"message": "like removed",
	})
}
