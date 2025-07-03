# Authentication System

## Overview

This application uses the GTIP authentication system for user authentication and authorization. The system provides a centralized authentication service that issues tokens upon successful login.

## Authentication Flow

1. **Login Process**:
   - Users are redirected to the GTIP login page: `http://192.168.102.10:8120/sign-in?app_id=64a94ab6-0440-42ba-843b-1ce0c6c4e221&redirect_uri=/&state=finance-mger`
   - After successful authentication, the GTIP system provides a JWT token
   - This token contains user information including ID, name, and roles

2. **Using the Token**:
   - Include the token in all API requests using the Authorization header:
     ```
     Authorization: Bearer YOUR_TOKEN_HERE
     ```
   - The system will validate the token with every request
   - User information will be extracted from the token and stored in context:
     - User ID: `gtip_user_pk`
     - User Email: `gtip_user_email`
     - User Roles: `gtipUserRole` (camelCase as per supervisor's instruction)

3. **Role-Based Access Control**:
   - The system uses role-based access control to restrict access to certain endpoints
   - Available roles:
     - `CEKK_USER`: Client who uploads transactions
     - `CEK2_RECO`: Recorder who processes transactions
     - `CEK2_REVI`: Reviewer who checks processed transactions
     - `CEK2_ADMI`: Administrator
     - `CEK2_SADMI`: Super Administrator

## Token Format

The token contains the following information:

```json
{
  "id": "USER_ID",
  "deviceName": "DEVICE_NAME",
  "fullName": "USER_FULL_NAME",
  "exp": EXPIRATION_TIME,
  "iat": ISSUED_AT_TIME
}
```

Additional user information including roles is retrieved from the GTIP system when the token is validated.

## API Access Examples

### Client Access (CEKK_USER)
- Can upload documents
- Can view their own transactions
- Cannot access recorder or reviewer functions

### Recorder Access (CEK2_RECO)
- Can access transaction recording endpoints
- Can view assigned transactions
- Cannot review transactions

### Reviewer Access (CEK2_REVI)
- Can access transaction review endpoints
- Can approve or reject processed transactions
- Cannot directly modify transaction data

### Administrator Access (CEK2_ADMI)
- Can access all endpoints
- Can assign transactions to recorders and reviewers
- Can manage user quotas
