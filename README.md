# BookMyShow Project

## Overview
BookMyShow is a Go-based application that allows users to browse and book movie tickets. This project is structured to separate concerns, making it easier to manage and scale.

## Project Structure
```
bookmyshow
├── controllers
│   └── controllers.go
├── database
│   └── database.go
├── models
│   └── models.go
├── main.go
└── README.md
```

## Setup Instructions

1. **Clone the Repository**
   ```
   git clone <repository-url>
   cd bookmyshow
   ```

2. **Install Dependencies**
   Ensure you have Go installed. Run the following command to install necessary dependencies:
   ```
   go mod tidy
   ```

3. **Database Configuration**
   Update the database connection settings in `database/database.go` to match your local database configuration.

4. **Run the Application**
   To start the application, run:
   ```
   go run main.go
   ```

## Usage
Once the application is running, you can access the API endpoints to browse and book movie tickets. Refer to the documentation in `controllers/controllers.go` for available routes and their usage.

## Contributing
Contributions are welcome! Please submit a pull request or open an issue for any enhancements or bug fixes.

## License
This project is licensed under the MIT License. See the LICENSE file for details.