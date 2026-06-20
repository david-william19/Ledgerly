package workingpaper

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/google/uuid"

	"ledgerly-api/internal/platform/storage"
)

var (
	ErrInvalidStatus = errors.New("invalid status")
	ErrLocked        = errors.New("working paper is locked")
)

var allowedStatuses = map[string]bool{
	"draft":        true,
	"prepared":     true,
	"in_review":    true,
	"review_notes": true,
	"revised":      true,
	"reviewed":     true,
	"locked":       true,
}

type Service struct {
	repo    *Repository
	storage storage.Storage
}

func NewService(repo *Repository, store storage.Storage) *Service {
	return &Service{repo: repo, storage: store}
}

func (s *Service) List(ctx context.Context, firmID uuid.UUID, engagementID *uuid.UUID) ([]WorkingPaperResponse, error) {
	var rows []Row
	var err error
	if engagementID != nil {
		rows, err = s.repo.ListByEngagement(ctx, firmID, *engagementID)
	} else {
		rows, err = s.repo.ListByFirm(ctx, firmID)
	}
	if err != nil {
		return nil, err
	}
	out := make([]WorkingPaperResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toResponse(row))
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, firmID, id uuid.UUID) (*WorkingPaperResponse, error) {
	row, err := s.repo.GetByID(ctx, firmID, id)
	if err != nil {
		return nil, err
	}
	atts, err := s.repo.ListAttachments(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toResponse(*row)
	resp.Attachments = make([]AttachmentResponse, 0, len(atts))
	for _, a := range atts {
		resp.Attachments = append(resp.Attachments, toAttachment(a))
	}
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, firmID uuid.UUID, req CreateRequest) (*WorkingPaperResponse, error) {
	engagementID, err := uuid.Parse(req.EngagementID)
	if err != nil {
		return nil, ErrEngagementNotFound
	}
	row, err := s.repo.Create(ctx, CreateParams{
		FirmID:       firmID,
		EngagementID: engagementID,
		Reference:    strings.TrimSpace(req.Reference),
		Title:        strings.TrimSpace(req.Title),
		Objective:    req.Objective,
		Procedure:    req.Procedure,
		Finding:      req.Finding,
		Conclusion:   req.Conclusion,
	})
	if err != nil {
		return nil, err
	}
	resp := toResponse(*row)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, firmID, id uuid.UUID, req UpdateRequest) (*WorkingPaperResponse, error) {
	if err := s.ensureUnlocked(ctx, firmID, id); err != nil {
		return nil, err
	}
	row, err := s.repo.Update(ctx, firmID, id,
		strings.TrimSpace(req.Reference), strings.TrimSpace(req.Title),
		req.Objective, req.Procedure, req.Finding, req.Conclusion,
	)
	if err != nil {
		return nil, err
	}
	resp := toResponse(*row)
	return &resp, nil
}

func (s *Service) UpdateStatus(ctx context.Context, firmID, id, actorID uuid.UUID, status string) (*WorkingPaperResponse, error) {
	if !allowedStatuses[status] {
		return nil, ErrInvalidStatus
	}
	// A locked working paper is immutable (§17.3).
	if err := s.ensureUnlocked(ctx, firmID, id); err != nil {
		return nil, err
	}
	row, err := s.repo.UpdateStatus(ctx, firmID, id, actorID, status)
	if err != nil {
		return nil, err
	}
	resp := toResponse(*row)
	return &resp, nil
}

func (s *Service) Upload(ctx context.Context, firmID, id, uploadedBy uuid.UUID, fileName, mimeType string, size int64, r io.Reader) (*AttachmentResponse, error) {
	if err := s.ensureUnlocked(ctx, firmID, id); err != nil {
		return nil, err
	}
	key := "working-papers/" + id.String() + "/" + uuid.New().String()
	if err := s.storage.Save(ctx, key, r); err != nil {
		return nil, err
	}
	row, err := s.repo.AddAttachment(ctx, id, uploadedBy, fileName, key, mimeType, size)
	if err != nil {
		return nil, err
	}
	resp := toAttachment(*row)
	return &resp, nil
}

func (s *Service) OpenForDownload(ctx context.Context, firmID, attachmentID uuid.UUID) (name, mime string, rc io.ReadCloser, err error) {
	name, key, mime, err := s.repo.AttachmentForDownload(ctx, firmID, attachmentID)
	if err != nil {
		return "", "", nil, err
	}
	rc, err = s.storage.Open(ctx, key)
	if err != nil {
		return "", "", nil, err
	}
	return name, mime, rc, nil
}

// ensureUnlocked returns ErrNotFound if the WP doesn't exist (firm-scoped) or
// ErrLocked if it's already locked.
func (s *Service) ensureUnlocked(ctx context.Context, firmID, id uuid.UUID) error {
	row, err := s.repo.GetByID(ctx, firmID, id)
	if err != nil {
		return err
	}
	if row.Status == "locked" {
		return ErrLocked
	}
	return nil
}

func toResponse(r Row) WorkingPaperResponse {
	return WorkingPaperResponse{
		ID:             r.ID.String(),
		EngagementID:   r.EngagementID.String(),
		EngagementName: r.EngagementName,
		Reference:      r.Reference,
		Title:          r.Title,
		Objective:      r.Objective,
		Procedure:      r.Procedure,
		Finding:        r.Finding,
		Conclusion:     r.Conclusion,
		Status:         r.Status,
		PreparedBy:     r.PreparedByName,
		PreparedAt:     r.PreparedAt,
		ReviewedBy:     r.ReviewedByName,
		ReviewedAt:     r.ReviewedAt,
		LockedAt:       r.LockedAt,
		CreatedAt:      r.CreatedAt,
	}
}

func toAttachment(a AttachmentRow) AttachmentResponse {
	return AttachmentResponse{
		ID:        a.ID.String(),
		FileName:  a.FileName,
		MimeType:  a.MimeType,
		SizeBytes: a.SizeBytes,
		CreatedAt: a.CreatedAt,
	}
}
