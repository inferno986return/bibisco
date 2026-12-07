package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"bibisgo/internal/model"
)

var allowedImageExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".webp": true,
}

// ImageService manages entity image galleries (characters & locations) and safe media paths.
type ImageService struct {
	mgr *Manager
}

func NewImageService(mgr *Manager) *ImageService {
	return &ImageService{mgr: mgr}
}

// ResolveImagePath safely resolves a filename inside the active project's images/ folder.
func (s *ImageService) ResolveImagePath(projectID, filename string) (string, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return "", err
	}
	if projectID != "" && ps.UUID() != projectID {
		return "", ErrNotFound
	}
	clean := filepath.Base(filename)
	if clean == "" || clean == "." || clean == ".." || strings.ContainsAny(clean, `/\`) {
		return "", errors.New("invalid image filename")
	}
	full := filepath.Join(ps.ImagesDir(), clean)
	if _, err := os.Stat(full); err != nil {
		return "", ErrNotFound
	}
	return full, nil
}

// ListImages returns all images attached to a given entity.
func (s *ImageService) ListImages(ctx context.Context, entityType string, entityID int64) ([]model.EntityImage, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT id, entity_type, entity_id, name, filename, position, created_at
		FROM entity_images
		WHERE entity_type = ? AND entity_id = ?
		ORDER BY position ASC, id ASC
	`, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.EntityImage
	for rows.Next() {
		var img model.EntityImage
		if err := rows.Scan(&img.ID, &img.EntityType, &img.EntityID, &img.Name, &img.Filename, &img.Position, &img.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, img)
	}
	return out, rows.Err()
}

// AddImageFromFile copies a local image file into project images/ and attaches it to the entity.
func (s *ImageService) AddImageFromFile(ctx context.Context, entityType string, entityID int64, displayName, srcPath string, setAsProfile bool) (*model.EntityImage, error) {
	ext := strings.ToLower(filepath.Ext(srcPath))
	if !allowedImageExts[ext] {
		return nil, fmt.Errorf("unsupported image format %q (supported: png, jpg, jpeg, gif, webp)", ext)
	}
	f, err := os.Open(srcPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return s.AddImageFromReader(ctx, entityType, entityID, displayName, ext, f, setAsProfile)
}

// AddImageFromReader writes an uploaded image stream into project images/ and records it in SQLite.
func (s *ImageService) AddImageFromReader(ctx context.Context, entityType string, entityID int64, displayName, ext string, r io.Reader, setAsProfile bool) (*model.EntityImage, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	ext = strings.ToLower(ext)
	if !allowedImageExts[ext] {
		return nil, fmt.Errorf("unsupported image format %q", ext)
	}
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		displayName = "Image"
	}

	filename := uuid.NewString() + ext
	destPath := filepath.Join(ps.ImagesDir(), filename)
	dst, err := os.Create(destPath)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(dst, r); err != nil {
		_ = dst.Close()
		_ = os.Remove(destPath)
		return nil, err
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(destPath)
		return nil, err
	}

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		_ = os.Remove(destPath)
		return nil, err
	}
	defer tx.Rollback()

	var maxPos int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM entity_images WHERE entity_type = ? AND entity_id = ?`, entityType, entityID).Scan(&maxPos)
	now := time.Now().UTC().Format(time.RFC3339)

	res, err := tx.ExecContext(ctx, `
		INSERT INTO entity_images (entity_type, entity_id, name, filename, position, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, entityType, entityID, displayName, filename, maxPos+1, now)
	if err != nil {
		_ = os.Remove(destPath)
		return nil, err
	}
	id, _ := res.LastInsertId()

	if setAsProfile {
		if err := setProfileImageTx(ctx, tx, entityType, entityID, filename); err != nil {
			_ = os.Remove(destPath)
			return nil, err
		}
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		_ = os.Remove(destPath)
		return nil, err
	}

	return &model.EntityImage{
		ID:         id,
		EntityType: entityType,
		EntityID:   entityID,
		Name:       displayName,
		Filename:   filename,
		Position:   maxPos + 1,
		CreatedAt:  now,
	}, nil
}

// SetProfileImage updates an entity's profile_image filename (empty string clears it).
func (s *ImageService) SetProfileImage(ctx context.Context, entityType string, entityID int64, filename string) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := setProfileImageTx(ctx, tx, entityType, entityID, filename); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

// DeleteImage deletes an image row, clears profile_image if matching, and deletes the file from disk.
func (s *ImageService) DeleteImage(ctx context.Context, entityType string, entityID int64, filename string) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	clean := filepath.Base(filename)
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `DELETE FROM entity_images WHERE entity_type = ? AND entity_id = ? AND filename = ?`, entityType, entityID, clean)
	if err != nil {
		return err
	}
	table := profileTableForEntity(entityType)
	if table != "" {
		_, _ = tx.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET profile_image = '' WHERE id = ? AND profile_image = ?`, table), entityID, clean)
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(ps.ImagesDir(), clean))
	return nil
}

func profileTableForEntity(entityType string) string {
	switch entityType {
	case "main_character":
		return "main_characters"
	case "secondary_character":
		return "secondary_characters"
	case "location":
		return "locations"
	default:
		return ""
	}
}

func setProfileImageTx(ctx context.Context, tx *sql.Tx, entityType string, entityID int64, filename string) error {
	table := profileTableForEntity(entityType)
	if table == "" {
		return fmt.Errorf("unknown entity type %q", entityType)
	}
	_, err := tx.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET profile_image = ? WHERE id = ?`, table), filename, entityID)
	return err
}
