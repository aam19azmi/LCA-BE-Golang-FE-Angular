# Life Cycle Assessment (LCA) Application

A full-stack web application designed to calculate, track, and analyze the carbon footprint and environmental impact of various industrial projects and activities. The application allows users to create Life Cycle Inventory (LCI) data entries and automatically calculates the total CO2 equivalent (CO2e) impact based on a centralized database of standard emission factors.

## 🚀 Key Features

* **Role-Based Access Control (RBAC)**: Secure authentication system distinguishing between standard users and Administrators.
* **LCI Data Management**: Intuitive interface for creating projects and logging inventory items (e.g., energy consumption, raw materials, transportation).
* **Emission Factors Database**: A centralized reference table defining the CO2e conversion rate for various activities.
* **CSV Import/Export (Admin)**: Administrators can easily bulk-import or export Emission Factors data via CSV files for quick updates from global standards.
* **Calculation Dashboard**: Visual representation and statistical tracking of carbon impacts across all projects.

## 🛠️ Technology Stack

This project strictly follows Clean Architecture principles to ensure scalability and maintainability.

* **Backend**: Golang (Go) with [Fiber](https://gofiber.io/) web framework.
* **Frontend**: Angular 18 (Standalone Components).
* **Styling**: Tailwind CSS & PrimeIcons for a modern, responsive, and highly aesthetic UI.
* **Database & ORM**: PostgreSQL with [GORM](https://gorm.io/) (utilizing AutoMigrate for schema sync).

## 📊 Data Sources

The sample structural data and benchmark references used within the **Emission Factors Database** in this application are derived from the following dataset:

* [Carbon Emission Forecasting Dataset on Kaggle](https://www.kaggle.com/datasets/freshersstaff/carbon-emission-forecasting-dataset) (by Devops · Updated a year ago) [12/08/2026 when I downloaded]

## 💻 Getting Started

### Prerequisites

* [Go](https://go.dev/dl/) (1.20+)
* [Node.js](https://nodejs.org/) (v18+) and npm
* [Angular CLI](https://angular.dev/tools/cli)
* [PostgreSQL](https://www.postgresql.org/)

### 1. Database Setup

Ensure PostgreSQL is running on your machine. The application will automatically create the required schema using GORM's auto-migration when the backend starts.
By default, the backend expects a database named `lca_db` accessible via `postgres://postgres:postgres@localhost:5432/lca_db`. You can configure this by providing a `.env` file in the `backend` directory.

### 2. Running the Backend

Navigate to the backend folder, download dependencies, and start the server:

```bash
cd backend
go mod tidy
go run ./cmd/api
```

*The backend server will run on `http://localhost:3000`.*
*On initial startup, a default Admin account (`admin@example.com` / `rahasia_banget`) will be seeded.*

### 3. Running the Frontend

Navigate to the frontend folder, install dependencies, and start the Angular development server:

```bash
cd lca-frontend
npm install
npm start
```

*The frontend application will run on `http://localhost:4200`.*

---

*This MVP (Minimum Viable Product) was engineered with a focus on high performance, modern UI/UX design, and robust data protection for environmental impact analysis.*
