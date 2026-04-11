package wishlist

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

const dateLayout = "2006-01-02"

type Handler struct {
	service *Service
}

type createWishlistRequest struct {
	EventName   string `json:"event_name"`
	Description string `json:"description"`
	EventDate   string `json:"event_date"`
}

type updateWishlistRequest struct {
	EventName   string `json:"event_name"`
	Description string `json:"description"`
	EventDate   string `json:"event_date"`
}

type wishlistResponse struct {
	ID          int64     `json:"id"`
	PublicToken string    `json:"public_token"`
	EventName   string    `json:"event_name"`
	Description string    `json:"description"`
	EventDate   string    `json:"event_date"`
	CreatedAt   timeValue `json:"created_at"`
	UpdatedAt   timeValue `json:"updated_at"`
}

type wishlistListResponse struct {
	Wishlists []wishlistResponse `json:"wishlists"`
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	router := chi.NewRouter()

	router.Post("/", h.create)
	router.Get("/", h.list)
	router.Get("/{wishlistID}", h.getByID)
	router.Put("/{wishlistID}", h.update)
	router.Delete("/{wishlistID}", h.delete)

	return router
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createWishlistRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	eventDate, err := parseDate(req.EventDate)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	entity, err := h.service.Create(r.Context(), CreateInput{
		UserID:      identity.UserID,
		EventName:   req.EventName,
		Description: req.Description,
		EventDate:   eventDate,
	})
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, mapWishlist(entity))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	wishlists, err := h.service.ListByUserID(r.Context(), identity.UserID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	items := make([]wishlistResponse, 0, len(wishlists))
	for _, item := range wishlists {
		items = append(items, mapWishlist(item))
	}

	response.JSON(w, http.StatusOK, wishlistListResponse{
		Wishlists: items,
	})
}

func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	wishlistID, err := parseWishlistID(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	entity, err := h.service.GetByID(r.Context(), wishlistID, identity.UserID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, mapWishlist(entity))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	wishlistID, err := parseWishlistID(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var req updateWishlistRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	eventDate, err := parseDate(req.EventDate)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	entity, err := h.service.Update(r.Context(), UpdateInput{
		ID:          wishlistID,
		UserID:      identity.UserID,
		EventName:   req.EventName,
		Description: req.Description,
		EventDate:   eventDate,
	})
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, mapWishlist(entity))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	wishlistID, err := parseWishlistID(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Delete(r.Context(), wishlistID, identity.UserID); err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}

func (h *Handler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		response.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		response.Error(w, http.StatusNotFound, "wishlist not found")
	default:
		response.Error(w, http.StatusInternalServerError, "internal server error")
	}
}

func parseWishlistID(r *http.Request) (int64, error) {
	rawID := chi.URLParam(r, "wishlistID")
	if rawID == "" {
		return 0, errors.New("wishlist id is required")
	}

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("wishlist id must be a positive integer")
	}

	return id, nil
}

func parseDate(value string) (time.Time, error) {
	parsed, err := time.Parse(dateLayout, value)
	if err != nil {
		return time.Time{}, errors.New("event_date must be in YYYY-MM-DD format")
	}

	return parsed, nil
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return errors.New("request body is invalid")
	}

	return nil
}

func mapWishlist(entity Wishlist) wishlistResponse {
	return wishlistResponse{
		ID:          entity.ID,
		PublicToken: entity.PublicToken,
		EventName:   entity.EventName,
		Description: entity.Description,
		EventDate:   entity.EventDate.UTC().Format(dateLayout),
		CreatedAt:   timeValue{value: entity.CreatedAt.UTC()},
		UpdatedAt:   timeValue{value: entity.UpdatedAt.UTC()},
	}
}

type timeValue struct {
	value time.Time
}

func (t timeValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.value.Format(time.RFC3339))
}
