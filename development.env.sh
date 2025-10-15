#!/bin/bash

echo ENV=development >> .env
echo GIN_MODE=debug >> .env

echo DSN=$DSN_DEV >> .env

echo API_URL_OPEN_FILE=$API_URL_OPEN_FILE_DEV >> .env

echo API_URL_AUTH=$API_URL_AUTH_DEV >> .env
echo API_URL_TRANSACTION=$API_URL_TRANSACTION_DEV >> .env
echo API_URL_INVOICE=$API_URL_INVOICE_DEV >> .env

echo MAIL_RELAY_API_URL=$MAIL_RELAY_API_URL >> .env
echo MAIL_RELAY_TOKEN_RANCAK=$MAIL_RELAY_TOKEN_RANCAK >> .env