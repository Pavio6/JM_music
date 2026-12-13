package community

import (
	"context"
	"github.com/Pavio6/JM_music/server/internal/platform"
)

type Link struct{ ID, Name string }

// Check both endpoints in the same snapshot. A hidden list is indistinguishable from an empty one.
func (s Service) Links(ctx context.Context, user, target, section string) ([]Link, error) {
	var q string
	switch section {
	case "followers":
		q = `SELECT b.id,b.alias FROM accounts a JOIN follows f ON a.id=f.target JOIN accounts b ON b.id=f.actor WHERE a.id=? AND a.enabled AND (a.id=? OR (a.discoverable AND a.show_followers)) AND b.enabled AND b.discoverable`
	case "following":
		q = `SELECT b.id,b.alias FROM accounts a JOIN follows f ON a.id=f.actor JOIN accounts b ON b.id=f.target WHERE a.id=? AND a.enabled AND (a.id=? OR (a.discoverable AND a.show_following)) AND b.enabled AND b.discoverable`
	case "playlists":
		q = `SELECT p.id,p.name FROM accounts a JOIN playlists p ON p.owner_id=a.id WHERE a.id=? AND a.enabled AND (a.id=? OR (a.discoverable AND a.show_playlists)) AND p.shared`
	default:
		return nil, platform.ErrInvalid
	}
	rows, e := s.DB.QueryContext(ctx, q+" ORDER BY 2,1 LIMIT 100", target, user)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var links []Link
	for rows.Next() {
		var link Link
		if e = rows.Scan(&link.ID, &link.Name); e != nil {
			return nil, e
		}
		links = append(links, link)
	}
	return links, rows.Err()
}
