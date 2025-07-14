# Admin User Management API

This document describes the Admin User Management API endpoints, which allow administrators to manage users in the system.

## Authorization

All endpoints in this API require administrator privileges. The user must be authenticated and have the `ADMIN` role.

## Endpoints

### Get All Users

Retrieves a paginated list of all users in the system.

- **URL**: `/api/users/admin`
- **Method**: `GET`
- **Auth Required**: Yes (Admin role)
- **Query Parameters**:
  - `page` - Page number (default: 1)
  - `pageSize` - Number of items per page (default: 10, max: 100)
- **Success Response**:
  - **Code**: 200 OK
  - **Content Example**:
    ```json
    {
      "status": "success",
      "message": "Users retrieved successfully",
      "data": {
        "users": [
          {
            "id": 1,
            "gtipId": "user123",
            "email": "user@example.com",
            "fullName": "John Doe",
            "phoneNumber": "1234567890",
            "role": "CLIENT",
            "tenantName": "Example Corp",
            "tenantId": "tenant123",
            "createdAt": "2023-01-01T00:00:00Z",
            "updatedAt": "2023-01-01T00:00:00Z"
          },
          // More users...
        ],
        "total": 50,
        "page": 1,
        "pageSize": 10,
        "totalPages": 5,
        "currentPage": 1
      }
    }
    ```

### Get User by ID

Retrieves a specific user by their ID.

- **URL**: `/api/users/admin/:id`
- **Method**: `GET`
- **Auth Required**: Yes (Admin role)
- **URL Parameters**:
  - `id` - User ID
- **Success Response**:
  - **Code**: 200 OK
  - **Content Example**:
    ```json
    {
      "status": "success",
      "message": "User retrieved successfully",
      "data": {
        "id": 1,
        "gtipId": "user123",
        "email": "user@example.com",
        "fullName": "John Doe",
        "phoneNumber": "1234567890",
        "role": "CLIENT",
        "tenantName": "Example Corp",
        "tenantId": "tenant123",
        "createdAt": "2023-01-01T00:00:00Z",
        "updatedAt": "2023-01-01T00:00:00Z"
      }
    }
    ```

### Get All Clients

Retrieves all users with the CEKK_USER role.

- **URL**: `/api/users/admin/clients`
- **Method**: `GET`
- **Auth Required**: Yes (Admin role)
- **Success Response**:
  - **Code**: 200 OK
  - **Content Example**:
    ```json
    {
      "status": "success",
      "message": "Clients retrieved successfully",
      "data": {
        "clients": [
          {
            "id": 1,
            "gtipId": "user123",
            "email": "user@example.com",
            "fullName": "John Doe",
            "phoneNumber": "1234567890",
            "role": "CLIENT",
            "tenantName": "Example Corp",
            "tenantId": "tenant123",
            "createdAt": "2023-01-01T00:00:00Z",
            "updatedAt": "2023-01-01T00:00:00Z"
          },
          // More clients...
        ],
        "count": 20
      }
    }
    ```

### Get All Recorders

Retrieves all users with the CEK2_RECO role.

- **URL**: `/api/users/admin/recorders`
- **Method**: `GET`
- **Auth Required**: Yes (Admin role)
- **Success Response**:
  - **Code**: 200 OK
  - **Content Example**:
    ```json
    {
      "status": "success",
      "message": "Recorders retrieved successfully",
      "data": {
        "recorders": [
          {
            "id": 2,
            "gtipId": "recorder123",
            "email": "recorder@example.com",
            "fullName": "Jane Smith",
            "phoneNumber": "1234567890",
            "role": "RECORDER",
            "tenantName": "Example Corp",
            "tenantId": "tenant123",
            "createdAt": "2023-01-01T00:00:00Z",
            "updatedAt": "2023-01-01T00:00:00Z"
          },
          // More recorders...
        ],
        "count": 5
      }
    }
    ```

### Get All Reviewers

Retrieves all users with the CEK2_REVI role.

- **URL**: `/api/users/admin/reviewers`
- **Method**: `GET`
- **Auth Required**: Yes (Admin role)
- **Success Response**:
  - **Code**: 200 OK
  - **Content Example**:
    ```json
    {
      "status": "success",
      "message": "Reviewers retrieved successfully",
      "data": {
        "reviewers": [
          {
            "id": 3,
            "gtipId": "reviewer123",
            "email": "reviewer@example.com",
            "fullName": "Bob Johnson",
            "phoneNumber": "1234567890",
            "role": "REVIEWER",
            "tenantName": "Example Corp",
            "tenantId": "tenant123",
            "createdAt": "2023-01-01T00:00:00Z",
            "updatedAt": "2023-01-01T00:00:00Z"
          },
          // More reviewers...
        ],
        "count": 3
      }
    }
    ```

### Get All Admins

Retrieves all users with the CEK2_ADMI role.

- **URL**: `/api/users/admin/admins`
- **Method**: `GET`
- **Auth Required**: Yes (Admin role)
- **Success Response**:
  - **Code**: 200 OK
  - **Content Example**:
    ```json
    {
      "status": "success",
      "message": "Admins retrieved successfully",
      "data": {
        "admins": [
          {
            "id": 4,
            "gtipId": "admin123",
            "email": "admin@example.com",
            "fullName": "Admin User",
            "phoneNumber": "1234567890",
            "role": "ADMIN",
            "tenantName": "Example Corp",
            "tenantId": "tenant123",
            "createdAt": "2023-01-01T00:00:00Z",
            "updatedAt": "2023-01-01T00:00:00Z"
          },
          // More admins...
        ],
        "count": 2
      }
    }
    ```

## Error Responses

All endpoints can return the following error responses:

- **Unauthorized**:
  - **Code**: 401 Unauthorized
  - **Content Example**:
    ```json
    {
      "status": "error",
      "code": 401,
      "message": "Unauthorized",
      "detail": "You do not have permission to access this resource"
    }
    ```

- **Internal Server Error**:
  - **Code**: 500 Internal Server Error
  - **Content Example**:
    ```json
    {
      "status": "error",
      "code": 500,
      "message": "Failed to retrieve users",
      "detail": "Error details"
    }
    ```

- **Bad Request**:
  - **Code**: 400 Bad Request
  - **Content Example**:
    ```json
    {
      "status": "error",
      "code": 400,
      "message": "Invalid user ID",
      "detail": "Error details"
    }
    ```
