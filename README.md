# Fleet Management System

This is a fleet management system built with a microservices architecture. It uses Docker and Docker Compose for containerization and orchestration.

## Architecture

The system is composed of the following microservices:

- **API**: The main entry point for the system.
- **Data Ingestion**: Ingests vehicle location data from an MQTT broker.
- **Storage**: Stores vehicle location data in a PostgreSQL database.
- **Geofence**: Handles geofencing logic and triggers alerts.
- **Notification**: Sends notifications based on alerts.
- **Mock**: A mock service to simulate vehicle data.

The services communicate with each other through a RabbitMQ message broker.

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)

## How to Run

1. Clone the repository:

   ```bash
   git clone https://github.com/newjar/fleet-management-system fleet-management-system
   ```

2. Navigate to the project directory:

   ```bash
   cd fleet-management-system
   ```

3. Start the application using Docker Compose:

   ```bash
   docker-compose up -d
   ```

   This will build the Docker images for each service and start the containers in detached mode.

4. To stop the application, run:

   ```bash
   docker-compose down
   ```

## API Testing

To test the API endpoints, you can use the `fleet-management-api.http` file. This file contains sample requests that can be used with REST client extensions in IDEs like Visual Studio Code (e.g., REST Client extension).

Make sure the application is running before sending requests.

## Services

| Service          | Port      | Description                                      |
| ---------------- | --------- | ------------------------------------------------ |
| `postgres-db`    | `5432`    | PostgreSQL database with PostGIS extension.      |
| `rabbitmq`       | `5672`    | RabbitMQ message broker.                         |
| `mqtt-broker`    | `1883`    | Eclipse Mosquitto MQTT broker.                   |
| `api`            | `8080`    | The main API for the fleet management system.    |
| `data-ingestion` | `8082`    | Ingests data from the MQTT broker.               |
| `storage`        | `8083`    | Stores data in the PostgreSQL database.          |
| `geofence`       | `8084`    | Handles geofencing logic.                        |
| `notification`   | `8085`    | Sends notifications.                             |
| `mock`           | `8081`    | Mocks vehicle data and publishes it to the MQTT broker. |
