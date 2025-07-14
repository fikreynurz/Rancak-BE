# Financial Record Management System

## Overview

This application provides a financial record management service for businesses with different service levels:

1. **Basic Financial Recording** - Without bank reconciliation and inventory
2. **Complete Financial Recording** - Including bank reconciliation and inventory
3. **Tax Reporting** - Based on the financial records

The system includes document management capabilities that allow users to upload invoices, receipts, and spreadsheets, which are then manually processed by recorders for accurate financial data entry.

## System Workflow

1. **User Posts Transaction Data**
   - Photos of transaction records
   - Sales receipts
   - Excel files
   - Any readable document

2. **System Receives Data**

3. **System Dispatches Data to Recorders**

4. **Recorder Posts Data to Temporary Database**

5. **Reviewer Checks the Records**
   - Statuses: Done, Not Done, Not True, Clarification needed

6. **If Correct, Data is Submitted to ERPNext**

7. **Monthly Financial Reports are Generated**

8. **User Monitors Reports and Recording Progress via the App**

## Quota System

The service operates on a quota-based payment system:
- Users purchase quota units (e.g., 1,000 units for 1 million IDR)
- Each transaction recording consumes 1 quota unit
- No recurring subscription fees

## Key Features

### Document Management
- Support for uploading various financial documents: invoices, receipts, and other documents
- Manual data entry by qualified recorders ensures high accuracy
- Spreadsheet processing to identify and map financial data columns
- Support for various document types: images, PDFs, spreadsheets
- Human verification of all financial data before submission to ERPNext
- See [Document Management](./docs/document-recognition.md) for more details

### Transaction Management
- Role-based workflow from client submission to accounting integration
- Status tracking and notifications
- Validation and verification at multiple stages

### ERPNext Integration
- Automatic creation of journal entries, invoices, and payments
- Financial report generation
- Company and account management

## Setup

### Prerequisites

- MySQL database
- Go 1.19 or higher
- ERPNext server
- OCR API key (for document recognition features)

### Environment Configuration

Set up the environment variables in `.env`:

```
# API URLs
API_URL_OPEN_FILE=https://g6rak.xyz.co.id/api/files/open
API_URL_AUTH=http://192.168.102.10:3101/api/auth
API_URL_TRANSACTION=http://192.168.102.10:3105/api/transactions

# ERPNext
ERPNEXT_BASE_URL=http://polbantech.com:8080
ERPNEXT_API_KEY=your_api_key
ERPNEXT_API_SECRET=your_api_secret

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=finance_manager
DB_SSL_MODE=disable

# Server
PORT=8080
ENVIRONMENT=development
UPLOAD_DIR=./uploads
```

### Running the Application

```bash
# Build the application
go build -o finance-manager cmd/app/main.go

# Run the application
./finance-manager
```

Or use the provided script:

```bash
# Windows
run.bat

# Linux/Mac
./run.sh
```

## API Documentation

### Authentication

Authentication is handled by the GTIP Authentication system. All protected routes require a valid GTIP token in the Authorization header.

### User Roles

- `FINANCIAL_CLIENT` - Clients who upload transactions
- `FINANCIAL_RECORDER` - Staff who record transactions
- `FINANCIAL_REVIEWER` - Staff who review recorded transactions
- `FINANCIAL_ADMIN` - Administrators who manage the system

### Transactions

- `POST /api/transactions` - Create a transaction
- `GET /api/transactions` - Get user transactions
- `GET /api/transactions/:id` - Get transaction details
- `GET /api/transactions/status` - Get transaction status

### Files

- `POST /api/transactions/:id/files` - Upload a document for a transaction
- `GET /api/transactions/files/:id` - Get a document file
- `DELETE /api/transactions/files/:id` - Delete a document file
- `POST /api/transactions/files/:id/process` - Process a document file

### Reports

- `GET /api/reports/financial` - Get financial reports
- `GET /api/reports/status` - Get transaction status report

### Quota

- `GET /api/quota` - Get user's quota
- `GET /api/quota/history` - Get user's quota history
- `POST /api/quota/admin/add` - Add quota to a user (admin only)
- `GET /api/quota/admin/user/:id` - Get a user's quota (admin only)

### User Management

- `GET /api/users/admin` - Get all users (paginated, admin only)
- `GET /api/users/admin/:id` - Get a specific user by ID (admin only)
- `GET /api/users/admin/clients` - Get all users with CEKK_USER role (admin only)
- `GET /api/users/admin/recorders` - Get all users with CEK2_RECO role (admin only)
- `GET /api/users/admin/reviewers` - Get all users with CEK2_REVI role (admin only)
- `GET /api/users/admin/admins` - Get all users with CEK2_ADMI role (admin only)
