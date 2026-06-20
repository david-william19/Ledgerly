package document

import (
	"context"
	"errors"
	"io"

	"github.com/google/uuid"

	"ledgerly-api/internal/platform/storage"
)

var ErrInvalidStatus = errors.New("invalid status")

var allowedStatuses = map[string]bool{
	"not_requested": true,
	"requested":     true,
	"uploaded":      true,
	"need_revision": true,
	"accepted":      true,
	"waived":        true,
}

type Service struct {
	repo    *Repository
	storage storage.Storage
}

func NewService(repo *Repository, store storage.Storage) *Service {
	return &Service{repo: repo, storage: store}
}

func (s *Service) ListFiles(ctx context.Context, firmID, requestID uuid.UUID) ([]FileResponse, error) {
	ok, err := s.repo.RequestInFirm(ctx, firmID, requestID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrRequestNotFound
	}

	rows, err := s.repo.ListFiles(ctx, requestID)
	if err != nil {
		return nil, err
	}
	out := make([]FileResponse, 0, len(rows))
	for _, f := range rows {
		out = append(out, toResponse(f))
	}
	return out, nil
}

func (s *Service) Upload(ctx context.Context, firmID, requestID, uploadedBy uuid.UUID, fileName, mimeType string, size int64, r io.Reader) (*FileResponse, error) {
	ok, err := s.repo.RequestInFirm(ctx, firmID, requestID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrRequestNotFound
	}

	// Opaque, collision-free storage key. Files are never overwritten.
	key := requestID.String() + "/" + uuid.New().String()
	if err := s.storage.Save(ctx, key, r); err != nil {
		return nil, err
	}

	row, err := s.repo.AddFile(ctx, requestID, uploadedBy, fileName, key, mimeType, size)
	if err != nil {
		return nil, err
	}
	resp := toResponse(*row)
	return &resp, nil
}

func (s *Service) UpdateStatus(ctx context.Context, firmID, requestID uuid.UUID, status string) error {
	if !allowedStatuses[status] {
		return ErrInvalidStatus
	}
	return s.repo.UpdateStatus(ctx, firmID, requestID, status)
}

func (s *Service) OpenForDownload(ctx context.Context, firmID, fileID uuid.UUID) (name, mime string, rc io.ReadCloser, err error) {
	name, key, mime, err := s.repo.FileForDownload(ctx, firmID, fileID)
	if err != nil {
		return "", "", nil, err
	}
	rc, err = s.storage.Open(ctx, key)
	if err != nil {
		return "", "", nil, err
	}
	return name, mime, rc, nil
}

func toResponse(f FileRow) FileResponse {
	return FileResponse{
		ID:        f.ID.String(),
		Version:   f.Version,
		FileName:  f.FileName,
		MimeType:  f.MimeType,
		SizeBytes: f.SizeBytes,
		CreatedAt: f.CreatedAt,
	}
}
