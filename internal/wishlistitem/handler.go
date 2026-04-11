package wishlistitem

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"wishlist-api/internal/auth"
	"wishlist-api/internal/response"
)

type Handler struct {
	service *Service
}

type itemRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ProductURL  string `json:"product_url"`
	Priority    int    `json:"priority"`
}

type itemResponse struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	ProductURL  string     `json:"product_url"`
	Priority    int        `json:"priority"`
	IsReserved  bool       `json:"is_reserved"`
	ReservedAt  *timeValue `json:"reserved_at"`
	CreatedAt   timeValue  `json:"created_at"`
	UpdatedAt   timeValue  `json:"updated_at"`
}

type itemListResponse struct {
	Items []itemResponse `json:"items"`
}

type timeValue struct {
	value time.Time
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	router := chi.NewRouter()

	router.Post("/", h.create)
	router.Get("/", h.list)
	router.Get("/{itemID}", h.getByID)
	router.Put("/{itemID}", h.update)
	router.Delete("/{itemID}", h.delete)

	return router
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	wishlistID, err := parsePositiveInt64(chi.URLParam(r, "wishlistID"), "wishlist id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var req itemRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.service.Create(r.Context(), CreateInput{
		WishlistID:  wishlistID,
		UserID:      identity.UserID,
		Name:        req.Name,
		Description: req.Description,
		ProductURL:  req.ProductURL,
		Priority:    req.Priority,
	})
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, mapItem(item))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	wishlistID, err := parsePositiveInt64(chi.URLParam(r, "wishlistID"), "wishlist id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	items, err := h.service.ListByWishlist(r.Context(), wishlistID, identity.UserID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	responseItems := make([]itemResponse, 0, len(items))
	for _, item := range items {
		responseItems = append(responseItems, mapItem(item))
	}

	response.JSON(w, http.StatusOK, itemListResponse{Items: responseItems})
}

func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	wishlistID, err := parsePositiveInt64(chi.URLParam(r, "wishlistID"), "wishlist id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	itemID, err := parsePositiveInt64(chi.URLParam(r, "itemID"), "item id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.service.GetByID(r.Context(), wishlistID, itemID, identity.UserID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, mapItem(item))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	wishlistID, err := parsePositiveInt64(chi.URLParam(r, "wishlistID"), "wishlist id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	itemID, err := parsePositiveInt64(chi.URLParam(r, "itemID"), "item id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var req itemRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.service.Update(r.Context(), UpdateInput{
		ID:          itemID,
		WishlistID:  wishlistID,
		UserID:      identity.UserID,
		Name:        req.Name,
		Description: req.Description,
		ProductURL:  req.ProductURL,
		Priority:    req.Priority,
	})
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, mapItem(item))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	wishlistID, err := parsePositiveInt64(chi.URLParam(r, "wishlistID"), "wishlist id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	itemID, err := parsePositiveInt64(chi.URLParam(r, "itemID"), "item id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Delete(r.Context(), wishlistID, itemID, identity.UserID); err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}

func (h *Handler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		response.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrWishlistNotFound):
		response.Error(w, http.StatusNotFound, "wishlist not found")
	case errors.Is(err, ErrItemNotFound):
		response.Error(w, http.StatusNotFound, "wishlist item not found")
	default:
		response.Error(w, http.StatusInternalServerError, "internal server error")
	}
}

func parsePositiveInt64(rawValue, field string) (int64, error) {
	if rawValue == "" {
		return 0, errors.New(field + " is required")
	}

	value, err := strconv.ParseInt(rawValue, 10, 64)
	if err != nil || value <= 0 {
		return 0, errors.New(field + " must be a positive integer")
	}

	return value, nil
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return errors.New("request body is invalid")
	}

	return nil
}

func mapItem(item Item) itemResponse {
	var reservedAt *timeValue
	if item.ReservedAt != nil {
		reservedAt = &timeValue{value: item.ReservedAt.UTC()}
	}

	return itemResponse{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		ProductURL:  item.ProductURL,
		Priority:    item.Priority,
		IsReserved:  item.IsReserved,
		ReservedAt:  reservedAt,
		CreatedAt:   timeValue{value: item.CreatedAt.UTC()},
		UpdatedAt:   timeValue{value: item.UpdatedAt.UTC()},
	}
}

func (t timeValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.value.Format(time.RFC3339))
}
