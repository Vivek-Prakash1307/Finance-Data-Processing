# 🚀 Finance Data Processing & Access Control Backend

A production-grade backend system built using Golang, PostgreSQL, and Gin, designed to manage financial records with role-based access control (RBAC) and provide real-time analytics for dashboards.

## 🧠 Overview

This project implements a modular backend architecture that supports:

- Secure authentication using JWT
- Role-based access control (Viewer, Analyst, Admin)
- Financial records management (CRUD)
- Dashboard analytics (summary, trends, category breakdown)
- Clean and scalable service structure

## 🏗️ Architecture
```text
Client
  ↓
Router (Gin)
  ↓
Middleware (Auth + Role)
  ↓
Controller Layer
  ↓
Service Layer (Business Logic)
  ↓
Repository Layer
  ↓
PostgreSQL Database
```

## 🔐 Features
### ✅ Authentication & Access Control
- User Signup & Login
- Password hashing using bcrypt
- JWT-based authentication
- Session storage in database
- Role-based access (RBAC)

### 💰 Financial Records Management
- Create financial records
- View records with filters
- Update records
- Delete records

### 📊 Dashboard Analytics
- Total income
- Total expenses
- Net balance
- Category-wise breakdown
- Monthly trends

### 🛡️ Security
- Protected routes using middleware
- Role-based authorization
- Token validation
- Input validation and error handling

## 👥 Roles & Permissions
| Role | Permissions |
| ---- | ----------- |
| Viewer | View dashboard summary |
| Analyst | View records + analytics |
| Admin | Full access (CRUD + user management) |

## 🧱 Tech Stack
- **Language**: Go (Golang)
- **Framework**: Gin
- **Database**: PostgreSQL
- **Authentication**: JWT
- **Hashing**: bcrypt

## 📁 Project Structure
```text
finance-backend/
│
├── cmd/
│   └── main.go
│
├── internal/
│   ├── auth/
│   ├── finance/
│   ├── dashboard/
│   ├── repository/
│   ├── middleware/
│   ├── db/
│   ├── config/
│   ├── models/
│   └── utils/
│
├── go.mod
└── .env
```

## 🗄️ Database Schema
**Users**
- id
- name
- email (unique)
- password_hash
- role (viewer / analyst / admin)
- status

**Financial Records**
- id
- user_id (FK)
- amount
- type (income / expense)
- category
- record_date
- notes

**User Sessions**
- id
- user_id (FK)
- token
- expires_at

## 🌐 API Endpoints
### 🔐 Auth
- `POST   /api/v1/auth/signup`
- `POST   /api/v1/auth/login`

### 👤 Users (Admin)
- `GET    /api/v1/users`
- `POST   /api/v1/users`
- `PATCH  /api/v1/users/:id`

### 💰 Records
- `POST   /api/v1/records`
- `GET    /api/v1/records`
- `PUT    /api/v1/records/:id`
- `DELETE /api/v1/records/:id`

### 📊 Dashboard
- `GET /api/v1/dashboard/summary`
- `GET /api/v1/dashboard/categories`
- `GET /api/v1/dashboard/trends`

## 🔁 Request Flow
```text
Client Request
   ↓
Gin Router
   ↓
Auth Middleware (JWT validation)
   ↓
Role Middleware (RBAC)
   ↓
Controller
   ↓
Service Layer
   ↓
Repository Layer
   ↓
Database
   ↓
JSON Response
```

## 🧪 Sample Requests
### Signup
`POST /api/v1/auth/signup`
```json
{
  "name": "Vivek",
  "email": "vivek@test.com",
  "password": "123456",
  "role": "admin"
}
```

### Login
`POST /api/v1/auth/login`
```json
{
  "email": "vivek@test.com",
  "password": "123456"
}
```
**Response**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "JWT_TOKEN"
  }
}
```

### Create Record
`POST /api/v1/records`
```json
{
  "amount": 5000,
  "type": "income",
  "category": "salary",
  "date": "2026-04-05",
  "notes": "April salary"
}
```

## 🧪 Testing with Postman (End-to-End)

You can verify whether every single endpoint is working properly using Postman. Make sure you set your request to **JSON** format, and for protected routes, add your token in the **Authorization** tab by selecting **Bearer Token**.

### 1️⃣ Authentication
**1. Signup (Let's create an Admin first):**
- **Method**: `POST`
- **URL**: `https://finance-data-processing-b1az.onrender.com/api/v1/auth/signup`
- **Body** (Raw > JSON): 
  ```json
  {
    "name": "Admin User",
    "email": "admin@test.com",
    "password": "password123",
    "role": "admin"
  }
  ```

**2. Login:**
- **Method**: `POST`
- **URL**: `https://finance-data-processing-b1az.onrender.com/api/v1/auth/login`
- **Body** (Raw > JSON): 
  ```json
  {
    "email": "admin@test.com",
    "password": "password123"
  }
  ```
> **IMPORTANT:** Copy the `token` from the response. You will need to paste this into the Authorization -> Bearer Token tab for all the requests below!

