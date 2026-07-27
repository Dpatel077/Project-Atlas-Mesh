# 🌐 Project Atlas-Mesh

**Project Atlas-Mesh** is a lightweight, asynchronous microservices pipeline demonstrating distributed task orchestration using **Go**, **Python**, and **RabbitMQ** running on **Docker**. 

The system separates high-throughput job creation from backend task execution, allowing independent scaling of producers and consumers while maintaining reliable message delivery and structured telemetry logging.

---

## 🏗️ System Architecture

The pipeline consists of three primary decoupled components:

1. **Go Orchestrator (Producer):** Connects to the AMQP message broker and pushes structured job payloads containing an ID, prompt, and priority level into a persistent queue[cite: 8].
2. **RabbitMQ Message Broker (Docker):** Acts as the middleware queue (`task_queue`) ensuring durable message storage and reliable routing between microservices[cite: 5, 8].
3. **Python Worker Agent (Consumer):** Listens for incoming tasks using Quality of Service (QoS) prefetch limits, executes the workload, calculates exact processing latency, and records structured JSON metrics before sending message acknowledgments[cite: 5].

---

## ✨ Key Features

- **Asynchronous Task Dispatching:** The Go orchestrator rapidly drops high-priority and low-priority jobs into the queue without waiting for backend processing completion[cite: 8].
- **Fair Workload Distribution:** The Python consumer implements `basic_qos(prefetch_count=1)`, ensuring workers only receive a new message after acknowledging the previous one[cite: 5].
- **Structured JSON Telemetry:** Task execution times are tracked to the millisecond and logged directly to a local `metrics.log` file in structured JSON format for easy ingestion by monitoring tools[cite: 5].
- **Graceful Shutdown Handling:** Consumers capture keyboard interrupts (`CTRL+C`) to cleanly halt message consumption and close socket connections without data loss[cite: 5].

---

## 🛠️ Tech Stack & Dependencies

- **Go (Golang):** Utilizes `github.com/rabbitmq/amqp091-go` for AMQP communication and JSON payload serialization[cite: 6, 8].
- **Python 3:** Utilizes the `pika` library for blocking AMQP channel consumption and standard `logging` for structured file output[cite: 5, 7].
- **Docker:** Hosts the containerized RabbitMQ message broker service[cite: 8].

---

## 🚀 Getting Started

### Prerequisites
Ensure you have the following installed on your local system:
- [Go](https://golang.org/dl/) (v1.18 or higher)
- [Python](https://www.python.org/downloads/) (v3.8 or higher)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)

---

### 1. Start the RabbitMQ Broker via Docker
Run the following command to spin up a local RabbitMQ container with default credentials (`guest:guest`) exposed on port `5672`[cite: 8]:

```bash
docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:3-management
