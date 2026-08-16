package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry011/internal/domain"
)

type StationService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewStationService(repo Repository, clock Clock, ids IDGenerator) *StationService {
	return &StationService{repo: repo, clock: clock, ids: ids}
}

func (s *StationService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Station, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Station{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Station{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateStation(ctx, ws); err != nil {
		return domain.Station{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{StationID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.Station{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, StationID: ws.ID, Action: "station.create", TargetType: "station", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *StationService) Invite(ctx context.Context, actorID, stationID, email string, role domain.StationRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, stationID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageStation(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), StationID: stationID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, StationID: stationID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *StationService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{StationID: invite.StationID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *StationService) TransferOwnership(ctx context.Context, actorID, stationID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, stationID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, stationID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	station, err := s.repo.StationByID(ctx, stationID)
	if err != nil {
		return err
	}
	station.OwnerID = targetID
	station.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateStation(ctx, station); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, StationID: stationID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
