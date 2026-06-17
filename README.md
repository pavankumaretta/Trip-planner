# Trip Planner

A portfolio-ready full-stack itinerary planner built with **Go, React, TypeScript, DynamoDB, AWS Amplify-compatible hosting, and the Google Places API**. The repository includes a web client, a Go API, and a small Expo/React Native companion app that can retrieve the same itinerary while traveling.

## Features

- Generates multi-day travel itineraries by destination and interests
- Uses Google Places Text Search when an API key is configured
- Runs in demo mode with curated places when no external key is available
- Stores itineraries locally or in Amazon DynamoDB
- Shares itineraries between the web and React Native clients
- Includes validation, health checks, CORS, graceful shutdown, and unit tests

## Architecture

```mermaid
flowchart LR
    Web[React + TypeScript Web] --> API[Go REST API]
    Mobile[Expo React Native] --> API
    API --> Places[Google Places API]
    API --> Store{Storage Mode}
    Store --> Local[Local JSON]
    Store --> DynamoDB[(Amazon DynamoDB)]
```

## Quick start

### 1. Start the Go API

```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/server
```

The API runs at `http://localhost:8080`. It works without cloud credentials by using demo places and local JSON persistence.

### 2. Start the web app

```bash
cd frontend
cp .env.example .env
npm install
npm run dev
```

Open `http://localhost:5173`.

### 3. Optional mobile app

```bash
cd mobile
cp .env.example .env
npm install
npm start
```

For a physical phone, set `EXPO_PUBLIC_API_BASE_URL` to your computer's LAN address, such as `http://192.168.1.20:8080`.

## Enable Google Places

Create a Google Cloud API key with the Places API enabled and set:

```env
GOOGLE_PLACES_API_KEY=your_key
```

The backend calls the Places API; the key is never exposed to the browser.

## Enable DynamoDB

Create a table with partition key `id` of type String, then set:

```env
STORAGE_MODE=dynamodb
DYNAMODB_TABLE=trip-planner-itineraries
AWS_REGION=us-east-1
```

For local development, run:

```bash
docker compose -f docker-compose.dynamodb.yml up -d
aws dynamodb create-table \
  --table-name trip-planner-itineraries \
  --attribute-definitions AttributeName=id,AttributeType=S \
  --key-schema AttributeName=id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST \
  --endpoint-url http://localhost:8000
```

Then set `DYNAMODB_ENDPOINT=http://localhost:8000`. For an AWS-hosted table, leave `DYNAMODB_ENDPOINT` empty; the service invokes the authenticated AWS CLI, which supports environment credentials, shared profiles, and IAM roles. This keeps credentials out of the application code.

## API

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/health` | Service health check |
| `POST` | `/api/itineraries` | Generate and save an itinerary |
| `GET` | `/api/itineraries/{id}` | Retrieve a saved itinerary |

Example request:

```bash
curl -X POST http://localhost:8080/api/itineraries \
  -H 'Content-Type: application/json' \
  -d '{"destination":"Boston","days":2,"interests":["history","food"]}'
```

## Tests

```bash
cd backend
go test ./...
```

## Deployment notes

- Frontend: deploy `frontend` to AWS Amplify Hosting and set `VITE_API_BASE_URL`.
- Backend: deploy the Go service to ECS, App Runner, Elastic Beanstalk, Lambda with an adapter, or any container platform.
- Mobile: build with Expo Application Services after configuring the production API URL.

## Resume-ready description

> Built and deployed a full-stack trip-planning platform using React, TypeScript, Go, DynamoDB, AWS, and Google Places API to generate personalized itineraries and synchronize plans with a React Native mobile client.
