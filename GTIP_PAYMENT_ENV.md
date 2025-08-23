# GTIP Payment Integration - Environment Variables

## Required Environment Variables for Payment Integration

Add the following environment variables to your `.env` file:

```bash
# GTIP Payment Gateway Configuration
GTIP_BASE_URL=http://192.168.102.10:3105/api
GTIP_SECURITY_KEY=your-generated-security-key-from-gtip
GTIP_TENANT_PK=29

# Alternative for Production
# GTIP_BASE_URL=http://192.168.80.26/api
```

## Environment Variables Explanation

- **GTIP_BASE_URL**: Base URL of the GTIP payment gateway API
  - Development: `http://192.168.102.10:3105/api`
  - Production: `http://192.168.80.26/api`

- **GTIP_SECURITY_KEY**: Security key provided by GTIP payment gateway for API authentication
  - This should be kept secret and never exposed in client-side code
  - Contact your GTIP payment gateway administrator to obtain this key

- **GTIP_TENANT_PK**: Tenant primary key (typically 29 based on documentation)
  - This identifies your organization/tenant in the GTIP system

## Security Notes

⚠️ **IMPORTANT**: 
- Never commit your actual `GTIP_SECURITY_KEY` to version control
- Keep the security key secure as it provides access to payment operations
- The security key should only be used from server-side code, never from client applications

## Example .env Entry

```bash
# Add these to your .env file
GTIP_BASE_URL=http://192.168.102.10:3105/api
GTIP_SECURITY_KEY=generated-security-key
GTIP_TENANT_PK=29
```
