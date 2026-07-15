# Prompt History

This project was completed using AI as a productivity, learning, and code-review aid.

AI was primarily used to:

- Understand unfamiliar technologies and concepts
- Discuss architectural tradeoffs
- Review implementation approaches
- Troubleshoot issues
- Improve testing, Docker configuration, and documentation

All AI-generated suggestions were reviewed, adapted, tested, and understood before being incorporated into the final implementation.

---

## Initial Planning

> I need to build a full-stack calculator application for a technical assessment. The frontend should use React with TypeScript, and the backend should be written in Go using Gin. Can you suggest a clean project structure that separates business logic from HTTP handlers and is easy to test?

---

## Backend Architecture

> What's a clean way to organize a small Go REST API using models, services, handlers, and routing? Please explain the responsibility of each layer and provide an example folder structure.

---

## REST API Design

> Explain the tradeoffs between exposing separate endpoints for each calculator operation versus using a single calculation endpoint. Help me understand the advantages and disadvantages of both approaches.

---

## Calculator Service

> Help me implement calculator operations in Go. I need addition, subtraction, multiplication, division, exponentiation, and square root. I'd like the business logic to remain independent from the HTTP layer so it can be unit tested.

---

## Error Handling

> What are the common edge cases I should handle for a calculator API? I'd like consistent JSON error responses for invalid input, division by zero, negative square roots, and unsupported operations.

---

## HTTP Handlers

> Show me how to expose the calculator service using Gin while keeping the handlers thin. The handlers should validate requests, call the service layer, and return JSON responses.

---

## Backend Testing

> Help me write unit tests for the calculator service. Which scenarios should be covered besides successful arithmetic operations? Also include tests for exponentiation, square root, and expected error cases.

---

## Handler Testing

> Show me how to test Gin handlers using the httptest package and explain what is being tested and why.

---

## React Frontend

> Create a React TypeScript calculator interface using Vite that communicates with the backend API. The UI should validate inputs, display API errors, and keep API communication separated from UI components.

---

## Frontend Organization

> What's a clean way to organize API calls in a React project? I'd like a small service module responsible for all backend communication.

---

## Frontend Testing

> Explain how to test React components using Vitest and React Testing Library. Help me create tests that verify rendering and validation behavior.

---

## Docker

> Help me create Dockerfiles for both the Go backend and React frontend, along with a docker-compose.yml that runs the complete application locally. Explain the benefits of multi-stage builds and image optimization.

---

## Documentation

> Help me write a README that explains how to run the frontend and backend, execute tests, use Docker, and includes example API requests and design decisions.

---

## Prompt Refinement

Several prompts were refined throughout development to clarify requirements, troubleshoot issues, improve code organization, discuss architectural decisions, understand testing concepts, and simplify implementations.

AI-generated suggestions were reviewed, adapted, tested, and understood before being incorporated into the final solution.
