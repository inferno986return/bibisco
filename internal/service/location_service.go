package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"bibisgo/internal/db"
	"bibisgo/internal/model"
	"bibisgo/internal/textutil"
)

type LocationService struct {
	mgr *Manager
}

func NewLocationService(mgr *Manager) *LocationService {
	return &LocationService{mgr: mgr}
}

// LocationUpdateInput captures all fine-grained location fields including optional parent nesting.
type LocationUpdateInput struct {
	ParentID        *int64
	Location        string
	Nation          string
	State           string
	City            string
	Address         string
	PostalCode      string
	Phone           string
	Coordinates     string
	What3Words      string
	BuildingPurpose string
	SettingType     string // "", "interior", "exterior", "both"
	HTML            string
	Status          string
}

const locationSelectCols = `
	id, parent_id, location, nation, state, city,
	address, postal_code, phone, coordinates, what3words, building_purpose, setting_type,
	description, profile_image, position, status, words, characters, updated_at
`

func scanLocation(scanner interface {
	Scan(dest ...any) error
}) (model.Location, error) {
	var l model.Location
	var parentID sql.NullInt64
	err := scanner.Scan(
		&l.ID, &parentID, &l.Location, &l.Nation, &l.State, &l.City,
		&l.Address, &l.PostalCode, &l.Phone, &l.Coordinates, &l.What3Words, &l.BuildingPurpose, &l.SettingType,
		&l.Description, &l.ProfileImage, &l.Position, &l.Status, &l.Words, &l.Characters, &l.UpdatedAt,
	)
	if parentID.Valid {
		v := parentID.Int64
		l.ParentID = &v
	}
	return l, err
}

func normalizeSettingType(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "interior", "exterior", "both":
		return strings.ToLower(strings.TrimSpace(v))
	default:
		return ""
	}
}

