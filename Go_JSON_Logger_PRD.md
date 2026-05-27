# Product Requirements Document (PRD)

**Project Title:** Go Custom Logging Middleware (Go JSON Logger)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** DevOps, Backend Engineers.

## 1. Executive Summary & Objective
Modern distributed systems require structured logging for observability. This project builds a custom Go HTTP middleware that intercepts requests and responses, logging them as structured JSON objects. This allows log aggregators (like ELK or Datadog) to parse the logs seamlessly.

## 2. Core Features & Capabilities
- **Structured JSON Logging:** Outputs logs in a unified JSON format instead of plain text.
- **Request Tracing:** Captures HTTP Method, URI, Remote IP, and User-Agent.
- **Response Tracing:** Custom ResponseWriter captures the HTTP status code and response size.
- **Latency Tracking:** Measures the exact duration of the request processing.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Packages:** `net/http`, `encoding/json`, `time`

### 3.1 Required Directory Structure
```text
Go_JSON_Logger/
├── Go_JSON_Logger_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── logger/
│   └── middleware.go
└── logger/
    └── middleware_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Go Observability.
- **Commit Strategy:** 
  - `init Go structured JSON logger middleware`
  - `implement response writer interception for status codes`
  - `add JSON encoding and unit tests`

## 5. Security & Edge Cases
- **Data Leakage:** Does not log request bodies or authorization headers to prevent sensitive data leaks.
- **Panic Recovery:** Does not swallow panics, allowing them to propagate while optionally logging the panic.
