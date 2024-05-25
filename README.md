# Seva
<img width="781" alt="Screenshot 2024-05-07 at 12 43 26" src="https://github.com/Sony17/Seva/assets/33352831/c36c234a-9a03-41f2-8c97-c16503407167">

Seva is an innovative platform designed to revolutionize NGO and non-profit operations using blockchain technology for enhanced transparency, accountability, and efficiency.

## Table of Contents

- [Introduction](#introduction)
- [Features](#features)
- [Technologies Used](#technologies-used)
- [Project Structure](#project-structure)
- [Installation](#installation)
- [Configuration](#configuration)
- [Running the Application](#running-the-application)
- [API Endpoints](#api-endpoints)
- [License](#license)

## Introduction

Seva aims to provide a secure and transparent platform where donors can see exactly how their contributions are being used. The platform supports both physical and digital communities, promoting independence financially, physically, and emotionally through 'Shakti shelters'.

## Features

- User Registration and Profile Management
- Volunteer Time Tracking
- Donation Tracking and Management
- Reporting and Analytics
- Blockchain/Smart Contract Integration for Financial Transactions
- Notification System

## Technologies Used

- Go (Golang) for backend development
- Echo framework for building RESTful APIs
- GORM for ORM (Object-Relational Mapping)
- Prosgresql for the database
- `air` for live reloading during development
- Docker for containerization 
- React for frontend development
- ICP for blockchain integration(recommended)
- Python for AI / ML model integration(recommended)
- Micro Service based architecture


## Installation

### Prerequisites

- Go 1.16+ installed
- Node.js and npm (for frontend development)
- Docker (optional, for containerization)

### Backend Setup

1. Clone the repository:

   ```sh
   git clone https://github.com/yourusername/Seva.git
   cd Seva/seva-backend

2. Install dependencies:

   ```sh
   go mod tidy

3. Set up the .env file:

   ```sh
   cp .env.example .env

  Update the .env file with your environment variables.

4. Initialize the database:

   ```sh
   go run cmd/server/main.go
 
5. Install air for live reloading:

   ```sh
   air
   
### Frontend Setup
 
1. Navigate to the frontend directory:

   ```sh
   cd seva-frontend

2. Install dependencies:

   ```sh
   npm install