---

### 2️⃣ User Management (Admin Only)
*Remember to apply your JWT token from step 1.*

**3. Get All Users:**
- **Method**: `GET`
- **URL**: `https://finance-data-processing-b1az.onrender.com/api/v1/users`

---

### 3️⃣ Financial Records (RBAC Applied)
*Admins can Create/Update/Delete. Analysts can only View.*

**4. Create a Record (Requires `admin` role):**
- **Method**: `POST`
- **URL**: `https://finance-data-processing-b1az.onrender.com/api/v1/records`
- **Body** (Raw > JSON): 
  ```json
  {
    "amount": 5000,
    "type": "income",
    "category": "salary",
    "date": "2026-04-05",
    "notes": "Monthly salary"
  }
  ```

**5. Get All Records (Requires `admin` or `analyst` role):**
- **Method**: `GET`
- **URL**: `https://finance-data-processing-b1az.onrender.com/api/v1/records`
*(You can also use filters by appending query params like `?type=income&category=salary`)*

**6. Update a Record (Requires `admin`):**
- **Method**: `PUT`
- **URL**: `https://finance-data-processing-b1az.onrender.com/api/v1/records/1`

**7. Delete a Record (Requires `admin`):**
- **Method**: `DELETE`
- **URL**: `https://finance-data-processing-b1az.onrender.com/api/v1/records/1`

---

### 4️⃣ Dashboard Analytics
*All authenticated users can see the summary, but only Admins/Analysts can see advanced metrics.*

**8. Get Summary (All auth roles including viewers):**
- **Method**: `GET`
- **URL**: `https://finance-data-processing-b1az.onrender.com/api/v1/dashboard/summary`

**9. Get Category Breakdown (Admin/Analyst only):**
- **Method**: `GET`
- **URL**: `https://finance-data-processing-b1az.onrender.com/api/v1/dashboard/categories`

**10. Get Trends (Admin/Analyst only):**
- **Method**: `GET`
- **URL**: `https://finance-data-processing-b1az.onrender.com/api/v1/dashboard/trends`

## ⚙️ Setup Instructions
### 1️⃣ Clone Repository
```bash
git clone https://github.com/your-username/finance-backend.git
cd finance-backend
```

### 2️⃣ Install Dependencies
```bash
go mod tidy
```

### 3️⃣ Setup Environment
Create `.env` file:
```env
DATABASE_URL=postgres://username:password@localhost:5432/finance_db?sslmode=disable
```

### 4️⃣ Run Server
```bash
go run cmd/main.go
```

### 5️⃣ Database
- PostgreSQL must be running
- Tables auto-created via migrations

## 🛡️ Validation & Error Handling
- Input validation before processing
- Proper HTTP status codes
- Structured JSON responses

## 📊 Example Response Format
### ✅ Success
```json
{
  "success": true,
  "message": "Records fetched",
  "data": []
}
```
### ❌ Error
```json
{
  "success": false,
  "error": "Invalid credentials"
}
```

## 🚀 Key Highlights
- Modular architecture (Auth + Finance + Dashboard)
- Clean separation of concerns
- Role-based access control (RBAC)
- Database-driven analytics
- Production-ready structure

## 🛠️ Technical Decisions & Trade-offs
- **Raw SQL vs. ORM**: Decided to stick with `database/sql` and raw SQL queries over something like GORM. While GORM speeds up initial scaffolding, writing plain SQL keeps us from fighting the framework later, gives total control over query optimization, and avoids the classic N+1 performance bottlenecks.
- **Stateless JWTs**: Chose JSON Web Tokens over traditional stateful session cookies. It pushes the state management to the client and makes the API completely decoupled—meaning if we ever want to hook up a mobile app or a completely separate React frontend, we don't have to rewrite our auth flow or worry about sticky sessions.
- **Pragmatic Project Structure**: Went with a simplified `internal/` package structure broken down by domain (`auth`, `finance`, `dashboard`). It's not strictly rigid Domain-Driven Design (DDD), but it heavily isolates business logic and prevents spaghetti code without over-engineering things for a project of this size.
- **Synchronous Analytics**: The dashboard endpoints (like monthly trends) run analytical queries (`SUM`, `GROUP BY`) synchronously against the live database. This trade-off prioritized shipping an accurate, real-time dashboard quickly. If the dataset scales to millions of rows, these queries will eventually bottleneck the web threads and should be offloaded to materialized views or an async caching layer (Redis).

## 🧠 Learnings
- Backend system design
- JWT authentication & middleware
- Database modeling & relationships
- Writing optimized SQL queries
- Building scalable APIs

## 🔮 Future Improvements
- Pagination & sorting
- Docker support
- API documentation (Swagger)
- Deployment (AWS / Render)
- Caching layer (Redis)

## 👨‍💻 Author
**Vivek Prakash**

## ⭐ Final Note
This project demonstrates end-to-end backend development, including:
- Authentication
- Authorization
- Data processing
- Analytics
- System design

🔥 If you like this project, give it a star!
