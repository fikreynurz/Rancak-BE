# Transaction DTO Methods Documentation

This document describes the Data Transfer Object (DTO) methods implemented in the TransactionService to provide transaction data enriched with user names.

## Background

The TransactionService has been extended with DTO methods that fetch transaction data along with user names for the transaction owner, recorder, and reviewer. These methods are essential for displaying user-friendly information in the UI.

## Implemented Methods

### 1. GetTransactionDTOByID

```go
func (s *TransactionService) GetTransactionDTOByID(id uint) (*models.TransactionDTO, error)
```

- **Purpose**: Retrieves a single transaction by ID and enriches it with user names.
- **Parameters**: 
  - `id`: The transaction ID to retrieve
- **Returns**: A pointer to a TransactionDTO containing the transaction data with user names, or an error.

### 2. GetTransactionsDTOByUserGTIPID

```go
func (s *TransactionService) GetTransactionsDTOByUserGTIPID(gtipID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error)
```

- **Purpose**: Retrieves transactions belonging to a user identified by GTIP ID with pagination and filtering.
- **Parameters**:
  - `gtipID`: The GTIP ID of the transaction owner
  - `page`: The page number (1-based)
  - `pageSize`: The number of items per page
  - `status`: Optional filter for transaction status
  - `startDate`: Optional filter for minimum document date
  - `endDate`: Optional filter for maximum document date
- **Returns**: A slice of TransactionDTOs, the total count of matching records, and an error if any.

### 3. GetRecorderAssignmentsByGTIPID

```go
func (s *TransactionService) GetRecorderAssignmentsByGTIPID(recorderGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.Transaction, int64, error)
```

- **Purpose**: Retrieves transactions assigned to a recorder identified by GTIP ID with pagination and filtering.
- **Parameters**: Same as GetTransactionsDTOByUserGTIPID but for recorder assignments.
- **Returns**: A slice of Transaction models, the total count of matching records, and an error if any.

### 4. GetRecorderAssignmentsDTOByGTIPID

```go
func (s *TransactionService) GetRecorderAssignmentsDTOByGTIPID(recorderGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error)
```

- **Purpose**: Same as GetRecorderAssignmentsByGTIPID but returns DTOs enriched with user names.
- **Parameters**: Same as GetRecorderAssignmentsByGTIPID.
- **Returns**: A slice of TransactionDTOs, the total count of matching records, and an error if any.

### 5. GetReviewerAssignmentsByGTIPID

```go
func (s *TransactionService) GetReviewerAssignmentsByGTIPID(reviewerGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.Transaction, int64, error)
```

- **Purpose**: Retrieves transactions assigned to a reviewer identified by GTIP ID with pagination and filtering.
- **Parameters**: Same as GetTransactionsDTOByUserGTIPID but for reviewer assignments.
- **Returns**: A slice of Transaction models, the total count of matching records, and an error if any.

### 6. GetReviewerAssignmentsDTOByGTIPID

```go
func (s *TransactionService) GetReviewerAssignmentsDTOByGTIPID(reviewerGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error)
```

- **Purpose**: Same as GetReviewerAssignmentsByGTIPID but returns DTOs enriched with user names.
- **Parameters**: Same as GetReviewerAssignmentsByGTIPID.
- **Returns**: A slice of TransactionDTOs, the total count of matching records, and an error if any.

## UserInfoService Extension

The UserInfoService has been extended with a new method:

```go
func (s *UserInfoService) GetUserNamesMap(gtipIDs []string) (map[string]string, error)
```

This is an alias for `GetUserMapByGTIPIDs` to provide consistent naming across the codebase.

## Usage Example

Example usage in a handler method:

```go
// Get transaction with user names
transaction, err := transactionService.GetTransactionDTOByID(id)
if err != nil {
    // Handle error
}

// The transaction.UserFullName, transaction.RecorderFullName, and 
// transaction.ReviewerFullName fields will be populated with full names
```
