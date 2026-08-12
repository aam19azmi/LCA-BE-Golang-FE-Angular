# LCA Application Project Rules

These are the core principles, architectural guidelines, and styling preferences for the LCA (Life Cycle Assessment) application project. All agents working on this workspace MUST adhere to these rules to ensure consistency and maintainability.

## Tech Stack

- **Backend**: Golang
- **Frontend**: Angular
- **Database**: PostgreSQL

## Backend Guidelines (Golang)

1. **Architecture**: Strictly follow Clean Architecture principles.
2. **Directory Structure**:
   - `cmd/`: Application entry points (e.g., `cmd/api/main.go`).
   - `internal/handlers/`: HTTP Controllers/Handlers.
   - `internal/services/`: Business logic.
   - `internal/repositories/`: Database interaction and data persistence.
   - `internal/models/`: Entity and domain models.
   - `internal/calculators/`: Specific modules for heavy matrix/impact calculations.
   - `internal/config/`: Configuration files and environment variables.
3. **Database & ORM**:
   - Use `GORM` for all database interactions.
   - Use `GORM AutoMigrate` for maintaining and syncing the database schema.
4. **Testing**: Write unit tests for services and calculators using standard Go testing tools (`go test`).

## Frontend Guidelines (Angular)

1. **Styling & UI**:
   - Use **Tailwind CSS** as the primary styling framework.
   - Integrate **PrimeNG** for complex UI components like data tables and charts to ensure a clean, professional, and enterprise-grade look.
   - Ensure the dashboard is highly visual, modern, and aesthetically pleasing.
2. **Architecture**:
   - Separate concerns using Angular Components, Services, and Models.
   - Use strict TypeScript typing.
3. **State Management**: Manage state effectively using standard Angular practices (RxJS) for the LCI input forms and dashboard data.

## General Rules

- Commit to building an MVP first: User Management, LCI Input, Calculation Dashboard, and Emission Factors DB.
- Ensure high performance, especially for the calculation logic in the backend.
