package domain

import "time"

type ParcelVisibility string

const (
	VisibilityPublic    ParcelVisibility = "public"
	VisibilityStation ParcelVisibility = "station"
	VisibilityPrivate   ParcelVisibility = "private"
)

type ParcelStatus string

const (
	ParcelDraft     ParcelStatus = "draft"
	ParcelPublished ParcelStatus = "published"
	ParcelArchived  ParcelStatus = "archived"
)

type Parcel struct {
	ID          string         `json:"id"`
	StationID string         `json:"station_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  ParcelVisibility `json:"visibility"`
	Status      ParcelStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	ParcelID    string    `json:"parcel_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c Parcel) CanTransition(to ParcelStatus) bool {
	switch c.Status {
	case ParcelDraft:
		return to == ParcelPublished || to == ParcelArchived
	case ParcelPublished:
		return to == ParcelArchived || to == ParcelDraft
	case ParcelArchived:
		return to == ParcelDraft
	default:
		return false
	}
}

func CanViewParcel(actor User, parcel Parcel, member *Membership) bool {
	if actor.Status != UserActive || parcel.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if parcel.CreatorID == actor.ID || parcel.AssigneeID == actor.ID {
		return true
	}
	switch parcel.Visibility {
	case VisibilityPublic:
		return parcel.Status == ParcelPublished
	case VisibilityStation:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditParcel(actor User, parcel Parcel, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == parcel.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
