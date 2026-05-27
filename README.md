# Go Custom Structured Logging Middleware

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a lightweight **Structured JSON Logger Middleware** in Go. Distributed microservices and AI applications generate significant traffic, making plain-text logs difficult to parse. This middleware intercepts all incoming HTTP requests and responses, emitting structured JSON logs compatible with log aggregation tools (ElasticSearch, Datadog, Splunk).

> **White-Hat Educational Disclaimer:** This tool is purely for educational backend engineering and complies fully with GitHub's Terms of Service and Community Guidelines. 

## Features
- **JSON Serialization:** Logs are emitted natively as JSON strings for machine-readability.
- **ResponseWriter Wrapping:** Safely intercepts response codes and byte lengths without interfering with the data stream.
- **Latency Tracking:** Measures request processing duration in milliseconds.
- **Security-Conscious:** Does not log sensitive request bodies or authentication headers.

## Setup & Testing
This project requires Go 1.20+.

```bash
# Run tests
go test ./logger/... -v
```

## License
MIT License. See the `LICENSE` file for details.
