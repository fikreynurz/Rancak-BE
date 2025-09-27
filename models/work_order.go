package models

import (
	"time"
)

// WorkOrder represents a work order for manufacturing
type WorkOrder struct {
	Base
	CompanyID        uint            `gorm:"column:company_id;index" json:"companyId"`
	Company          Company         `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"company,omitempty"`
	ERPNextName      string          `gorm:"column:erp_next_name;type:varchar(100);uniqueIndex" json:"erpNextName"` // Work Order name from ERPNext
	ProductionItem   string          `gorm:"column:production_item;type:varchar(100)" json:"productionItem"`
	ItemName         string          `gorm:"column:item_name;type:varchar(255)" json:"itemName"`
	BOMNo            string          `gorm:"column:bom_no;type:varchar(100)" json:"bomNo"`
	Qty              float64         `gorm:"column:qty" json:"qty"`
	Status           string          `gorm:"column:status;type:varchar(50);default:'Draft'" json:"status"`
	SourceWarehouse  string          `gorm:"column:source_warehouse;type:varchar(100)" json:"sourceWarehouse"`
	FGWarehouse      string          `gorm:"column:fg_warehouse;type:varchar(100)" json:"fgWarehouse"`
	WIPWarehouse     string          `gorm:"column:wip_warehouse;type:varchar(100)" json:"wipWarehouse"`
	PlannedStartDate *time.Time      `gorm:"column:planned_start_date" json:"plannedStartDate"`
	ActualStartDate  *time.Time      `gorm:"column:actual_start_date" json:"actualStartDate"`
	ActualEndDate    *time.Time      `gorm:"column:actual_end_date" json:"actualEndDate"`
	RequiredItems    []WorkOrderItem `gorm:"foreignKey:WorkOrderID" json:"requiredItems,omitempty"`
	CreatedByGTIPID  string          `gorm:"column:created_by_gt_ip_id;type:varchar(100);index" json:"createdByGtipId"`
	UpdatedByGTIPID  string          `gorm:"column:updated_by_gt_ip_id;type:varchar(100);index" json:"updatedByGtipId"`
}

// WorkOrderItem represents required items for a work order
type WorkOrderItem struct {
	Base
	WorkOrderID          uint      `gorm:"column:work_order_id;index" json:"workOrderId"`
	WorkOrder            WorkOrder `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	ItemCode             string    `gorm:"column:item_code;type:varchar(100)" json:"itemCode"`
	ItemName             string    `gorm:"column:item_name;type:varchar(255)" json:"itemName"`
	Description          string    `gorm:"column:description;type:text" json:"description"`
	RequiredQty          float64   `gorm:"column:required_qty" json:"requiredQty"`
	Rate                 float64   `gorm:"column:rate" json:"rate"`
	Amount               float64   `gorm:"column:amount" json:"amount"`
	TransferredQty       float64   `gorm:"column:transferred_qty;default:0" json:"transferredQty"`
	ConsumedQty          float64   `gorm:"column:consumed_qty;default:0" json:"consumedQty"`
	AvailableQtyAtSource float64   `gorm:"column:available_qty_at_source" json:"availableQtyAtSource"`
	AvailableQtyAtWIP    float64   `gorm:"column:available_qty_at_wip" json:"availableQtyAtWIP"`
}

// CreateWorkOrderRequest represents the request to create a work order
type CreateWorkOrderRequest struct {
	Company         string  `json:"company"` // Optional company name
	ProductionItem  string  `json:"productionItem" binding:"required"`
	BOMNo           string  `json:"bomNo" binding:"required"`
	Qty             float64 `json:"qty" binding:"required,min=0.01"`
	SourceWarehouse string  `json:"sourceWarehouse" binding:"required"`
	FGWarehouse     string  `json:"fgWarehouse" binding:"required"`
	WIPWarehouse    string  `json:"wipWarehouse" binding:"required"`
}

// WorkOrderResponse represents the response from ERPNext work order creation
type WorkOrderResponse struct {
	Data WorkOrderData `json:"data"`
}

// WorkOrderData represents the work order data from ERPNext
type WorkOrderData struct {
	Name             string              `json:"name"`
	Owner            string              `json:"owner"`
	Creation         string              `json:"creation"`
	Modified         string              `json:"modified"`
	ModifiedBy       string              `json:"modified_by"`
	DocStatus        int                 `json:"docstatus"`
	Status           string              `json:"status"`
	ProductionItem   string              `json:"production_item"`
	ItemName         string              `json:"item_name"`
	BOMNo            string              `json:"bom_no"`
	Company          string              `json:"company"`
	Qty              float64             `json:"qty"`
	SourceWarehouse  string              `json:"source_warehouse"`
	WIPWarehouse     string              `json:"wip_warehouse"`
	FGWarehouse      string              `json:"fg_warehouse"`
	PlannedStartDate string              `json:"planned_start_date"`
	StockUOM         string              `json:"stock_uom"`
	RequiredItems    []WorkOrderItemData `json:"required_items"`
	Operations       []interface{}       `json:"operations"`
}

// WorkOrderItemData represents required item data from ERPNext
type WorkOrderItemData struct {
	Name                          string  `json:"name"`
	ItemCode                      string  `json:"item_code"`
	ItemName                      string  `json:"item_name"`
	Description                   string  `json:"description"`
	RequiredQty                   float64 `json:"required_qty"`
	Rate                          float64 `json:"rate"`
	Amount                        float64 `json:"amount"`
	TransferredQty                float64 `json:"transferred_qty"`
	ConsumedQty                   float64 `json:"consumed_qty"`
	AvailableQtyAtSourceWarehouse float64 `json:"available_qty_at_source_warehouse"`
	AvailableQtyAtWIPWarehouse    float64 `json:"available_qty_at_wip_warehouse"`
}

// TableName specifies the table name for WorkOrder model
func (WorkOrder) TableName() string {
	return "work_orders"
}

// TableName specifies the table name for WorkOrderItem model
func (WorkOrderItem) TableName() string {
	return "work_order_items"
}
