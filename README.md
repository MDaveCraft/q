# 🧮 Generic Priority Queue & Comparator Library for Go

A flexible, **type-safe generic priority queue** library for Go (`golang`), featuring:
- Custom **comparator strategies** (including time-aware decays)
- **Thread-safe (synchronized)** priority queues
- Generic design using Go 1.18+ type parameters
- Easy-to-use API with full test coverage

---

## ✨ Features

### 🧩 Comparator Package
Define custom comparison logic for any type:
- Plug-and-play comparator functions.
- Built-in time-based strategies (`linear`, `exponential`, `step`, `sigmoid`, etc.).
- Generic interface for type-safe priority comparison.

### ⚙️ Queue Package
Implements:
- Generic **min-heap** and **max-heap** priority queues.
- Full CRUD operations: `Add`, `Remove`, `Peek`, `Update`, `RemoveAt`, `Clone`, etc.
- Iterable and printable queue structures.
- Fully tested and benchmarked.

### 🔒 Sync Queue Package
A **thread-safe** wrapper around `PriorityQueue` using `sync.RWMutex`.

---

## 🧱 Installation

```bash
go get github.com/yourusername/q
