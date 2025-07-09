# Quota Limit Feature

## Overview

The quota limit feature allows administrators to set maximum quota limits for users/clients. When a user reaches their quota limit, they cannot upload more transactions until an administrator increases their quota or limit.

Each new client user automatically receives a default quota of 50 units. This allows them to start using the system immediately without requiring an administrator to manually assign quota.

## How It Works

### Quota Model

Each user has a quota record with the following fields:

- `Total`: The total quota allocated to the user (default is 50 for new users)
- `Used`: The amount of quota already used by the user
- `Limit`: The maximum quota allowed for the user (0 means unlimited)
- `Remaining`: Calculated as Total - Used (not stored in database)

### Quota Limits in Action

1. **Creating a Transaction**: 
   - When a user tries to create a new transaction, the system checks if they have reached their quota limit.
   - If the user's `Used` quota has reached or exceeded their `Limit`, the transaction creation is blocked.

2. **Adding Items to a Transaction**:
   - When adding items to a transaction, the system checks if the user has reached their quota limit.
   - If the user's `Used` quota has reached or exceeded their `Limit`, adding items is blocked.

3. **Updating Items in a Transaction**:
   - When updating items in a transaction, the system only blocks the operation if the user is adding more items than before and they've reached their quota limit.

### Admin Controls

Administrators can:

1. **Set Quota Limits**: Set a maximum quota limit for a user using the `/api/quota/admin/set-limit` endpoint.
2. **Check Quota Limits**: Check if adding a certain amount of quota would exceed a user's limit using the `/api/quota/admin/check-limit` endpoint.
3. **Add Quota**: Add quota to a user's account (up to their limit) using the `/api/quota/admin/add` endpoint.

## API Endpoints

### Set Quota Limit (Admin Only)

```
POST /api/quota/admin/set-limit
```

Request Body:
```json
{
  "gtipId": "user_id_from_gtip",
  "limit": 100
}
```

Response:
```json
{
  "data": null,
  "message": "Quota limit set successfully"
}
```

### Check Quota Limit (Admin Only)

```
POST /api/quota/admin/check-limit
```

Request Body:
```json
{
  "gtipId": "user_id_from_gtip",
  "amount": 50
}
```

Response (if allowed):
```json
{
  "data": {
    "allowed": true,
    "message": "Adding this quota is allowed"
  },
  "message": "Quota limit check completed"
}
```

Response (if not allowed):
```json
{
  "data": {
    "allowed": false,
    "message": "Adding this quota would exceed the user's quota limit"
  },
  "message": "Quota limit check completed"
}
```

## Memeriksa Kuota Pengguna

### Memeriksa Kuota Sendiri (Untuk Pengguna)

Pengguna dapat memeriksa sisa kuota mereka sendiri melalui endpoint berikut:

```
GET /api/quota/me
```

Response:
```json
{
  "data": {
    "id": 1,
    "createdAt": "2025-07-09T16:45:22.123Z",
    "updatedAt": "2025-07-09T16:45:22.123Z",
    "gtipId": "user_gtip_id",
    "userId": 123,
    "total": 50,
    "used": 20,
    "limit": 100,
    "remaining": 30,
    "packages": [],
    "usagePercentage": 40,
    "limitReached": false
  },
  "message": "Quota information retrieved successfully"
}
```

Response menampilkan informasi tambahan:
- `usagePercentage`: Persentase kuota yang telah digunakan (0-100)
- `limitReached`: Menunjukkan apakah user telah mencapai batas kuota yang ditetapkan

## Future Enhancements

In the future, this feature will be extended to automatically increase a user's quota limit when they make a payment.
