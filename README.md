# GO DATABASE.

This project for now is an in-memory Key-Value (KV) store implemented in Go. It serves as a foundational "warmup" project, with the ultimate goal of building a more comprehensive and robust database system.

## Current Features

The current implementation of the KV store provides the following core functionalities:

- **Key-Value Storage**: Basic storage and retrieval of data using string keys.
- **Value History**: Each key can store a history of its values, configurable via the `Config` struct.
- **Basic Operations**:
  - `insert(key, value)`: Adds a new value for a given key, managing history based on configuration.
  - `get(key)`: Retrieves the latest value associated with a key.
  - `rollback(key)`: Reverts a key's value to its previous state in the history.
  - `remove(key)`: Deletes a key and its entire history from the store.

## Future Plans for the KV Store

The following features are planned to enhance the KV store's capabilities and prepare it for more advanced database concepts:

- **Concurrency and Time-To-Live (TTL)**: Implement thread-safe operations using Go's concurrency primitives (goroutines and mutexes). Introduce a TTL mechanism to automatically expire and remove keys after a specified duration.
- **Key Metadata**: Extend the value storage to include custom metadata for each key (e.g., creation timestamp, last access time, version).
- **Indexing**: Explore and implement indexing strategies to enable more efficient querying and retrieval of data beyond simple key lookups.
- **File Persistence**: Add the ability to persist the KV store's data to disk, ensuring data durability across application restarts.
- **LRU (Least Recently Used) Cache**: Implement an LRU algorithm to manage data efficiently between memory and disk, acting as a caching layer for frequently accessed items.

## Long-Term Vision: Building a Full Database

This KV store is a stepping stone. The knowledge and patterns gained from building and enhancing this system will be directly applied to the development of a complete, custom-built database. This larger project will aim to incorporate advanced features such as:

- **Query Language**: A more sophisticated way to interact with and query the data.
- **Transaction Management**: Ensuring data consistency and integrity through atomic operations.
- **Data Structures**: Exploration and implementation of various data structures optimized for database operations.
- **Distributed Capabilities**: Potentially extending to support distributed storage and processing.

Stay tuned for more updates as this project evolves from a simple KV store into a robust database solution!
