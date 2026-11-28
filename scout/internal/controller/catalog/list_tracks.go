package catalog

import (
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
)

func (c *catalogServer) ListTracks(w http.ResponseWriter, r *http.Request) {
	filter, err := converter.ResultFilter(r)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	filter.ArtistID, err = converter.PathID(r, "artist_id")
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	items, total, err := c.catalogService.ListTracks(r.Context(), filter)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	rows := make([]converter.TrackResponse, 0, len(items))
	for _, item := range items {
		rows = append(rows, converter.TrackResponse{
			ID:    converter.IDString(item.ID),
			Title: item.Title,
			URL:   item.URL,
			Tags:  item.Tags,
		})
	}
	converter.WriteJSON(w, http.StatusOK, converter.PageResponse[converter.TrackResponse]{
		Items:    rows,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.Size,
	})
}
