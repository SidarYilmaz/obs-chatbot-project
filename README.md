# Student Information System AI Chatbot

An AI-powered chatbot that allows students to instantly access their academic information through a secure, full-stack web application.

![](photos/chatbot-photo-1.png)
![](photos/chatbot-photo-2.png)

## ✨ Features
- **Secure Authentication** with student number and password.
- **Natural Language Understanding** using Google Dialogflow (e.g., “What are my grades?”).
- **Comprehensive Access** to:
  - Tuition Fees
  - Final Grades
  - Exam Results
  - Academic Advisor Details
  - Academic Calendar
- **Responsive Web Interface** with interactive sidebar for quick actions.

## 🛠️ Tech Stack
- **Backend:** Go (Gin Framework)
- **Database:** MySQL (Dockerized)
- **AI / NLP:** Google Dialogflow ES
- **Frontend:** HTML, Tailwind CSS, Vanilla JavaScript
- **Containerization:** Docker & Docker Compose
- **Authentication:** JWT

## 🚀 Getting Started
### Prerequisites
- Go (1.21+)
- Docker
- Google Cloud Project with Dialogflow API enabled

### Installation
```bash
# Clone the repo
git clone https://github.com/YOUR_USERNAME/YOUR_REPOSITORY_NAME.git
cd YOUR_REPOSITORY_NAME

# Setup Google Cloud credentials (place credentials.json in root)
# Update projectID in backend/main.go

# Start MySQL and load initial data
docker compose up -d
cat init.sql | docker exec -i obs_mysql_db mysql -u obs_user -p616161 obs_db

# Run the backend
cd backend
go mod tidy
go run .
