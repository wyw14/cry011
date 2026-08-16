package memory

import (
	"context"
	"errors"

	"github.com/wyw14/cry011/internal/domain"
)

func (s *Store) CreateStation(ctx context.Context, ws domain.Station) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.stations[ws.ID]; exists {
		return domain.ErrConflict
	}
	s.stations[ws.ID] = ws
	return nil
}

func (s *Store) UpdateStation(ctx context.Context, ws domain.Station) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.stations[ws.ID]; !exists {
		return domain.ErrNotFound
	}
	s.stations[ws.ID] = ws
	return nil
}

func (s *Store) StationByID(ctx context.Context, id string) (domain.Station, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Station{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.stations[id]
	if !ok {
		return domain.Station{}, domain.ErrNotFound
	}
	return ws, nil
}

func (s *Store) ListStations(ctx context.Context) ([]domain.Station, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Station, 0, len(s.stations))
	for _, ws := range s.stations {
		items = append(items, ws)
	}
	return items, nil
}

func (s *Store) UpsertMembership(ctx context.Context, member domain.Membership) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	if fail && member.Role == domain.RoleOwner {
		return errors.New("simulated membership update failure")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[member.StationID] == nil {
		s.members[member.StationID] = map[string]domain.Membership{}
	}
	s.members[member.StationID][member.UserID] = member
	return nil
}

func (s *Store) Membership(ctx context.Context, stationID, userID string) (domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Membership{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[stationID][userID]
	if !ok {
		return domain.Membership{}, domain.ErrNotFound
	}
	return member, nil
}

func (s *Store) ListMemberships(ctx context.Context, stationID string) ([]domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Membership, 0, len(s.members[stationID]))
	for _, member := range s.members[stationID] {
		items = append(items, member)
	}
	return items, nil
}

func (s *Store) TransferOwnership(ctx context.Context, stationID, fromID, toID string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ws, ok := s.stations[stationID]
	if !ok {
		return domain.ErrNotFound
	}
	from, fromOK := s.members[stationID][fromID]
	to, toOK := s.members[stationID][toID]
	if !fromOK || !toOK || ws.OwnerID != fromID {
		return domain.ErrInvalidTransition
	}
	ws.OwnerID = toID
	s.stations[stationID] = ws
	if fail {
		return errors.New("simulated transaction failure")
	}
	from.Role = domain.RoleAdmin
	to.Role = domain.RoleOwner
	s.members[stationID][fromID] = from
	s.members[stationID][toID] = to
	return nil
}

func (s *Store) CreateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := s.wait(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; exists {
		return domain.ErrConflict
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Invitation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	invite, ok := s.invites[id]
	if !ok {
		return domain.Invitation{}, domain.ErrNotFound
	}
	return invite, nil
}

func (s *Store) UpdateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; !exists {
		return domain.ErrNotFound
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) ListInvitations(ctx context.Context, stationID string) ([]domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Invitation{}
	for _, invite := range s.invites {
		if invite.StationID == stationID {
			items = append(items, invite)
		}
	}
	return items, nil
}
