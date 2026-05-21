# PhishMind API Documentation

Base URL: `http://localhost:3333/api`

## Authentication
Currently no authentication required for API endpoints (add basic auth in production).

## Campaigns

### Get All Campaigns
```
GET /api/campaigns
```

**Response:**
```json
[
  {
    "id": 1,
    "name": "Q1 Security Training",
    "template_id": 1,
    "status": "draft",
    "created_at": "2026-05-21T10:00:00Z",
    "launched_at": null,
    "completed_at": null
  }
]
```

### Create Campaign
```
POST /api/campaigns
Content-Type: application/json

{
  "name": "Campaign Name",
  "template_id": 1
}
```

### Get Campaign Details
```
GET /api/campaigns/{id}
```

### Launch Campaign
```
POST /api/campaigns/{id}/launch
```

### Get Campaign Targets
```
GET /api/campaigns/{id}/targets
```

### Get Campaign Results
```
GET /api/campaigns/{id}/results
```

### Get Campaign Stats
```
GET /api/campaigns/{id}/stats
```

**Response:**
```json
{
  "total": 10,
  "sent": 10,
  "opened": 7,
  "clicked": 4,
  "submitted": 2
}
```

## Templates

### Get All Templates
```
GET /api/templates
```

### Create Template
```
POST /api/templates
Content-Type: application/json

{
  "name": "Custom Template",
  "subject": "Email Subject",
  "html_content": "<html>Email HTML with {{.URL}} placeholder</html>",
  "page_html": "<html>Phishing page HTML</html>"
}
```

### Get Template Details
```
GET /api/templates/{id}
```

## Targets

### Create Target
```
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

## Tracking Endpoints

### Track Email Open
```
GET /track/open?id={target_id}
```
Returns 1x1 transparent GIF pixel.

### Phishing Landing Page
```
GET /p/{target_id}
```
Displays the phishing page for the target.

### Submit Credentials
```
POST /p/{target_id}/submit
Content-Type: application/x-www-form-urlencoded

email=user@example.com&password=password123
```

## Email Template Variables

Available placeholders in email templates:
- `{{.FirstName}}` - Target's first name
- `{{.LastName}}` - Target's last name
- `{{.Email}}` - Target's email
- `{{.Position}}` - Target's position
- `{{.URL}}` - Tracking URL for the phishing page

## Status Values

Campaign statuses:
- `draft` - Campaign created but not launched
- `running` - Campaign is currently active
- `completed` - Campaign finished

## Error Responses

All endpoints return standard HTTP status codes:
- `200` - Success
- `201` - Created
- `400` - Bad Request
- `404` - Not Found
- `500` - Internal Server Error
