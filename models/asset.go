package models

import (
	"time"

	"go.laravel.com/date"
)

type AssetStatus string

type Criticality string

const (
	AssetOperational AssetStatus = "operational"
	AssetMaintenance AssetStatus = "maintenance"
	AssetDown        AssetStatus = "down"
	AssetRetired     AssetStatus = "retired"

	CriticalityLow      Criticality = "low"
	CriticalityMedium   Criticality = "medium"
	CriticalityHigh     Criticality = "high"
	CriticalityCritical Criticality = "critical"
)

var AssetCategories = []string{
	"production_machine", "hvac", "electrical", "utility", "vehicle", "it_network", "other",
}

type Asset struct {
	ID            int64       `json:"id"`
	AssetCode     string      `json:"asset_code"`
	Name          string      `json:"name"`
	Category      string      `json:"category"`
	LocationID    int64       `json:"location_id"`
	Status        AssetStatus `json:"status"`
	Criticality   Criticality `json:"criticality"`
	Brand         *string     `json:"brand"`
	Model         *string     `json:"model"`
	SerialNumber  *string     `json:"serial_number"`
	PurchaseDate  *date.Date  `json:"purchase_date"`
	WarrantyUntil *date.Date  `json:"warranty_until"`
	PhotoPath     *string     `json:"-"`
	Notes         *string     `json:"notes"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`

	Location *Location `json:"location,omitzero" model:"belongs_to"`
}

// PhotoReplaced is the "new" value logged for the photo field when one photo
// replaces another, a change the boolean "photo" snapshot cannot show.
const PhotoReplaced = "replaced"

// Audit records only whether a photo exists. The storage path never enters
// activity_logs.
func (a Asset) Audit() map[string]any {
	return map[string]any{
		"asset_code":     a.AssetCode,
		"name":           a.Name,
		"category":       a.Category,
		"location_id":    a.LocationID,
		"status":         string(a.Status),
		"criticality":    string(a.Criticality),
		"brand":          deref(a.Brand),
		"model":          deref(a.Model),
		"serial_number":  deref(a.SerialNumber),
		"purchase_date":  auditDate(a.PurchaseDate),
		"warranty_until": auditDate(a.WarrantyUntil),
		"photo":          a.PhotoPath != nil && *a.PhotoPath != "",
		"notes":          deref(a.Notes),
	}
}

func auditDate(d *date.Date) any {
	if d == nil {
		return nil
	}

	return d.Format(time.DateOnly)
}
