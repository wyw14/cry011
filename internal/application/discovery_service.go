package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry011/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, stationID string, filter SearchFilter) ([]domain.Parcel, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, stationID, actorID)
	parcels, err := s.repo.ListParcels(ctx, stationID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.Parcel, 0, len(parcels))
	for _, parcel := range parcels {
		if !domain.CanViewParcel(actor, parcel, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(parcel.Title+" "+parcel.Body), query) {
			continue
		}
		if filter.AuthorID != "" && parcel.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && parcel.Status != filter.Status {
			continue
		}
		if filter.From != nil && parcel.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && parcel.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(parcel.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, parcel)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.Parcel{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, stationID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, stationID, actorID)
	items, err := s.repo.ListActivities(ctx, stationID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.ParcelID == "" {
			visible = append(visible, item)
			continue
		}
		parcel, err := s.repo.ParcelByID(ctx, item.ParcelID)
		if err == nil && domain.CanViewParcel(actor, parcel, &member) {
			visible = append(visible, item)
		}
	}
	return visible, nil
}

func (s *DiscoveryService) StationStats(ctx context.Context, actorID, stationID string, now time.Time) (domain.Stats, error) {
	parcels, err := s.Search(ctx, actorID, stationID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleParcels: len(parcels)}
	for _, parcel := range parcels {
		if parcel.Status == domain.ParcelPublished {
			stats.Published++
		}
		if parcel.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[parcel.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, parcel.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
