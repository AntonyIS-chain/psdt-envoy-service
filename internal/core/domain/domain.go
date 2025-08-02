package domain

import "time"

type App struct {
	ID          string `json:"id" gorm:"primaryKey"`
	Name        string `json:"name"`
	OwnerID     string `json:"owner_id"`
	Status      string `json:"status"`      // DRAFT, APPROVED, REJECTED, ARCHIVED
	Environment string `json:"environment"` // SANDBOX or PRODUCTION
	AppType     string `json:"app_type,omitempty"`

	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`

	Description      string   `json:"description,omitempty"`
	RedirectURIs     []string `json:"redirect_uris" gorm:"type:jsonb;serializer:json"` // Removed deprecated `serializer:json`
	SubscribedAPIIDs []string `json:"subscribed_api_ids" gorm:"type:jsonb;serializer:json"` // Make sure your GORM JSON handling supports this

	CreatedBy string    `json:"created_by"`
	UpdatedBy string    `json:"updated_by"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type AppAPISubscription struct {
	AppID string `gorm:"primaryKey"`
	APIID string `gorm:"primaryKey"`
}
