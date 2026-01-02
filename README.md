# Pro Teams Project Management Register

## Overview
Pro Teams is a web-based project management application designed for construction and field teams to efficiently track jobs from request to payment. The application features role-based workflow management and a media evidence system to ensure accountability and transparency throughout the job lifecycle.

## Core Features
- **User System**: Secure email/password registration and login with JWT authentication, supporting four distinct roles: Member, Supervisor, Moderator, and Accountant.
- **Project Structure**: Projects can have multiple team members with assigned roles, ensuring job isolation and defined permissions.
- **Job Workflow**: Manage jobs through five status states: Pending, In Progress, Completed, Under Review, and Payment Ready.
- **Media Evidence System**: Upload 'Before' and 'After' media for each job, with automatic status progression based on media uploads.
- **Role-Based Permissions**: Control job status transitions and access based on user roles.

## Technical Stack
- **Backend**: Go with the Fiber web framework
- **Database**: PostgreSQL with pgx driver
- **Frontend**: HTML templates with HTMX for dynamic updates
- **Styling**: Tailwind CSS for responsive design
- **Authentication**: JWT tokens stored in HTTP-only cookies
- **File Storage**: Local filesystem for organized uploads

## Setup Instructions
1. **Clone the Repository**:
   ```
   git clone <repository-url>
   cd pro_teams
   ```

2. **Set Up Environment Variables**:
   Create a `.env` file in the root directory and configure your database connection string and other necessary environment variables.

3. **Run Database Migrations**:
   Execute the SQL migration files located in the `migrations` directory to set up the database schema.

4. **Install Dependencies**:
   Navigate to the `backend` directory and run:
   ```
   go mod tidy
   ```

5. **Start the Application**:
   Run the application using:
   ```
   go run main.go
   ```

6. **Access the Application**:
   Open your web browser and navigate to `http://localhost:8080` to access the application.

## Directory Structure
- **backend/**: Contains all backend-related code, including handlers, middleware, models, services, and storage.
- **frontend/**: Contains static files, templates, and HTMX components for the frontend interface.
- **migrations/**: SQL files for setting up the database schema.
- **uploads/**: Directory for storing uploaded media files.
- **.env**: Environment configuration file.
- **.gitignore**: Specifies files to be ignored by Git.
- **docker-compose.yml**: Configuration for running the application in Docker.

## Contributing
Contributions are welcome! Please submit a pull request or open an issue for any enhancements or bug fixes.

## License
This project is licensed under the MIT License. See the LICENSE file for more details.