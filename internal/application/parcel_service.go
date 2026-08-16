package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry011/internal/domain"
)

type ParcelService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateParcelInput struct {
	StationID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.ParcelVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewParcelService(repo Repository, clock Clock, ids IDGenerator) *ParcelService {
	return &ParcelService{repo: repo, clock: clock, ids: ids}
}

func (s *ParcelService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateParcelInput, meta RequestMeta) (domain.Parcel, error) {
	member, err := s.repo.Membership(ctx, in.StationID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.Parcel{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.Parcel{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.StationID, actorID, "parcel.create", idempotencyKey)
	parcelID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		parcel := domain.Parcel{ID: s.ids.New(), StationID: in.StationID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.ParcelDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateParcel(ctx, parcel); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), StationID: in.StationID, ActorID: actorID, ParcelID: parcel.ID, Kind: "parcel.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, StationID: in.StationID, Action: "parcel.create", TargetType: "parcel", TargetID: parcel.ID, RequestID: meta.RequestID, CreatedAt: now})
		return parcel.ID, nil
	})
	if err != nil {
		return domain.Parcel{}, err
	}
	return s.repo.ParcelByID(ctx, parcelID)
}

func (s *ParcelService) Transition(ctx context.Context, actorID, parcelID string, to domain.ParcelStatus, meta RequestMeta) (domain.Parcel, error) {
	parcel, err := s.repo.ParcelByID(ctx, parcelID)
	if err != nil {
		return domain.Parcel{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Parcel{}, err
	}
	member, _ := s.repo.Membership(ctx, parcel.StationID, actorID)
	if !domain.CanEditParcel(actor, parcel, &member) || !parcel.CanTransition(to) {
		return domain.Parcel{}, domain.ErrForbidden
	}
	parcel.Status = to
	parcel.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateParcel(ctx, parcel); err != nil {
		return domain.Parcel{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), StationID: parcel.StationID, ActorID: actorID, ParcelID: parcel.ID, Kind: "parcel." + string(to), CreatedAt: parcel.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, StationID: parcel.StationID, Action: "parcel.transition", TargetType: "parcel", TargetID: parcel.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: parcel.UpdatedAt})
	return parcel, nil
}
