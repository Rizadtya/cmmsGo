package events

import (
	"fmt"

	"go.laravel.com/broadcast"

	"app/models"
)

// Payloads carry only identifiers and status; routing IDs stay server-side
// because every subscriber on a channel receives the full payload.

type WorkOrderCreated struct {
	WorkOrderID  int64                  `json:"work_order_id"`
	TicketNumber string                 `json:"ticket_number"`
	Status       models.WorkOrderStatus `json:"status"`
	RequesterID  int64                  `json:"-"`
}

func (e WorkOrderCreated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{adminChannel(), userChannel(e.RequesterID)}
}

type WorkOrderAssigned struct {
	WorkOrderID        int64                  `json:"work_order_id"`
	TicketNumber       string                 `json:"ticket_number"`
	Status             models.WorkOrderStatus `json:"status"`
	RequesterID        int64                  `json:"-"`
	AssigneeID         int64                  `json:"-"`
	PreviousAssigneeID *int64                 `json:"-"`
}

func (e WorkOrderAssigned) BroadcastOn() []broadcast.Channel {
	chs := []broadcast.Channel{adminChannel(), workOrderChannel(e.WorkOrderID), userChannel(e.RequesterID), userChannel(e.AssigneeID)}
	if e.PreviousAssigneeID != nil {
		chs = append(chs, userChannel(*e.PreviousAssigneeID))
	}
	return chs
}

type WorkOrderStatusUpdated struct {
	WorkOrderID  int64                  `json:"work_order_id"`
	TicketNumber string                 `json:"ticket_number"`
	From         models.WorkOrderStatus `json:"from"`
	Status       models.WorkOrderStatus `json:"status"`
	RequesterID  int64                  `json:"-"`
	AssigneeID   *int64                 `json:"-"`
}

func (e WorkOrderStatusUpdated) BroadcastOn() []broadcast.Channel {
	return participantChannels(e.WorkOrderID, e.RequesterID, e.AssigneeID)
}

// WorkOrderUpdated covers priority/due date, attachments, and asset status changes.
type WorkOrderUpdated struct {
	WorkOrderID  int64                  `json:"work_order_id"`
	TicketNumber string                 `json:"ticket_number"`
	Status       models.WorkOrderStatus `json:"status"`
	RequesterID  int64                  `json:"-"`
	AssigneeID   *int64                 `json:"-"`
}

func (e WorkOrderUpdated) BroadcastOn() []broadcast.Channel {
	return participantChannels(e.WorkOrderID, e.RequesterID, e.AssigneeID)
}

func participantChannels(workOrderID, requesterID int64, assigneeID *int64) []broadcast.Channel {
	chs := []broadcast.Channel{adminChannel(), workOrderChannel(workOrderID), userChannel(requesterID)}
	if assigneeID != nil {
		chs = append(chs, userChannel(*assigneeID))
	}
	return chs
}

func adminChannel() broadcast.Channel { return broadcast.Private("work-orders") }

func workOrderChannel(id int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("work-orders.%d", id))
}

func userChannel(id int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("users.%d.work-orders", id))
}
