package handlers

import (
	"encoding/json"
	"finance-manager/models"
	"finance-manager/services"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ItemMigrationHandler struct {
	db             *gorm.DB
	erpNextService *services.ERPNextProxyService
}

func NewItemMigrationHandler(db *gorm.DB, erpNextService *services.ERPNextProxyService) *ItemMigrationHandler {
	return &ItemMigrationHandler{
		db:             db,
		erpNextService: erpNextService,
	}
}

// PopulateItemNames populates empty item_name fields with data from ERPNext
func (h *ItemMigrationHandler) PopulateItemNames(c *gin.Context) {
	transactionIDStr := c.Query("transactionId")

	var transactionItems []models.TransactionItem
	var err error

	if transactionIDStr != "" {
		// Update specific transaction
		transactionID, err := strconv.ParseUint(transactionIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid transaction ID",
				err.Error(),
			))
			return
		}

		err = h.db.Where("transaction_id = ? AND (item_name = '' OR item_name IS NULL)", transactionID).Find(&transactionItems).Error
	} else {
		// Update all transactions with empty item_name
		err = h.db.Where("item_name = '' OR item_name IS NULL").Find(&transactionItems).Error
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get transaction items",
			err.Error(),
		))
		return
	}

	updatedCount := 0
	failedCount := 0

	for _, item := range transactionItems {
		if item.ItemCode == "" {
			continue
		}

		// Get item details from ERPNext
		itemData, err := h.erpNextService.GetItemByCode(item.ItemCode)
		if err != nil {
			failedCount++
			continue
		}

		// Parse ERPNext response to extract item_name
		var erpResponse struct {
			Data struct {
				ItemName string `json:"item_name"`
			} `json:"data"`
		}

		if err := json.Unmarshal(itemData, &erpResponse); err != nil {
			log.Printf("Failed to parse ERPNext response for item %s: %v", item.ItemCode, err)
			failedCount++
			continue
		}

		if erpResponse.Data.ItemName != "" {
			// Update item_name in database
			err = h.db.Model(&item).Update("item_name", erpResponse.Data.ItemName).Error
			if err != nil {
				log.Printf("Failed to update item_name for item %s: %v", item.ItemCode, err)
				failedCount++
			} else {
				log.Printf("✅ Updated item_name for %s: %s", item.ItemCode, erpResponse.Data.ItemName)
				updatedCount++
			}
		} else {
			log.Printf("⚠️ No item_name found for item %s", item.ItemCode)
			failedCount++
		}
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"totalItems": len(transactionItems),
			"updated":    updatedCount,
			"failed":     failedCount,
		},
		"Item names populated successfully",
	))
}
