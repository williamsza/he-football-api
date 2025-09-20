# Football Match API

## Overview
The Football Match API is a RESTful service designed to manage data related to football clubs, matches, and stadiums. It follows the hexagonal architecture pattern, promoting separation of concerns and making the application easier to maintain and extend.

## Features
- Manage football clubs, including creation, updating, deletion, and retrieval.
- Manage matches, including scheduling, updating results, and retrieving match details.
- Manage stadiums, including adding, updating, and retrieving stadium information.

## Functional Requirements
- Users can create, update, delete, and retrieve clubs.
- Users can create, update, delete, and retrieve matches.
- Users can create, update, delete, and retrieve stadiums.
- The API should provide endpoints for all the above functionalities.
- Data should be persisted in a PostgreSQL database.

## Non-Functional Requirements
- The API should be performant and handle multiple requests concurrently.
- The application should be easily deployable using Docker.
- Logging should be implemented to track application behavior and errors.
- The API should be well-documented, including endpoint specifications and usage examples.

## Getting Started

### Prerequisites
- Go 1.16 or higher
- PostgreSQL
- Docker (optional)

### Installation
1. Clone the repository:
   ```
   git clone <repository-url>
   cd football-api
   ```

2. Install dependencies:
   ```
   go mod tidy
   ```

3. Set up the database:
   - Create a PostgreSQL database and update the `.env` file with the database connection details.

4. Run migrations:
   ```
   ./scripts/migrate.sh
   ```

### Running the Application
To start the application, run:
```
go run cmd/server/main.go
```

### API Documentation
Refer to the `docs/api.md` file for detailed API documentation, including endpoints, request/response formats, and examples.

## Contributing
Contributions are welcome! Please open an issue or submit a pull request for any enhancements or bug fixes.

## License
This project is licensed under the MIT License. See the LICENSE file for more details.