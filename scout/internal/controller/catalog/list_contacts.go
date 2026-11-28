package catalog

import (
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
)

func (c *catalogServer) ListContacts(w http.ResponseWriter, r *http.Request) {
	filter, err := converter.ResultFilter(r)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	items, total, err := c.catalogService.ListContacts(r.Context(), filter)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	rows := make([]converter.ContactResponse, 0, len(items))
	for _, item := range items {
		rows = append(rows, converter.ContactResponse{
			ID:             converter.IDString(item.ID),
			ArtistID:       converter.IDString(item.ArtistID),
			Alias:          item.Alias,
			URL:            item.URL,
			SourceURL:      item.SourceURL,
			FollowersCount: item.FollowersCount,
			DiscoveredAt:   item.DiscoveredAt,
			Tags:           item.Tags,
		})
	}
	converter.WriteJSON(w, http.StatusOK, converter.PageResponse[converter.ContactResponse]{
		Items:    rows,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.Size,
	})
}
