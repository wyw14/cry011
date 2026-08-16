package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry011/internal/domain"
)

func (s *Store) CreateParcel(ctx context.Context, parcel domain.Parcel) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.parcels[parcel.ID]; exists {
		return domain.ErrConflict
	}
	s.parcels[parcel.ID] = cloneParcel(parcel)
	return nil
}

func (s *Store) UpdateParcel(ctx context.Context, parcel domain.Parcel) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.parcels[parcel.ID]; !exists {
		return domain.ErrNotFound
	}
	s.parcels[parcel.ID] = cloneParcel(parcel)
	return nil
}

func (s *Store) ParcelByID(ctx context.Context, id string) (domain.Parcel, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Parcel{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	parcel, ok := s.parcels[id]
	if !ok {
		return domain.Parcel{}, domain.ErrNotFound
	}
	return cloneParcel(parcel), nil
}

func (s *Store) ListParcels(ctx context.Context, stationID string) ([]domain.Parcel, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Parcel, 0, len(s.parcels))
	for _, parcel := range s.parcels {
		if parcel.StationID == stationID && parcel.DeletedAt == nil {
			items = append(items, cloneParcel(parcel))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.parcels[comment.ParcelID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.ParcelID] = append(s.comments[comment.ParcelID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, parcelID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[parcelID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.StationID] = append(s.activities[activity.StationID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, stationID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[stationID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
