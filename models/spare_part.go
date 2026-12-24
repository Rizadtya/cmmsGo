package models

import "time"

type SparePart struct {
	ID          int64     `json:"id"`
	PartNumber  string    `json:"part_number"`
	Name        string    `json:"name"`
	Unit        string    `json:"unit"`
	Stock       int       `json:"stock"`
	MinStock    int       `json:"min_stock"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LowStock reports whether stock has fallen to or below the reorder level.
func (p SparePart) LowStock() bool { return p.Stock <= p.MinStock }

func (p SparePart) Audit() map[string]any {
	return map[string]any{
		"part_number": p.PartNumber,
		"name":        p.Name,
		"unit":        p.Unit,
		"stock":       p.Stock,
		"min_stock":   p.MinStock,
		"description": deref(p.Description),
	}
}

// WorkOrderSparePart is one stock withdrawal against a work order.
type WorkOrderSparePart struct {
	ID          int64     `json:"id"`
	WorkOrderID int64     `json:"work_order_id"`
	SparePartID int64     `json:"spare_part_id"`
	Quantity    int       `json:"quantity"`
	UsedBy      int64     `json:"used_by"`
	CreatedAt   time.Time `json:"created_at" db:",default"`

	SparePart *SparePart `json:"spare_part,omitzero" model:"belongs_to"`
	User      *User      `json:"user,omitzero" model:"belongs_to,foreign_key=used_by"`
}
