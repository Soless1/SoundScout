package catalog

import (
	"net/http"

	"github.com/Soless1/SoundScout/scout/internal/controller/converter"
)

func (c *catalogServer) ListArtists(w http.ResponseWriter, r *http.Request) {
	filter, err := converter.ResultFilter(r)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	items, total, err := c.catalogService.ListArtists(r.Context(), filter)
	if err != nil {
		converter.WriteError(w, err, c.logger)
		return
	}
	rows := make([]converter.ArtistResponse, 0, len(items))
	for _, item := range items {
		rows = append(rows, converter.ArtistResponse{
			ID:             converter.IDString(item.ID),
			Alias:          item.Alias,
			ProfileURL:     item.ProfileURL,
			Tags:           item.Tags,
			TrackCount:     item.TrackCount,
			HasContact:     item.HasContact,
			FollowersCount: item.FollowersCount,
			OriginKind:     item.OriginKind,
			OriginURL:      item.OriginURL,
		})
	}
	converter.WriteJSON(w, http.StatusOK, converter.PageResponse[converter.ArtistResponse]{
		Items:    rows,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.Size,
	})
}
