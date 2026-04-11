package publicwishlist

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"wishlist-api/internal/response"
)

const dateLayout = "2006-01-02"

type Handler struct {
	service *Service
}

type wishlistResponse struct {
	ID          int64          `json:"id"`
	EventName   string         `json:"event_name"`
	Description string         `json:"description"`
	EventDate   string         `json:"event_date"`
	Items       []itemResponse `json:"items"`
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

type reserveResponse struct {
	Status string `json:"status"`
}

type timeValue struct {
	value time.Time
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	router := chi.NewRouter()
	router.Get("/{publicToken}", h.getByToken)
	router.Post("/{publicToken}/items/{itemID}/reserve", h.reserveItem)
	return router
}

func (h *Handler) getByToken(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "publicToken")

	wishlist, err := h.service.GetByToken(r.Context(), token)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, mapWishlist(wishlist))
}

func (h *Handler) reserveItem(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "publicToken")
	itemID, err := strconv.ParseInt(chi.URLParam(r, "itemID"), 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "item id must be a positive integer")
		return
	}

	if err := h.service.ReserveItem(r.Context(), token, itemID); err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, reserveResponse{Status: "reserved"})
}

func (h *Handler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		response.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrWishlistNotFound):
		response.Error(w, http.StatusNotFound, "wishlist not found")
	case errors.Is(err, ErrItemNotFound):
		response.Error(w, http.StatusNotFound, "wishlist item not found")
	case errors.Is(err, ErrAlreadyReserved):
		response.Error(w, http.StatusConflict, "wishlist item is already reserved")
	default:
		response.Error(w, http.StatusInternalServerError, "internal server error")
	}
}

func mapWishlist(wishlist Wishlist) wishlistResponse {
	items := make([]itemResponse, 0, len(wishlist.Items))
	for _, item := range wishlist.Items {
		items = append(items, mapItem(item))
	}

	return wishlistResponse{
		ID:          wishlist.ID,
		EventName:   wishlist.EventName,
		Description: wishlist.Description,
		EventDate:   wishlist.EventDate.UTC().Format(dateLayout),
		Items:       items,
	}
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
