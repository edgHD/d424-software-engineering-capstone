# WESTERN GOVERNORS UNIVERSITY
### D424 – SOFTWARE ENGINEERING CAPSTONE

# NeoLibreRead
#### v0.1
NeoLibreRead is a web-based digital repository that
allows users to browse, upload, and manage open-access resources such as EPUBs
and PDFs.

---
## MAINTENANCE SETUP GUIDE
### 📋 Prerequisites
- **Node.js** (v20 or higher)
- **npm** (comes with Node.js)
- **Go** (v1.19 or higher)
- **PostgreSQL** (v15 or higher)

### 1. Download and Extract the Project

```bash
# If cloning from a repository
git clone <repository-url>
cd d424-software-engineering-capstone

# Or extract from a zip file and navigate to the project directory
```

### 2. Install Front-End Dependencies and Build

```bash
# Install Node.js dependencies
npm install

# Build the Nuxt application
npm run build

# Generate static files (creates .output/public directory)
npm run generate
```

### 3. Set Up PostgreSQL Database

#### Install PostgreSQL
- **Windows**: Download from [PostgreSQL Official Website](https://www.postgresql.org/download/windows/)
- **macOS**: Use Homebrew: `brew install postgresql`
- **Linux**: Use package manager: `sudo apt-get install postgresql postgresql-contrib`

#### Start PostgreSQL Service
```bash
# Windows (if installed as service - usually automatic)
# Check services.msc for PostgreSQL service

# macOS
brew services start postgresql

# Linux
sudo systemctl start postgresql
sudo systemctl enable postgresql
```

#### Create Database User (Optional)
```sql
-- Connect to PostgreSQL as superuser
psql -U postgres

-- Create a new user (optional - you can use the default postgres user)
CREATE USER neolibreread WITH PASSWORD 'your_password';
ALTER USER neolibreread CREATEDB;
```

### 4. Configure Back-End Environment

Navigate to the backend directory and set up environment variables:

```bash
cd backend
```

Edit the `.env` file if necessary:

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_postgres_password
DB_NAME=neolibreread
DB_SSLMODE=disable

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-change-in-production-min-32-chars

# Server Configuration (optional)
PORT=8080
```

**Important**: Replace `your_postgres_password` with your actual PostgreSQL password.

### 5. Run the Application

```bash
# From the backend directory
go run main.go
```

The application will:
1. Automatically create the `neolibreread` database if it doesn't exist
2. Create all necessary tables
3. Create a default admin user (username: `admin`, password: `admin123`)
4. Start the server on port 8080

Once the server is running, you can access the web application on http://localhost:8080

### 6. 🐳 Docker Deployment

```bash
docker build -t neolibreread .
docker run -p 8080:8080 -e DB_HOST=host.docker.internal -e DB_PASSWORD=your_postgres_password neolibreread
```
---

## USER RUNNING GUIDE

### 🏠 Accessing the Application

Once the application is running, navigate to **http://localhost:8080** in your web browser.

### 👤 User Account Management

#### First-Time Login (Admin)
1. **Default Admin Account**:
    - Username: `admin`
    - Password: `admin123`
2. **Change Default Password**:
    - Go to Profile → Change Password
    - Set a secure password immediately

#### Creating New User Accounts
**For Regular Users:**
1. Click the **Register** page
2. Fill in:
    - Username
    - Email address
    - Password
    - Confirm password
3. Click **Register Now**
4. You will be redirected to the login, where you enter your new credentials

**For Administrators:**
1. Login as admin
2. Navigate to **Admin Control Panel**
3. You can manage user accounts (edit, delete, reset passwords)
4. You can also manage their resources here in Admin Control Panel

#### Updating Profile Information
1. Click your **username** → **Profile**
2. On the profile page you can do the following:
    - Manage your resources
    - Change your password
    - Delete your account

### 📚 Managing Resources

#### Uploading Resources
1. Click **"Upload Resource"** from the navigation menu
2. Fill in resource details:
    - Title
    - Author
    - Type (EPUB or PDF)
    - Publication Date
    - Resource URL
    - Description
    - Tags (comma-separated)
3. Click **Upload Resource** to post it

#### Browsing Resources
1. **Home Page**: View all public resources
2. **Search & Filter**: Use the search bar and category filters to find specific resources
3. **View Details**: Click on any resource card to see full details

#### Managing Your Resources
1. Go to **"My Resources"** from your profile menu
2. **Edit**: Click the edit icon to modify resource details
3. **Delete**: Click the delete icon to remove resources
4. **Access**: Click the access icon to view or download the resource

#### Reports
1. Click **Reports** from the navigation menu
2. Fill in report details:
    - Report Title
    - Date Range
    - Format (CSV, JSON)
    - If admin, you can select the Report Scope (your resources or all resources)
3. Click **Generate Report** to create the report
---