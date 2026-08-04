package handler

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"outsighter/internal/event/store"

	"github.com/gin-gonic/gin"
)

const maxWindowDays = 90

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type Events struct {
	store *store.Store
}

func NewEvents(eventStore *store.Store) *Events {
	return &Events{store: eventStore}
}

type eventsResponse struct {
	Events []store.Event `json:"events"`
}

func (h *Events) List(context *gin.Context) {
	filter, err := parseFilter(context)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	events, err := h.store.Events(context.Request.Context(), filter)
	if err != nil {
		_ = context.Error(err)
		context.JSON(http.StatusInternalServerError, gin.H{"error": "listing events failed"})
		return
	}

	context.JSON(http.StatusOK, eventsResponse{Events: events})
}

func (h *Events) Get(context *gin.Context) {
	id := context.Param("id")
	if !uuidPattern.MatchString(id) {
		context.JSON(http.StatusNotFound, gin.H{"error": "no such event"})
		return
	}

	event, err := h.store.Event(context.Request.Context(), id)
	if err != nil {
		_ = context.Error(err)
		context.JSON(http.StatusInternalServerError, gin.H{"error": "fetching event failed"})
		return
	}
	if event == nil {
		context.JSON(http.StatusNotFound, gin.H{"error": "no such event"})
		return
	}
	context.JSON(http.StatusOK, event)
}

func parseFilter(context *gin.Context) (store.EventFilter, error) {
	var filter store.EventFilter

	from, err := parseTime(context.Query("from"))
	if err != nil {
		return filter, err
	}
	to, err := parseTime(context.Query("to"))
	if err != nil {
		return filter, err
	}

	if (from == nil) != (to == nil) {
		return filter, errBadRequest("from and to must be given together")
	}
	if from != nil {
		if to.Before(*from) {
			return filter, errBadRequest("to must not be before from")
		}
		if to.Sub(*from) > maxWindowDays*24*time.Hour {
			return filter, errBadRequest("window must not exceed 90 days")
		}
		filter.From, filter.To = *from, *to
	}

	if raw := context.Query("bbox"); raw != "" {
		parts := strings.Split(raw, ",")
		if len(parts) != 4 {
			return filter, errBadRequest("bbox must be minLon,minLat,maxLon,maxLat")
		}
		box := make([]float64, 4)
		for i, part := range parts {
			value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
			if err != nil {
				return filter, errBadRequest("bbox must be four numbers")
			}
			box[i] = value
		}
		filter.BBox = box
	}

	hasPoint := true
	if raw := context.Query("hasPoint"); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return filter, errBadRequest("hasPoint must be true or false")
		}
		hasPoint = value
	}
	filter.HasPoint = &hasPoint

	if raw := context.Query("categories"); raw != "" {
		for _, category := range strings.Split(raw, ",") {
			if trimmed := strings.TrimSpace(category); trimmed != "" {
				filter.Categories = append(filter.Categories, trimmed)
			}
		}
	}

	if raw := context.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit <= 0 {
			return filter, errBadRequest("limit must be a positive integer")
		}
		filter.Limit = limit
	}

	return filter, nil
}

func parseTime(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, errBadRequest("times must be RFC3339")
	}
	return &parsed, nil
}

type errBadRequest string

func (e errBadRequest) Error() string { return string(e) }
