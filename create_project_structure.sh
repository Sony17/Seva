#!/bin/bash

# Define project name
PROJECT_NAME="seva-backend"

# Create project directory
mkdir $PROJECT_NAME
cd $PROJECT_NAME

# Initialize a new Go module
go mod init $PROJECT_NAME

# Create project structure
mkdir -p api/v1
mkdir -p cmd/server
mkdir -p configs
mkdir -p internal/{app,controllers,middlewares,models,repositories,services,utils}
mkdir -p scripts

# Initialize git repository
git init

echo "Project structure created successfully."
l