func (s *LocationService) List(ctx context.Context) ([]model.Location, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `SELECT `+locationSelectCols+` FROM locations ORDER BY position ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Location
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Resolve ParentName for convenience
	byID := make(map[int64]string, len(out))
	for _, l := range out {
		byID[l.ID] = l.Location
	}
	for i := range out {
		if out[i].ParentID != nil {
			out[i].ParentName = byID[*out[i].ParentID]
		}
	}
	return out, nil
}

// BuildTree arranges a flat list of locations into a nested parent -> SubLocations hierarchy.
func BuildLocationTree(flat []model.Location) []model.Location {
	byID := make(map[int64]model.Location, len(flat))
	children := make(map[int64][]int64)
	var rootIDs []int64

	for _, l := range flat {
		l.SubLocations = nil
		byID[l.ID] = l
	}
	for _, l := range flat {
		if l.ParentID != nil {
			if _, parentExists := byID[*l.ParentID]; parentExists && *l.ParentID != l.ID {
				children[*l.ParentID] = append(children[*l.ParentID], l.ID)
				continue
			}
		}
		rootIDs = append(rootIDs, l.ID)
	}

	var build func(id int64, visited map[int64]bool) model.Location
	build = func(id int64, visited map[int64]bool) model.Location {
		node := byID[id]
		visited[id] = true
		for _, cid := range children[id] {
			if visited[cid] {
				continue
			}
			node.SubLocations = append(node.SubLocations, build(cid, visited))
		}
		return node
	}

	roots := make([]model.Location, 0, len(rootIDs))
	for _, rid := range rootIDs {
		roots = append(roots, build(rid, make(map[int64]bool)))
	}
	return roots
}

func (s *LocationService) Get(ctx context.Context, id int64) (*model.Location, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	l, err := scanLocation(ps.DB().QueryRowContext(ctx, `SELECT `+locationSelectCols+` FROM locations WHERE id = ?`, id))
	if err != nil {
		return nil, err
	}
	if l.ParentID != nil {
		_ = ps.DB().QueryRowContext(ctx, `SELECT location FROM locations WHERE id = ?`, *l.ParentID).Scan(&l.ParentName)
	}
	l.Images, _ = NewImageService(s.mgr).ListImages(ctx, "location", id)
	l.SubLocations, _ = s.ListSubLocations(ctx, id)
	return &l, nil
}

// ListSubLocations returns direct child sub-locations of the given parent ID.
func (s *LocationService) ListSubLocations(ctx context.Context, parentID int64) ([]model.Location, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `SELECT `+locationSelectCols+` FROM locations WHERE parent_id = ? ORDER BY position ASC, id ASC`, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Location
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Ancestors returns the ordered chain of ancestor locations from top-most root down to the direct parent.
func (s *LocationService) Ancestors(ctx context.Context, id int64) ([]model.Location, error) {
	all, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]model.Location, len(all))
	for _, l := range all {
		byID[l.ID] = l
	}
	var chain []model.Location
	seen := map[int64]bool{id: true}
	cur, ok := byID[id]
	for ok && cur.ParentID != nil {
		pid := *cur.ParentID
		if seen[pid] {
			break
		}
		seen[pid] = true
		p, exists := byID[pid]
		if !exists {
			break
		}
		chain = append(chain, p)
		cur = p
	}
	// Reverse so root is first
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain, nil
}

// ValidParentCandidates returns all locations that can safely be set as parent of targetID (excluding self and descendants).
func (s *LocationService) ValidParentCandidates(ctx context.Context, targetID int64) ([]model.Location, error) {
	all, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	children := make(map[int64][]int64)
	for _, l := range all {
		if l.ParentID != nil {
			children[*l.ParentID] = append(children[*l.ParentID], l.ID)
		}
	}
	excluded := map[int64]bool{targetID: true}
	queue := []int64{targetID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, cid := range children[cur] {
			if !excluded[cid] {
				excluded[cid] = true
				queue = append(queue, cid)
			}
		}
	}
	var out []model.Location
	for _, l := range all {
		if !excluded[l.ID] {
			out = append(out, l)
		}
	}
	return out, nil
}

func (s *LocationService) Create(ctx context.Context, location, nation, state, city string) (*model.Location, error) {
	return s.CreateWithParent(ctx, nil, location, nation, state, city, "", "")
}

// CreateWithParent creates a location optionally nested under parentID.
// When parentID is set and nation/state/city are omitted, it inherits those geographic values from its parent.
func (s *LocationService) CreateWithParent(ctx context.Context, parentID *int64, location, nation, state, city, buildingPurpose, settingType string) (*model.Location, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	location = strings.TrimSpace(location)
	if location == "" {
		return nil, errors.New("location name is required")
	}
	nation = strings.TrimSpace(nation)
	state = strings.TrimSpace(state)
	city = strings.TrimSpace(city)
	buildingPurpose = strings.TrimSpace(buildingPurpose)
	settingType = normalizeSettingType(settingType)

	if parentID != nil && *parentID > 0 {
		var pNation, pState, pCity string
		if err := ps.DB().QueryRowContext(ctx, `SELECT nation, state, city FROM locations WHERE id = ?`, *parentID).Scan(&pNation, &pState, &pCity); err != nil {
			return nil, errors.New("parent location not found")
		}
		if nation == "" {
			nation = pNation
		}
		if state == "" {
			state = pState
		}
		if city == "" {
			city = pCity
		}
	} else {
		parentID = nil
	}

	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var maxPos int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM locations`).Scan(&maxPos)
	res, err := tx.ExecContext(ctx, `
		INSERT INTO locations (
			parent_id, location, nation, state, city, building_purpose, setting_type,
			description, position, status, words, characters, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, '', ?, 'todo', 0, 0, ?)
	`, parentID, location, nation, state, city, buildingPurpose, settingType, maxPos+1, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	_ = db.UpsertSearchIndex(ctx, tx, "location", id, "description", location, buildingPurpose)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *LocationService) Update(ctx context.Context, id int64, location, nation, state, city, rawHTML, status string) (*model.Location, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.UpdateDetails(ctx, id, LocationUpdateInput{
		ParentID:        existing.ParentID,
		Location:        location,
		Nation:          nation,
		State:           state,
		City:            city,
		Address:         existing.Address,
		PostalCode:      existing.PostalCode,
		Phone:           existing.Phone,
		Coordinates:     existing.Coordinates,
		What3Words:      existing.What3Words,
		BuildingPurpose: existing.BuildingPurpose,
		SettingType:     existing.SettingType,
		HTML:            rawHTML,
		Status:          status,
	})
}

