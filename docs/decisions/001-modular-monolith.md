# ADR 001 — Keep a modular Go application

Accepted

The browser plays against a computer in a single process. A global mutex used to couple unrelated games to the slowest request. Splitting the system into network services would add deployment and consistency costs to each move.

Keep one executable with separate HTTP, service, engine and storage packages. The service defines the repository contract. Each in-memory game has a mutex and an expiry time. The registry lock protects membership only. Copying at most 25 squares per snapshot keeps encoding and network waits outside the critical section.

State is lost on restart. Multiple replicas would disagree on game ownership. Revisit storage before scaling out and consider a separate AI service only if profiling shows independent compute requirements.
