# Gateway

Gateway is the routing layer for CodeSnack IDE's containerized development environments. It dynamically routes HTTP/WebSocket traffic to user-specific containers based on hostname patterns.  
This is the first component being migrated from Node.js to Go for improved performance, lower memory footprint, and better concurrency handling under high load.

# Development

Build: `make build`  
Run: `make run`  
Test: `make test`