func (s *LocationService) UpdateDetails(ctx context.Context, id int64, in LocationUpdateInput) (*model.Location, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	in.Location = strings.TrimSpace(in.Location)
	if in.Location == "" {
		return nil, errors.New("location name is required")
	}
	if in.Status == "" {
		in.Status = model.StatusTodo
	}
	in.SettingType = normalizeSettingType(in.SettingType)

	// Guard against self-parenting or cyclic hierarchies
	var parentArg any
	if in.ParentID != nil && *in.ParentID > 0 {
		pid := *in.ParentID
		if pid == id {
			return nil, errors.New("a location cannot be its own parent")
		}
		valid, err := s.ValidParentCandidates(ctx, id)
		if err != nil {
			return nil, err
		}
		allowed := false
		for _, c := range valid {
			if c.ID == pid {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, errors.New("cannot move a location under one of its own sub-locations")
		}
		parentArg = pid
	}

	clean := textutil.SanitizeHTML(in.HTML)
	counts := textutil.Count(clean, s.mgr.ActiveWordCountMode())
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		UPDATE locations
		SET parent_id = ?, location = ?, nation = ?, state = ?, city = ?,
		    address = ?, postal_code = ?, phone = ?, coordinates = ?, what3words = ?,
		    building_purpose = ?, setting_type = ?,
		    description = ?, status = ?, words = ?, characters = ?, updated_at = ?
		WHERE id = ?
	`, parentArg, in.Location, strings.TrimSpace(in.Nation), strings.TrimSpace(in.State), strings.TrimSpace(in.City),
		strings.TrimSpace(in.Address), strings.TrimSpace(in.PostalCode), strings.TrimSpace(in.Phone),
		strings.TrimSpace(in.Coordinates), strings.TrimSpace(in.What3Words),
		strings.TrimSpace(in.BuildingPurpose), in.SettingType,
		clean, in.Status, counts.Words, counts.Characters, now, id)
	if err != nil {
		return nil, err
	}
	metaSearch := strings.Join([]string{
		clean, in.Address, in.PostalCode, in.Phone, in.Coordinates, in.What3Words, in.BuildingPurpose,
	}, " ")
	_ = db.UpsertSearchIndex(ctx, tx, "location", id, "description", in.Location, metaSearch)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *LocationService) Delete(ctx context.Context, id int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	imgs, _ := NewImageService(s.mgr).ListImages(ctx, "location", id)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, _ = tx.ExecContext(ctx, `DELETE FROM entity_images WHERE entity_type = 'location' AND entity_id = ?`, id)
	_ = db.DeleteSearchIndex(ctx, tx, "location", id)
	if _, err := tx.ExecContext(ctx, `DELETE FROM locations WHERE id = ?`, id); err != nil {
		return err
	}
	if err := resequencePositionsTx(ctx, tx, "locations", ""); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return err
	}

	imgSvc := NewImageService(s.mgr)
	for _, img := range imgs {
		_ = imgSvc.DeleteImage(ctx, "location", id, img.Filename)
	}
	return nil
}

func (s *LocationService) Reorder(ctx context.Context, orderedIDs []int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range orderedIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE locations SET position = ? WHERE id = ?`, i+1, id); err != nil {
			return err
		}
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

// DistinctGeoValues returns sorted unique nations, states, and cities for form autocomplete.
func (s *LocationService) DistinctGeoValues(ctx context.Context) (nations, states, cities []string, err error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, nil, nil, err
	}
	fetch := func(col string) ([]string, error) {
		rows, err := ps.DB().QueryContext(ctx, "SELECT DISTINCT "+col+" FROM locations WHERE "+col+" != '' ORDER BY LOWER("+col+") ASC")
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var res []string
		for rows.Next() {
			var v string
			if err := rows.Scan(&v); err != nil {
				return nil, err
			}
			res = append(res, v)
		}
		return res, rows.Err()
	}
	if nations, err = fetch("nation"); err != nil {
		return
	}
	if states, err = fetch("state"); err != nil {
		return
	}
	cities, err = fetch("city")
	return
}
