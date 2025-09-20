# API Documentation for Football Match API

## Overview
The Football Match API allows users to manage data related to football clubs, matches, and stadiums. This API follows a hexagonal architecture, ensuring separation of concerns and ease of maintenance.

## Base URL
```
http://localhost:8080/api/v1
```

## Endpoints

### Clubs

#### Create Club
- **POST** `/clubs`
- **Request Body**:
  ```json
  {
    "name": "Club Name",
    "state": "Club State",
    "creation_date": "YYYY-MM-DD",
    "is_active": true
  }
  ```
- **Response**:
  - **201 Created**: Club created successfully.
  - **400 Bad Request**: Invalid input.

#### Get Club
- **GET** `/clubs/{id}`
- **Response**:
  - **200 OK**: Returns club details.
  - **404 Not Found**: Club not found.

#### Update Club
- **PUT** `/clubs/{id}`
- **Request Body**:
  ```json
  {
    "name": "Updated Club Name",
    "state": "Updated Club State",
    "creation_date": "YYYY-MM-DD",
    "is_active": false
  }
  ```
- **Response**:
  - **200 OK**: Club updated successfully.
  - **404 Not Found**: Club not found.

#### Delete Club
- **DELETE** `/clubs/{id}`
- **Response**:
  - **204 No Content**: Club deleted successfully.
  - **404 Not Found**: Club not found.

### Matches

#### Create Match
- **POST** `/matches`
- **Request Body**:
  ```json
  {
    "home_club_id": 1,
    "away_club_id": 2,
    "result": "2-1",
    "stadium_id": 1,
    "date_time": "YYYY-MM-DDTHH:MM:SSZ"
  }
  ```
- **Response**:
  - **201 Created**: Match created successfully.
  - **400 Bad Request**: Invalid input.

#### Get Match
- **GET** `/matches/{id}`
- **Response**:
  - **200 OK**: Returns match details.
  - **404 Not Found**: Match not found.

#### Update Match
- **PUT** `/matches/{id}`
- **Request Body**:
  ```json
  {
    "home_club_id": 1,
    "away_club_id": 2,
    "result": "3-2",
    "stadium_id": 1,
    "date_time": "YYYY-MM-DDTHH:MM:SSZ"
  }
  ```
- **Response**:
  - **200 OK**: Match updated successfully.
  - **404 Not Found**: Match not found.

#### Delete Match
- **DELETE** `/matches/{id}`
- **Response**:
  - **204 No Content**: Match deleted successfully.
  - **404 Not Found**: Match not found.

### Stadiums

#### Create Stadium
- **POST** `/stadiums`
- **Request Body**:
  ```json
  {
    "name": "Stadium Name"
  }
  ```
- **Response**:
  - **201 Created**: Stadium created successfully.
  - **400 Bad Request**: Invalid input.

#### Get Stadium
- **GET** `/stadiums/{id}`
- **Response**:
  - **200 OK**: Returns stadium details.
  - **404 Not Found**: Stadium not found.

#### Update Stadium
- **PUT** `/stadiums/{id}`
- **Request Body**:
  ```json
  {
    "name": "Updated Stadium Name"
  }
  ```
- **Response**:
  - **200 OK**: Stadium updated successfully.
  - **404 Not Found**: Stadium not found.

#### Delete Stadium
- **DELETE** `/stadiums/{id}`
- **Response**:
  - **204 No Content**: Stadium deleted successfully.
  - **404 Not Found**: Stadium not found.

## Error Handling
All endpoints will return appropriate HTTP status codes and error messages for invalid requests or server errors.

## Example Requests
- To create a club, send a POST request to `/clubs` with the required JSON body.
- To retrieve a match, send a GET request to `/matches/{id}`.

## Conclusion
This API provides a comprehensive interface for managing football-related data, ensuring a clear structure and ease of use for developers.