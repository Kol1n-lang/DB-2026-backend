package payment

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"MyStartApp/internal/infrastructure/jwt"
	myHttp "MyStartApp/internal/transport/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type PaymentUseCase interface {
	CreatePayment(ctx context.Context, newsID, userID, planID uuid.UUID) (string, error)
	ProcessSuccessfulPayment(ctx context.Context, invoiceID int64) error
	GetPlans(ctx context.Context) ([]PlanOutput, error)
}

type Handler struct {
	useCase PaymentUseCase
	jwtSvc  *jwt.JWTService
}

func NewHandler(useCase PaymentUseCase, jwtSvc *jwt.JWTService) *Handler {
	return &Handler{
		useCase: useCase,
		jwtSvc:  jwtSvc,
	}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/payments", h.CreatePayment).Methods("POST")
	router.HandleFunc("/api/v1/payments/success", h.PaymentSuccess).Methods("GET")
	router.HandleFunc("/api/v1/payments/plans", h.GetPlans).Methods("GET")
}

func (h *Handler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NewsID string `json:"news_id"`
		PlanID string `json:"plan_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	newsID, err := uuid.Parse(req.NewsID)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid news_id")
		return
	}

	planID, err := uuid.Parse(req.PlanID)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid plan_id")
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

	paymentURL, err := h.useCase.CreatePayment(r.Context(), newsID, userID, planID)
	if err != nil {
		myHttp.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	myHttp.JSON(w, http.StatusOK, map[string]interface{}{
		"payment_url": paymentURL,
		"news_id":     newsID,
		"status":      "PENDING",
	})
}

func (h *Handler) PaymentSuccess(w http.ResponseWriter, r *http.Request) {
	invIdStr := r.URL.Query().Get("InvId")
	if invIdStr == "" {
		myHttp.Error(w, http.StatusBadRequest, "missing InvId")
		return
	}

	invoiceID, err := strconv.ParseInt(invIdStr, 10, 64)
	if err != nil {
		myHttp.Error(w, http.StatusBadRequest, "invalid InvId")
		return
	}

	if err := h.useCase.ProcessSuccessfulPayment(r.Context(), invoiceID); err != nil {
		myHttp.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	http.Redirect(w, r, "https://impolitely-supreme-booklouse.cloudpub.ru/success", http.StatusFound)
}

func (h *Handler) GetPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := h.useCase.GetPlans(r.Context())
	if err != nil {
		myHttp.Error(w, http.StatusInternalServerError, "failed to get plans")
		return
	}

	myHttp.JSON(w, http.StatusOK, plans)
}
