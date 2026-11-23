package handlers

import (
	"maagi/internal/modules/maintenance/application/services"
)

type WorkOrderHandler struct {
	workOrderService *services.WorkOrderService
}

func NewWorkOrderHandler(
	workOrderService *services.WorkOrderService,
) *WorkOrderHandler {
	return &WorkOrderHandler{
		workOrderService: workOrderService,
	}
}
