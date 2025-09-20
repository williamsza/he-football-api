#!/bin/bash

# Run database migrations
echo "Running database migrations..."
psql -U $DB_USER -d $DB_NAME -f ./migrations/0001_create_tables.sql

echo "Migrations completed."