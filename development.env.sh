#!/bin/bash

echo ENV=development >> .env
echo GIN_MODE=debug >> .env

# API URLs
echo API_URL_OPEN_FILE=$API_URL_OPEN_FILE_DEV >> .env
echo API_URL_AUTH=$API_URL_AUTH_DEV >> .env
echo API_URL_TRANSACTION=$API_URL_TRANSACTION_DEV >> .env
echo GTIP_BASE_URL=$GTIP_BASE_URL_DEV >> .env
echo GTIP_SECURITY_KEY=$GTIP_SECURITY_KEY_DEV >> .env
echo GTIP_TENANT_MAP=$GTIP_TENANT_MAP_DEV >> .env

# Server ERPNext Kalanusa
echo ERPNEXT_BASE_URL=$ERPNEXT_BASE_URL_DEV >> .env
echo ERPNEXT_API_KEY=$ERPNEXT_API_KEY_DEV >> .env
echo ERPNEXT_API_SECRET=$ERPNEXT_API_SECRET_DEV >> .env

# Generate ERPNEXT_TOKEN from API_KEY and API_SECRET if not provided directly
if [ -n "$ERPNEXT_TOKEN_DEV" ]; then
    echo ERPNEXT_TOKEN=$ERPNEXT_TOKEN_DEV >> .env
    echo "✓ Using direct ERPNEXT_TOKEN_DEV"
else
    if [ -n "$ERPNEXT_API_KEY_DEV" ] && [ -n "$ERPNEXT_API_SECRET_DEV" ]; then
        echo ERPNEXT_TOKEN="token $ERPNEXT_API_KEY_DEV:$ERPNEXT_API_SECRET_DEV" >> .env
        echo "✓ Generated ERPNEXT_TOKEN from API_KEY and API_SECRET"
    else
        echo "✗ ERROR: Neither ERPNEXT_TOKEN_DEV nor (ERPNEXT_API_KEY_DEV + ERPNEXT_API_SECRET_DEV) are set!"
        echo "✗ This will cause ERPNext authentication failures!"
        exit 1
    fi
fi

# token c7f560dd773a014:2e7ca7d0d9f7b7a

echo EXTERNAL_API_SECURITY_KEY=$EXTERNAL_API_SECURITY_KEY >> .env

# Firebase Push Notifications
echo FIREBASE_SERVICE_ACCOUNT_PATH=$FIREBASE_SERVICE_ACCOUNT_PATH_DEV >> .env
echo FIREBASE_PROJECT_ID=$FIREBASE_PROJECT_ID_DEV >> .env

# External Logger
echo LOGGER_ENDPOINT=$LOGGER_ENDPOINT_DEV >> .env
echo LOGGER_SERVICE_NAME=$LOGGER_SERVICE_NAME_DEV >> .env
echo ENABLE_LOGGING=$ENABLE_LOGGING_DEV >> .env

# Database
echo DB_HOST=$DB_HOST_DEV >> .env
echo DB_PORT=$DB_PORT_DEV >> .env
echo DB_USER=$DB_USER_DEV >> .env
echo DB_PASSWORD=$DB_PASSWORD_DEV >> .env
echo DB_NAME=$DB_NAME_DEV >> .env
echo DB_SSL_MODE=$DB_SSL_MODE_DEV >> .env

# Server
echo PORT=$PORT_DEV >> .env
echo ENVIRONMENT=development >> .env
echo UPLOAD_DIR=./uploads >> .env

# Quota Auto-Initialization (set to true to enable automatic quota creation on startup)
echo ENABLE_QUOTA_AUTO_INIT=$ENABLE_QUOTA_AUTO_INIT_DEV >> .env

# App
echo APP_NAME="$APP_NAME" >> .env
echo APP_VERSION="$APP_VERSION" >> .env

# Tambahkan ini ke file .env yang sudah ada
echo GTIP_TENANT_ID=$GTIP_TENANT_ID_DEV >> .env
echo GTIP_BACKOFFICE_ID=$GTIP_BACKOFFICE_ID_DEV >> .env
echo GTIP_AUTH_API_URL=$GTIP_AUTH_API_URL_DEV >> .env
echo ACCOUNT_HUB_BASE_URL=$ACCOUNT_HUB_BASE_URL_DEV >> .env

# CORS Settings
echo ALLOWED_ORIGINS=$ALLOWED_ORIGINS_DEV >> .env

# Cookie Settings
# echo REFRESH_TOKEN_DOMAIN=$REFRESH_TOKEN_DOMAIN_DEV >> .env