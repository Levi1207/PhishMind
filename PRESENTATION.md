# PhishMind - Advanced Phishing Simulation Platform

![PhishMind Logo](https://img.shields.io/badge/PhishMind-Security%20Testing-red?style=for-the-badge)
![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

## 📋 Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Installation](#installation)
- [Configuration](#configuration)
- [Usage Guide](#usage-guide)
- [API Documentation](#api-documentation)
- [Security Considerations](#security-considerations)
- [Screenshots](#screenshots)
- [Technical Stack](#technical-stack)
- [Project Structure](#project-structure)
- [Contributing](#contributing)
- [Legal Disclaimer](#legal-disclaimer)
- [License](#license)

---

## 🎯 Overview

**PhishMind** is a professional-grade phishing simulation platform designed for authorized security testing and employee awareness training. Built with Go and modern web technologies, it provides organizations with a powerful tool to assess and improve their security posture against social engineering attacks.

### Key Objectives

- **Security Awareness Training**: Educate employees about phishing threats
- **Vulnerability Assessment**: Identify susceptible users within organizations
- **Compliance Testing**: Meet regulatory requirements for security training
- **Metrics & Analytics**: Track and measure security awareness improvements

---

## ✨ Features

### Core Functionality

#### 🎯 Campaign Management
- Create and manage multiple phishing campaigns
- Schedule campaigns for specific timeframes
- Track campaign lifecycle (draft → running → completed)
- Real-time campaign monitoring

#### 📧 Email Simulation
- SMTP integration for email delivery
- Customizable email templates
- Tracking pixels for open detection
- Personalized email content with variables

#### 🎨 Phishing Page Templates
- **5 Pre-built Templates**:
  - Microsoft Login
  - Facebook Login
  - GitHub Login
  - Instagram Login
  - Google Login
- Pixel-perfect replicas of original login pages
- Responsive design for all devices
- Custom template creation support

#### 👥 Target Management
- Import target lists (CSV/manual entry)
- Store target information (name, email, position)
- Bulk target operations
- Target grouping and segmentation

#### 📊 Advanced Analytics
- **Real-time Metrics**:
  - Email delivery rate
  - Open rate tracking
  - Click-through rate
  - Credential submission rate
- Individual target tracking
- IP address and User-Agent logging
- Timestamp recording for all interactions
- Exportable reports

#### 🔐 Security Features
- Admin authentication
- Secure credential storage
- SQLite database with encryption support
- Session management
- CSRF protection

---

## 🏗️ Architecture

### System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        PhishMind                             │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌──────────────┐      ┌──────────────┐      ┌───────────┐ │
│  │   Web UI     │◄────►│   REST API   │◄────►│  Database │ │
│  │  (Frontend)  │      │   (Go/Mux)   │      │  (SQLite) │ │
│  └──────────────┘      └──────────────┘      └───────────┘ │
│         │                      │                             │
│         │                      │                             │
│         ▼                      ▼                             │
│  ┌──────────────┐      ┌──────────────┐                    │
│  │   Templates  │      │ Email Sender │                    │
│  │   (HTML/CSS) │      │    (SMTP)    │                    │
│  └──────────────┘      └──────────────┘                    │
│                                                               │
└─────────────────────────────────────────────────────────────┘
                            │
                            ▼
                    ┌───────────────┐
                    │  Target Users │
                    └───────────────┘
```

### Data Flow

1. **Campaign Creation**: Admin creates campaign via Web UI
2. **Target Assignment**: Targets are added to the campaign
3. **Email Delivery**: System sends phishing emails via SMTP
4. **User Interaction**: Targets receive and interact with emails
5. **Tracking**: System logs opens, clicks, and submissions
6. **Analytics**: Real-time dashboard displays results

---

## 🚀 Installation

### Prerequisites

- **Go**: Version 1.21 or higher
- **SQLite**: Version 3.x
- **SMTP Server**: For email delivery (optional for testing)

### Quick Start

```bash
# Clone the repository
git clone https://github.com/yourusername/phishmind.git
cd phishmind

# Install dependencies
go mod download

# Initialize database
go run init_db.go

# Configure settings
cp config.example.json config.json
nano config.json

# Run the application
go run main.go
```

### Build from Source

```bash
# Build binary
go build -o phishmind

# Run binary
./phishmind
```

### Docker Deployment (Optional)

```bash
# Build Docker image
docker build -t phishmind:latest .

# Run container
docker run -d -p 3333:3333 \
  -v $(pwd)/phishmind.db:/app/phishmind.db \
  -v $(pwd)/config.json:/app/config.json \
  phishmind:latest
```

---

## ⚙️ Configuration

### Configuration File (`config.json`)

```json
{
  "server": {
    "host": "0.0.0.0",
    "port": "3333"
  },
  "database": {
    "path": "./phishmind.db"
  },
  "smtp": {
    "host": "smtp.gmail.com",
    "port": 587,
    "username": "your-email@gmail.com",
    "password": "your-app-password",
    "from": "security@yourcompany.com"
  },
  "admin": {
    "username": "admin",
    "password": "phishmind123"
  }
}
```

### SMTP Configuration

#### Gmail Setup
1. Enable 2-Factor Authentication
2. Generate App Password
3. Use App Password in config

#### Office 365 Setup
```json
{
  "smtp": {
    "host": "smtp.office365.com",
    "port": 587,
    "username": "your-email@company.com",
    "password": "your-password",
    "from": "security@company.com"
  }
}
```

#### Local Testing (MailHog)
```bash
# Install MailHog
go install github.com/mailhog/MailHog@latest

# Run MailHog
MailHog

# Configure PhishMind
{
  "smtp": {
    "host": "localhost",
    "port": 1025,
    "username": "",
    "password": "",
    "from": "test@phishmind.local"
  }
}
```

---

## 📖 Usage Guide

### Step 1: Access the Dashboard

1. Open browser: `http://localhost:3333`
2. Login with credentials:
   - Username: `admin`
   - Password: `phishmind123`

### Step 2: Create a Campaign

1. Click **"Create Campaign"** button
2. Fill in campaign details:
   - **Campaign Name**: e.g., "Q2 2026 Security Test"
   - **Template**: Select from dropdown (Microsoft, Facebook, etc.)
   - **Targets**: Enter email addresses (one per line)
3. Click **"Create Campaign"**

### Step 3: Monitor Results

1. Click on campaign card to view details
2. View real-time statistics:
   - Total targets
   - Emails sent
   - Emails opened
   - Links clicked
   - Credentials submitted
3. Review individual target results

### Step 4: Export Reports

```bash
# Export campaign results to CSV
sqlite3 phishmind.db <<EOF
.headers on
.mode csv
.output campaign_1_results.csv
SELECT * FROM results WHERE campaign_id = 1;
.quit
EOF
```

---

## 🔌 API Documentation

### Authentication

All API endpoints require authentication (except tracking endpoints).

```bash
# Login
curl -X POST http://localhost:3333/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"phishmind123"}'
```

### Campaigns

#### Get All Campaigns
```bash
GET /api/campaigns
```

**Response:**
```json
[
  {
    "id": 1,
    "name": "Q2 Security Test",
    "template_id": 1,
    "status": "completed",
    "created_at": "2026-05-21T10:00:00Z",
    "launched_at": "2026-05-21T10:05:00Z",
    "completed_at": "2026-05-21T12:00:00Z"
  }
]
```

#### Create Campaign
```bash
POST /api/campaigns
Content-Type: application/json

{
  "name": "New Campaign",
  "template_id": 1
}
```

#### Get Campaign Details
```bash
GET /api/campaigns/{id}
```

#### Launch Campaign
```bash
POST /api/campaigns/{id}/launch
```

### Templates

#### Get All Templates
```bash
GET /api/templates
```

#### Get Template Details
```bash
GET /api/templates/{id}
```

### Targets

#### Add Target
```bash
POST /api/targets
Content-Type: application/json

{
  "campaign_id": 1,
  "email": "user@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "position": "Developer"
}
```

#### Get Campaign Targets
```bash
GET /api/campaigns/{id}/targets
```

### Results

#### Get Campaign Results
```bash
GET /api/campaigns/{id}/results
```

**Response:**
```json
[
  {
    "id": 1,
    "campaign_id": 1,
    "target_id": 1,
    "email": "user@example.com",
    "sent": true,
    "sent_at": "2026-05-21T10:05:00Z",
    "opened": true,
    "opened_at": "2026-05-21T10:15:00Z",
    "clicked": true,
    "clicked_at": "2026-05-21T10:16:00Z",
    "submitted": true,
    "submitted_at": "2026-05-21T10:17:00Z",
    "data": "{\"email\":\"user@example.com\",\"password\":\"***\"}",
    "ip": "192.168.1.100",
    "user_agent": "Mozilla/5.0..."
  }
]
```

#### Get Campaign Statistics
```bash
GET /api/campaigns/{id}/stats
```

**Response:**
```json
{
  "total": 100,
  "sent": 98,
  "opened": 65,
  "clicked": 32,
  "submitted": 15
}
```

---

## 🔒 Security Considerations

### For Administrators

1. **Change Default Credentials**: Immediately change admin password
2. **Use HTTPS**: Deploy behind reverse proxy with SSL/TLS
3. **Restrict Access**: Use firewall rules to limit access
4. **Secure SMTP**: Use encrypted SMTP connections
5. **Regular Updates**: Keep dependencies up to date
6. **Backup Database**: Regular backups of phishmind.db

### For Authorized Testing

1. **Get Written Permission**: Always obtain authorization before testing
2. **Define Scope**: Clearly define test boundaries
3. **Inform Stakeholders**: Notify relevant parties
4. **Document Everything**: Keep detailed records
5. **Secure Data**: Protect collected credentials
6. **Post-Test Cleanup**: Delete sensitive data after testing

### Data Protection

```bash
# Encrypt database at rest
sqlite3 phishmind.db "PRAGMA key = 'your-encryption-key';"

# Secure file permissions
chmod 600 phishmind.db
chmod 600 config.json
```

---

## 📸 Screenshots

### Dashboard
```
┌─────────────────────────────────────────────────────────┐
│  PhishMind                                    [Logout]   │
├─────────────────────────────────────────────────────────┤
│  [Campaigns] [Templates]                                │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  ┌──────────────────┐  ┌──────────────────┐            │
│  │ Q2 Security Test │  │ New Campaign     │            │
│  │ Status: Complete │  │ Status: Draft    │            │
│  │ Created: 5/21/26 │  │ Created: 5/21/26 │            │
│  └──────────────────┘  └──────────────────┘            │
│                                                           │
│  [+ Create Campaign]                                     │
│                                                           │
└─────────────────────────────────────────────────────────┘
```

### Campaign Results
```
┌─────────────────────────────────────────────────────────┐
│  Campaign: Q2 Security Test                    [Close]  │
├─────────────────────────────────────────────────────────┤
│  Statistics:                                             │
│  ┌────────┬────────┬────────┬────────┬────────┐        │
│  │ Total  │  Sent  │ Opened │Clicked │Submitted│        │
│  │  100   │   98   │   65   │   32   │   15    │        │
│  └────────┴────────┴────────┴────────┴────────┘        │
│                                                           │
│  Results:                                                │
│  ┌──────────────────────────────────────────────────┐  │
│  │ Email              │ Sent │ Open │ Click │ Submit│  │
│  ├──────────────────────────────────────────────────┤  │
│  │ user1@example.com  │  ✓   │  ✓   │   ✓   │   ✓  │  │
│  │ user2@example.com  │  ✓   │  ✓   │   ✓   │   ✗  │  │
│  │ user3@example.com  │  ✓   │  ✓   │   ✗   │   ✗  │  │
│  └──────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
```

---

## 🛠️ Technical Stack

### Backend
- **Language**: Go 1.21+
- **Web Framework**: Gorilla Mux
- **Database**: SQLite3
- **Email**: net/smtp (Go standard library)

### Frontend
- **HTML5**: Semantic markup
- **CSS3**: Modern styling with Flexbox/Grid
- **JavaScript**: Vanilla JS (no frameworks)
- **AJAX**: Fetch API for async requests

### Dependencies

```go
require (
    github.com/gorilla/mux v1.8.0
    github.com/mattn/go-sqlite3 v1.14.16
)
```

---

## 📁 Project Structure

```
PhishMind/
├── main.go                 # Application entry point
├── init_db.go             # Database initialization
├── config.json            # Configuration file
├── config.example.json    # Example configuration
├── go.mod                 # Go module definition
├── go.sum                 # Go dependencies checksum
├── README.md              # Basic documentation
├── API.md                 # API documentation
├── start.sh               # Quick start script
├── phishmind.db          # SQLite database
│
├── config/               # Configuration package
│   └── config.go
│
├── models/               # Data models
│   └── models.go         # Campaign, Template, Target, Result
│
├── database/             # Database layer
│   └── database.go       # CRUD operations
│
├── handlers/             # HTTP handlers
│   └── handlers.go       # API endpoints
│
├── mailer/               # Email functionality
│   └── mailer.go         # SMTP client
│
├── templates/            # Phishing page templates
│   ├── microsoft_page.html
│   ├── facebook_page.html
│   ├── github_page.html
│   ├── instagram_page.html
│   └── google_page.html
│
├── web/                  # Admin interface
│   └── index.html        # Dashboard
│
└── static/               # Static assets
    ├── css/
    │   └── style.css     # Styles
    └── js/
        └── app.js        # Frontend logic
```

---

## 🤝 Contributing

We welcome contributions! Please follow these guidelines:

### Development Setup

```bash
# Fork and clone
git clone https://github.com/yourusername/phishmind.git
cd phishmind

# Create feature branch
git checkout -b feature/your-feature

# Make changes and test
go test ./...

# Commit and push
git commit -m "Add your feature"
git push origin feature/your-feature

# Create Pull Request
```

### Code Style

- Follow Go conventions (`gofmt`, `golint`)
- Write tests for new features
- Update documentation
- Keep commits atomic and descriptive

### Reporting Issues

- Use GitHub Issues
- Provide detailed description
- Include steps to reproduce
- Attach logs if applicable

---

## ⚖️ Legal Disclaimer

### ⚠️ IMPORTANT - READ CAREFULLY

**PhishMind** is designed **EXCLUSIVELY** for:

✅ **Authorized Security Testing**
- Penetration testing with written permission
- Red team exercises within scope
- Security assessments for clients

✅ **Employee Training**
- Security awareness programs
- Phishing simulation exercises
- Educational demonstrations

✅ **Research & Education**
- Academic research
- Security training courses
- Cybersecurity education

### ❌ PROHIBITED USES

This tool **MUST NOT** be used for:

- Unauthorized access to systems
- Malicious phishing attacks
- Identity theft or fraud
- Any illegal activities
- Harassment or social engineering without consent

### Legal Requirements

1. **Written Authorization**: Obtain explicit written permission before testing
2. **Scope Definition**: Clearly define test boundaries and targets
3. **Compliance**: Follow all applicable laws and regulations
4. **Data Protection**: Comply with GDPR, CCPA, and local privacy laws
5. **Responsible Disclosure**: Report vulnerabilities responsibly

### Liability

- Users are **solely responsible** for their use of this tool
- Authors assume **no liability** for misuse or damages
- Unauthorized use may result in **criminal prosecution**
- Always consult legal counsel before conducting security tests

### By using PhishMind, you agree to:

1. Use it only for authorized and legal purposes
2. Obtain proper permissions before testing
3. Comply with all applicable laws
4. Accept full responsibility for your actions
5. Indemnify the authors from any claims

---

## 📄 License

```
MIT License

Copyright (c) 2026 PhishMind Contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

---

## 📞 Contact & Support

### Documentation
- **GitHub**: https://github.com/yourusername/phishmind
- **Wiki**: https://github.com/yourusername/phishmind/wiki
- **API Docs**: See `API.md`

### Community
- **Issues**: https://github.com/yourusername/phishmind/issues
- **Discussions**: https://github.com/yourusername/phishmind/discussions

### Security
- **Report Vulnerabilities**: security@phishmind.local
- **PGP Key**: Available on GitHub

---

## 🎓 Educational Resources

### Recommended Reading
- OWASP Phishing Guide
- NIST Cybersecurity Framework
- Social Engineering: The Art of Human Hacking

### Training Materials
- Phishing awareness videos
- Security best practices
- Incident response procedures

---

## 🗺️ Roadmap

### Version 2.0 (Planned)
- [ ] Multi-tenancy support
- [ ] Advanced reporting dashboard
- [ ] Custom template builder
- [ ] SMS phishing simulation
- [ ] Integration with SIEM systems
- [ ] Machine learning for target profiling
- [ ] Mobile app for monitoring

### Version 1.5 (In Progress)
- [x] Improved templates
- [x] Better analytics
- [ ] Export to PDF reports
- [ ] Scheduled campaigns
- [ ] Email template editor

---

## 🙏 Acknowledgments

- **Go Community**: For excellent tools and libraries
- **Security Researchers**: For sharing knowledge
- **Open Source Contributors**: For making this possible

---

## 📊 Statistics

- **Lines of Code**: ~2,500
- **Templates**: 5 pre-built
- **API Endpoints**: 15+
- **Database Tables**: 4
- **Supported Platforms**: Linux, macOS, Windows

---

**Built with ❤️ for the security community**

*Last Updated: May 21, 2026*