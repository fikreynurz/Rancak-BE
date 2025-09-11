package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// TransactionNoteHandler handles HTTP requests for transaction notes
type TransactionNoteHandler struct {
	noteService        *services.TransactionNoteService
	transactionService *services.TransactionService
	userInfoService    *services.UserInfoService
}

// NewTransactionNoteHandler creates a new transaction note handler
func NewTransactionNoteHandler(
	noteService *services.TransactionNoteService,
	transactionService *services.TransactionService,
	userInfoService *services.UserInfoService,
) *TransactionNoteHandler {
	return &TransactionNoteHandler{
		noteService:        noteService,
		transactionService: transactionService,
		userInfoService:    userInfoService,
	}
}

// CreateNote creates a new note for a transaction
func (h *TransactionNoteHandler) CreateNote(c *gin.Context) {
	transactionID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid transaction ID",
			err.Error(),
		))
		return
	}

	var input struct {
		Note     string `json:"note" binding:"required"`
		NoteType string `json:"noteType"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Get user info from context (set by auth middleware)
	userGTIPID := c.MustGet(models.GtipUserIDKey).(string)

	// Check if user can add note to this transaction
	canAdd, err := h.noteService.CanUserAddNote(uint(transactionID), userGTIPID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Error checking permissions",
			err.Error(),
		))
		return
	}

	if !canAdd {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Cannot add note at this stage",
			"You can only add feedback to recorded, submitted, or approved transactions that you own",
		))
		return
	}

	// Get user name for the note
	user, err := h.userInfoService.GetUserByGTIPID(userGTIPID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Error getting user info",
			err.Error(),
		))
		return
	}

	// Set default note type if not provided
	noteType := models.NoteTypeFeedback // Default to feedback
	if input.NoteType != "" {
		noteType = models.NoteType(input.NoteType)
	}

	// Create the note
	note := models.TransactionNote{
		TransactionID: uint(transactionID),
		UserGTIPID:    userGTIPID,
		UserName:      user.FullName,
		Note:          input.Note,
		NoteType:      noteType,
	}

	if err := h.noteService.CreateNote(&note); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to create note",
			err.Error(),
		))
		return
	}

	// Update transaction status to 'need_correction'
	// This uses the existing transaction service method with status update
	if err := h.updateTransactionStatusToNeedCorrection(uint(transactionID)); err != nil {
		// Note was created successfully, but status update failed
		// This is not critical, so we'll log it but still return success
		// TODO: Log this error properly
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(note, "Note added successfully"))
}

// GetTransactionNotes gets all notes for a transaction
func (h *TransactionNoteHandler) GetTransactionNotes(c *gin.Context) {
	transactionID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid transaction ID",
			err.Error(),
		))
		return
	}

	notes, err := h.noteService.GetNotesByTransactionID(uint(transactionID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get notes",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(notes, "Notes retrieved successfully"))
}

// updateTransactionStatusToNeedCorrection updates transaction status to need_correction
func (h *TransactionNoteHandler) updateTransactionStatusToNeedCorrection(transactionID uint) error {
	// Get the current transaction first to ensure it exists and get old status
	currentTx, err := h.transactionService.GetTransactionByID(transactionID)
	if err != nil {
		return err
	}

	// Only update status if it's currently recorded, submitted or approved
	if currentTx.Status == models.TransactionStatusRecorded ||
		currentTx.Status == models.TransactionStatusSubmitted ||
		currentTx.Status == models.TransactionStatusApproved {
		// Update the status using the existing method
		return h.transactionService.UpdateTransactionStatusOnly(transactionID, models.TransactionStatusNeedCorrection)
	}

	return nil
}
